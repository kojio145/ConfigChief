package importer

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/kojio145/configchief/internal/conftree"
	"github.com/kojio145/configchief/internal/model"
	"github.com/kojio145/configchief/internal/netx"
	"github.com/kojio145/configchief/internal/pack"
	"github.com/kojio145/configchief/internal/schema"
	"github.com/kojio145/configchief/internal/termlog"
	"github.com/kojio145/configchief/internal/tmpl"
)

// The states of a line (spec 8.2).
const (
	Taken   = "taken"   // a rule hit and the values went into the design data
	Ignored = "ignored" // the pack says the line carries no setting
	Unknown = "unknown" // no rule could take the line
)

// Ref names a cell that a line fed.
type Ref struct {
	Table  string
	Key    string
	Column string // "" = the line opened the row
}

// LineState is what became of one line of the configuration.
type LineState struct {
	File      string
	Line      int
	Parent    int // the line this one hangs below (0 = the top level)
	Text      string
	State     string
	RuleID    string
	Reason    string // why ignored, or why unknown
	Refs      []Ref
	Separator bool // a comment, a blank line, or a line outside the configuration
	Outside   bool // in a terminal log: not part of the configuration (Separator is set too)
}

// Result is one imported configuration.
type Result struct {
	Device   string
	Data     *model.Dataset
	Work     *model.Dataset // the work tables (x_…), for looking into a pack
	Lines    []LineState    // every line of the text; Lines[i] is line i+1
	Warnings []string
	Notes    []string // good to know, nothing a person has to look at
	// Log tells which part of a terminal log was read; nil for a text that
	// is a configuration as a whole.
	Log *LogUse
}

// LogUse is the part of a terminal log that was read as the configuration.
type LogUse struct {
	Line        int    // the line of the command whose output was used
	Command     string // what was typed there, without the prompt
	First, Last int    // the lines of the output (First > Last: none)
	// Shows are all the commands of the log that show a configuration, in
	// the order of the log; the one that was used is among them.
	Shows []LogShow
}

// LogShow is one command of a terminal log that shows a configuration.
type LogShow struct {
	Line    int
	Command string
}

// Count is the number of lines by state. Outside is the part of Separators
// that a terminal log has around its configuration.
type Count struct {
	Total, Separators, Taken, Ignored, Unknown int
	Outside                                    int
}

// Count counts the lines. Separators (comments, blank lines, the lines of a
// terminal log that are not configuration) are counted apart from the lines
// a rule ignored.
func (r *Result) Count() Count {
	c := Count{Total: len(r.Lines)}
	for _, l := range r.Lines {
		if l.Outside {
			c.Outside++
		}
		switch {
		case l.Separator:
			c.Separators++
		case l.State == Taken:
			c.Taken++
		case l.State == Ignored:
			c.Ignored++
		default:
			c.Unknown++
		}
	}
	return c
}

// Covered is the share of the lines that are taken or ignored, separators
// left out (0 to 1).
func (c Count) Covered() float64 {
	n := c.Total - c.Separators
	if n == 0 {
		return 1
	}
	return float64(c.Taken+c.Ignored) / float64(n)
}

type run struct {
	// whenHeld tells deriveItem that the "when" of the step was asked and
	// held already (deriveOne).
	whenHeld bool
	p        *pack.Pack
	sc       *schema.Set // nil: no table definitions, nothing is checked
	file     string
	eng      *tmpl.Engine
	ds       *model.Dataset
	res      *Result
	device   string

	// only, if set, limits defaults() to the columns it allows.
	only func(t *schema.Table, c *schema.Column) bool

	// While a derive runs: the work rows and cells it has looked at so far.
	touched map[*model.Row]map[string]bool
	// After the derives: what was used by a derive that made a row.
	used map[*model.Row]map[string]bool
	// Why a derive that looked at a work row made no row.
	failed map[*model.Row]string
	// What the steps of adapt.yaml told.
	notes []Note
	// adapting: the steps of adapt.yaml run; a value may replace another.
	adapting bool

	// took: the first line each rule took, for the rules another rule
	// names with same_as. twins: the lines a same_as rule found to say the
	// same as an earlier one; they get the states of that one at the end.
	took  map[string]*conftree.Node
	twins [][2]*conftree.Node
	// undo, while a step with "each" runs: how to take back what the items
	// before a failing one did, the last first.
	undo *[]func()
}

type scope struct {
	caps map[string]string // every captured name in sight
	own  map[string]string // the names of the nearest rule above (`parent`)
	row  *model.Row        // the open row
	// path: the lines above, from the top, as written without the indent
	// (`block` joins them with " / ").
	path []string
}

// Import reads one configuration text with a pack. With table definitions,
// every value is brought to the one way of writing of its column as it goes
// in, and a line with a value that does not fit stays "unknown" (appendix B
// 3.3). Without them (sc == nil) nothing is checked: for looking into a pack
// that fills tables of its own.
//
// A terminal log is read as the pack's session tells: only the output of the
// command that shows the configuration is parsed, and the other lines keep
// their numbers and are listed as ignored (appendix B 2.4).
func Import(p *pack.Pack, sc *schema.Set, file, text string) (*Result, error) {
	cut := p.Session.Cut(text)
	tree, err := conftree.Parse(p.Syntax, strings.Join(cut.Config, "\n")+"\n", p.Options)
	if err != nil {
		return nil, err
	}
	if len(tree.Lines) != len(cut.Config) {
		return nil, fmt.Errorf("行の数が合いません（%d 行と %d 行）", len(tree.Lines), len(cut.Config))
	}
	x := &run{p: p, sc: sc, file: file, ds: model.NewDataset("old"),
		used: map[*model.Row]map[string]bool{}, failed: map[*model.Row]string{}}
	x.res = &Result{Data: x.ds, Lines: make([]LineState, len(tree.Lines))}
	x.eng = tmpl.New(tmpl.Options{IfName: p.IfName, IfShort: p.IfShort, Lex: p.Lex, Unlex: p.Unlex})
	x.eng.SetFunc("lookup", x.fnLookup)
	x.eng.SetFunc("first", x.fnFirst)
	x.eng.SetFunc("rows", x.fnRows)
	x.eng.SetFunc("covering", x.fnCovering)
	x.eng.SetFunc("read_all", x.fnReadAll)
	x.eng.SetFunc("unused", x.fnUnused)
	// A step may include a template of the pack (a template "each";
	// appendix B 3.6), as a step of the adaptation does.
	x.eng.SetLoader(func(name string) (string, bool) {
		s, ok := p.Templates[name]
		return s, ok
	})

	for i := range tree.Lines {
		l := LineState{File: file, Line: i + 1, Text: cut.Shown[i], State: Unknown}
		switch {
		case cut.Skip[i] != "":
			l.State, l.Separator, l.Outside, l.Reason = Ignored, true, true, cut.Skip[i]
		case !tree.InTree[i]:
			l.State, l.Separator, l.Reason = Ignored, true, "区切り（コメント・空行）"
		}
		x.res.Lines[i] = l
	}
	conftree.Walk(tree.Root, func(n *conftree.Node, path []*conftree.Node) {
		if len(path) > 0 {
			x.res.Lines[n.Line-1].Parent = path[len(path)-1].Line
		}
	})
	x.session(cut)
	for _, w := range tree.Warnings {
		x.warnf("%d 行目: %s", w.Line, w.Msg)
	}

	// The host name: the pack's hostname line, or else the file name.
	x.device = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	ended := p.EndMark == nil
	for _, n := range tree.Root.Children {
		norm := conftree.Normalize(n.Text)
		if p.Hostname != nil {
			if m := p.Hostname.FindStringSubmatch(norm); m != nil {
				x.device = m[p.Hostname.SubexpIndex("name")]
			}
		}
		if p.EndMark != nil && p.EndMark.MatchString(norm) {
			ended = true
		}
	}
	x.res.Device = x.device
	if !ended {
		x.warnf("終わりの印の行がありません。文面が途中で切れている疑いがあります")
	}

	root := append(append([]*pack.Rule{}, p.Ignore...), p.Rules...)
	x.apply(tree.Root.Children, root, scope{caps: map[string]string{}, own: map[string]string{}})
	x.derive()
	x.twin()
	x.vendor()
	x.kinds()
	x.defaults()

	x.res.Work = model.NewDataset("work")
	for _, name := range x.ds.TableNames() {
		if strings.HasPrefix(name, "x_") {
			x.res.Work.Tables[name] = x.ds.Tables[name]
			x.ds.Drop(name)
		}
	}
	return x.res, nil
}

// session tells what reading the text as a terminal log did.
func (x *run) session(cut *termlog.Cut) {
	if !cut.Log {
		if cut.Prompts >= 2 {
			x.warnf("端末ログのようですが、設定を表示するコマンドの行が見つかりません。全体をコンフィグとして読みました")
		}
		return
	}
	cmd := cut.Command()
	typed := strings.TrimSpace(cut.Shown[cmd-1])
	use := &LogUse{Line: cmd, First: cut.First, Last: cut.Last}
	for i, n := range cut.Commands {
		use.Shows = append(use.Shows, LogShow{Line: n, Command: cut.Typed[i]})
		if n == cmd {
			use.Command = cut.Typed[i]
		}
	}
	x.res.Log = use
	if cut.First > cut.Last {
		x.warnf("端末ログの %d 行目（%s）の後ろに、設定の行がありません", cmd, typed)
		return
	}
	x.res.Notes = append(x.res.Notes, fmt.Sprintf("端末ログとして読みました。%d 行目（%s）の出力（%d〜%d 行目）を設定として取り込み、ほかの行は「設定の外」にしました",
		cmd, typed, cut.First, cut.Last))
	if n := len(cut.Commands); n > 1 {
		which := "最後のもの"
		if cmd != cut.Commands[n-1] {
			// A later command shows the saved configuration: the one in
			// use goes first, wherever it stands in the log.
			which = "動いている設定を表示するもののうち最後のもの"
		}
		x.warnf("設定を表示するコマンドが %d 回あります（%s）。%s（%d 行目「%s」）の出力を使いました", n, lineList(cut.Commands), which, cmd, use.Command)
	}
	if cut.UsedSaved() {
		x.warnf("%d 行目「%s」は、保存された設定（次の起動で使う設定）を表示するコマンドです。動いている設定と違うことがあります", cmd, use.Command)
	}
	if cut.Stretched > 0 {
		x.res.Notes = append(x.res.Notes, fmt.Sprintf("複数行の設定（バナーなど）の中に、プロンプトと同じ形で始まる行がありました（%d 行目）。設定の行として読みました", cut.Stretched))
	}
	if len(cut.Loose) > 0 {
		x.warnf("ページ送りの跡と設定が同じ行にありました（%s）。跡を取り除き、字下げは同じログのほかの行に合わせました。元と違うおそれがあります（ページ送りを止めて取り直すと確実です）",
			lineList(cut.Loose))
	}
}

// lineList writes line numbers for a message: the first ten, then how many
// more there are.
func lineList(lines []int) string {
	const most = 10
	parts := make([]string, 0, most)
	for i, n := range lines {
		if i == most {
			break
		}
		parts = append(parts, strconv.Itoa(n))
	}
	s := strings.Join(parts, "・") + " 行目"
	if len(lines) > most {
		s += fmt.Sprintf(" ほか %d 行", len(lines)-most)
	}
	return s
}

// again tells that a cell got a second value: the row, the line the first
// value came from, and which value the cell keeps. The value of a secret
// column and the line that held it are not shown: warnings go into reports.
func (x *run) again(row *model.Row, col string, old *model.Cell, val string) string {
	secret := false
	if x.sc != nil {
		if t := x.sc.Table(row.Table); t != nil {
			if c := t.Column(col); c != nil && c.Secret {
				secret = true
			}
		}
	}
	first := ""
	if old != nil {
		if ls := originLines(old.Origins); len(ls) > 0 && ls[0] <= len(x.res.Lines) {
			first = fmt.Sprintf("1 回目は %d 行目", ls[0])
			if !secret {
				first += "「" + strings.TrimSpace(x.res.Lines[ls[0]-1].Text) + "」"
			}
			first += "。"
		}
	}
	keep := "後の値「" + val + "」を使います"
	if secret {
		keep = "後の値を使います"
	}
	return fmt.Sprintf("%s（%s）の %s に 2 回目の値が入りました（%s%s）", row.Table, row.KeyText(), col, first, keep)
}

func (x *run) warnf(format string, a ...any) {
	x.res.Warnings = append(x.res.Warnings, fmt.Sprintf(format, a...))
}

func (x *run) mark(n *conftree.Node, state, ruleID, reason string, refs []Ref) {
	l := &x.res.Lines[n.Line-1]
	l.State, l.RuleID, l.Reason, l.Refs = state, ruleID, reason, refs
}

func (x *run) markTree(nodes []*conftree.Node, state, ruleID, reason string) {
	for _, n := range nodes {
		x.mark(n, state, ruleID, reason, nil)
		x.markTree(n.Children, state, ruleID, reason)
	}
}

// unknown marks a line and everything below it as not taken.
func (x *run) unknown(n *conftree.Node, ruleID, reason string) {
	x.mark(n, Unknown, ruleID, reason, nil)
	x.markTree(n.Children, Unknown, "", "親の行が読めなかった")
}

// apply tries the rules on each node; the first rule that hits is used.
func (x *run) apply(nodes []*conftree.Node, rules []*pack.Rule, sc scope) {
	for _, n := range nodes {
		if n.Unclosed {
			// Where the block ends is not known: what stands below may be
			// its text or settings (appendix B 2.2).
			x.mark(n, Unknown, "", reasonUnclosed, nil)
			x.markTree(n.Children, Unknown, "", reasonUnclosed)
			continue
		}
		norm := conftree.Normalize(n.Text)
		hit := false
		for _, r := range rules {
			m := r.Match.FindStringSubmatch(norm)
			if m == nil {
				continue
			}
			own := map[string]string{}
			caps := make(map[string]string, len(sc.caps)+len(m))
			for k, v := range sc.caps {
				caps[k] = v
			}
			for i, name := range r.Match.SubexpNames() {
				if name != "" {
					own[name] = m[i]
					caps[name] = m[i]
				}
			}
			// A borrowed rule (children_from) may name a capture that is in sight
			// only where the rule is written: it reads as "" here.
			for _, name := range r.Scope {
				if _, ok := caps[name]; !ok {
					caps[name] = ""
				}
			}
			vars := x.vars(n, caps, sc.own, sc.row)
			vars["block"] = strings.Join(sc.path, " / ")
			if r.When != "" {
				v, err := x.eng.Eval(r.When, vars)
				if err != nil {
					x.unknown(n, r.ID, fmt.Sprintf("パックの規則の条件を調べられません: %v", err))
					hit = true
					break
				}
				if !tmpl.Truth(v) {
					continue
				}
			}
			// A line that repeats a setting in its own way: with
			// if_different next, the rules after this one are tried.
			if r.SameAs != "" && r.IfDifferent == "next" {
				if first := x.took[r.SameAs]; first == nil || !sameBelow(first, n) {
					continue
				}
			}
			hit = true
			x.fire(n, r, sc, caps, own, vars)
			break
		}
		if !hit {
			x.unknown(n, "", nearMiss(rules, norm))
		}
	}
}

const reasonUnclosed = "終わりの印がありません"

// nearMiss tells, for a line no rule took, the rule that would have taken it
// if upper and lower case did not count: the device writes a word in
// another case than the pack has it. "" if there is none.
func nearMiss(rules []*pack.Rule, norm string) string {
	for _, r := range rules {
		v, ok := folded.Load(r)
		if !ok {
			re, _ := regexp.Compile("(?i)" + r.Match.String())
			v, _ = folded.LoadOrStore(r, re)
		}
		if re := v.(*regexp.Regexp); re != nil && !r.Match.MatchString(norm) && re.MatchString(norm) {
			return fmt.Sprintf("大文字と小文字の違いを無視すれば、パックの規則に当たります（パックの規則と字の大小が違います。パックを直す人へ: 規則 %s）", r.ID)
		}
	}
	return ""
}

var folded sync.Map // *pack.Rule → *regexp.Regexp, the match without regard to case

func (x *run) vars(n *conftree.Node, caps, parent map[string]string, row *model.Row) map[string]any {
	vars := make(map[string]any, len(caps)+5)
	for k, v := range caps {
		vars[k] = v
	}
	vars["parent"] = parent
	vars["device"] = x.device
	vars["line"] = map[string]any{"number": n.Line, "text": n.Text}
	vars["body"] = n.BodyText
	vars["row"] = rowRec{row}
	return vars
}

// rowRec lets expressions read a row: row.name. An empty column reads as "".
type rowRec struct{ r *model.Row }

func (o rowRec) Field(name string) (any, bool) {
	if o.r == nil {
		return "", true
	}
	return cellValue(o.r.Cells[name]), true
}

func (o rowRec) Fields() []string {
	if o.r == nil {
		return nil
	}
	return o.r.Columns()
}

func cellValue(c *model.Cell) any {
	if c == nil {
		return ""
	}
	if c.List {
		return append([]string{}, c.Values...)
	}
	return c.Text()
}

// write is one value waiting to go into a row.
type write struct {
	emit   int // index into the emitted rows, -1 if not one
	col    string
	vals   []string // one value, or the items of an `append`
	append bool
	// replace drops what the list held before the items are added (the
	// "replace" of adapt.yaml).
	replace bool
}

// fire carries out a rule that hit a line. Every value is worked out before
// anything is written, so a line that fails leaves no half-made row behind.
func (x *run) fire(n *conftree.Node, r *pack.Rule, sc scope, caps, own map[string]string, vars map[string]any) {
	child := scope{caps: caps, own: own, row: sc.row,
		path: append(sc.path[:len(sc.path):len(sc.path)], strings.TrimSpace(n.Text))}
	if r.SameAs != "" {
		// The line says a setting once more: only if the lines below it
		// are the same does it go on, and then it only writes what the
		// rule itself has (the range it stands for). What is below it is
		// not read again.
		if !x.same(n, r) {
			return
		}
	} else {
		if x.took == nil {
			x.took = map[string]*conftree.Node{}
		}
		if x.took[r.ID] == nil {
			x.took[r.ID] = n
		}
	}
	if r.Ignore != "" {
		x.mark(n, Ignored, r.ID, r.Ignore, nil)
		x.below(n, r, child)
		return
	}
	fail := func(err error) {
		if msg, ok := said(err); ok {
			x.unknown(n, r.ID, msg)
			return
		}
		x.unknown(n, r.ID, fmt.Sprintf("パックの規則で読めませんでした: %v", err))
	}
	o := model.Origin{Kind: "config", File: x.file, Line: n.Line}

	// The row this rule opens. It is not put into the data yet.
	var key []model.KV
	target := sc.row
	if r.Row != nil {
		var err error
		if key, err = x.key(r.Row.Table, r.Row.Key, vars); err != nil {
			fail(err)
			return
		}
		target = x.peek(r.Row.Table, key)
		vars["row"] = rowRec{target}
	}

	var writes []write
	collect := func(emit int, into *model.Row, set, app []model.KV) error {
		for i, kv := range append(append([]model.KV{}, set...), app...) {
			col, err := x.eng.Expand(kv.Name, vars)
			if err != nil {
				return fmt.Errorf("列の名前（%s）: %w", kv.Name, err)
			}
			val, err := x.eng.Expand(kv.Value, vars)
			if err != nil {
				return fmt.Errorf("%s: %w（パックを直す人へ: 式 %s）", x.colTitle(into, col), err, kv.Value)
			}
			if val == "" {
				continue // an empty value is not written
			}
			vals, err := x.values(into, col, val, i >= len(set))
			if err != nil {
				return err
			}
			writes = append(writes, write{emit: emit, col: col, vals: vals, append: i >= len(set)})
		}
		return nil
	}
	if len(r.Set)+len(r.Append) > 0 && target == nil {
		fail(fmt.Errorf("値を入れる行がありません（row がありません）"))
		return
	}
	if err := collect(-1, target, r.Set, r.Append); err != nil {
		fail(err)
		return
	}
	emitKeys := make([][]model.KV, len(r.Emit))
	for i, e := range r.Emit {
		k, err := x.key(e.Table, e.Key, vars)
		if err != nil {
			fail(err)
			return
		}
		emitKeys[i] = k
		if err := collect(i, x.peek(e.Table, k), e.Set, e.Append); err != nil {
			fail(err)
			return
		}
	}

	// Nothing failed: write.
	var refs []Ref
	if r.Row != nil {
		target = x.ds.Open(r.Row.Table, key, o)
		refs = append(refs, Ref{target.Table, target.KeyText(), ""})
	}
	emitted := make([]*model.Row, len(r.Emit))
	for i, e := range r.Emit {
		emitted[i] = x.ds.Open(e.Table, emitKeys[i], o)
		refs = append(refs, Ref{e.Table, emitted[i].KeyText(), ""})
	}
	for _, w := range writes {
		row := target
		if w.emit >= 0 {
			row = emitted[w.emit]
		}
		if w.append {
			// A value an earlier line put into the list is not put again:
			// the same line twice says the thing once. What one line
			// repeats stays as written.
			had := map[string]bool{}
			if c := row.Cells[w.col]; c != nil {
				for i, v := range c.Values {
					had[v] = had[v] || i >= len(c.Origins) || c.Origins[i] != o
				}
			}
			for _, item := range w.vals {
				if !had[item] {
					row.Append(w.col, item, o)
				}
			}
		} else if old := row.Cells[w.col]; row.Set(w.col, w.vals[0], o) {
			x.warnf("%d 行目: %s", n.Line, x.again(row, w.col, old, w.vals[0]))
		}
		refs = append(refs, Ref{row.Table, row.KeyText(), w.col})
	}
	x.mark(n, Taken, r.ID, "", refs)
	if r.SameAs != "" {
		x.markTree(n.Children, Taken, r.ID, "")
		x.twins = append(x.twins, [2]*conftree.Node{x.took[r.SameAs], n})
		return
	}
	child.row = target
	x.below(n, r, child)
}

// below deals with the lines under a line that a rule hit.
func (x *run) below(n *conftree.Node, r *pack.Rule, sc scope) {
	self := x.res.Lines[n.Line-1]
	switch {
	case len(n.Children) == 0:
	case n.Block != "":
		// The body of a block goes with its first line (the rule reads `body`).
		for _, c := range n.Children {
			x.mark(c, self.State, r.ID, self.Reason, self.Refs)
		}
	case r.IgnoreChildren:
		reason := r.Ignore
		if reason == "" {
			reason = "規則 " + r.ID + " が子の行を無視"
		}
		x.markTree(n.Children, Ignored, r.ID, reason)
	case len(r.Children)+len(r.Borrowed) > 0:
		x.apply(n.Children, append(append([]*pack.Rule{}, r.Children...), r.Borrowed...), sc)
	default:
		for _, c := range n.Children {
			x.unknown(c, "", "親の行は読めましたが、この子の行に当たる規則がパックにありません（パックを直す人へ: 親の行の規則 "+r.ID+"）")
		}
	}
}

// same tells whether a line a rule with same_as hit says the same as the
// first line the named rule took: the lines below the two are the same. Then
// it is read (the same setting, written once more); if not, it stays unknown
// with everything below it, and nothing of it goes into the data.
func (x *run) same(n *conftree.Node, r *pack.Rule) bool {
	first := x.took[r.SameAs]
	switch {
	case first == nil:
		x.unknown(n, r.ID, fmt.Sprintf("比べる相手の行が、この行より前にありません（パックを直す人へ: 規則 %s が取り込む行）", r.SameAs))
	case !sameBelow(first, n):
		x.unknown(n, r.ID, fmt.Sprintf("%d 行目（%s）と下の行が違います。同じ設定として取り込めるのは、下の行が同じときだけです",
			first.Line, conftree.Normalize(first.Text)))
	default:
		return true
	}
	return false
}

// sameBelow tells whether the lines below two lines are the same, line by
// line (as the rules see them; the lines of a block as they are written).
func sameBelow(a, b *conftree.Node) bool {
	if len(a.Children) != len(b.Children) {
		return false
	}
	for i, ca := range a.Children {
		cb := b.Children[i]
		ta, tb := conftree.Normalize(ca.Text), conftree.Normalize(cb.Text)
		if ca.Body || cb.Body {
			ta, tb = ca.Text, cb.Text
		}
		if ta != tb || ca.Body != cb.Body || !sameBelow(ca, cb) {
			return false
		}
	}
	return true
}

// twin gives the lines a same_as rule took the states of the lines they
// repeat, after the derives: what became of the first is what became of the
// second.
func (x *run) twin() {
	var copyState func(from, to *conftree.Node)
	copyState = func(from, to *conftree.Node) {
		f, t := x.res.Lines[from.Line-1], &x.res.Lines[to.Line-1]
		t.State, t.RuleID, t.Reason, t.Refs = f.State, f.RuleID, f.Reason, append([]Ref(nil), f.Refs...)
		for i, c := range from.Children {
			copyState(c, to.Children[i])
		}
	}
	for _, p := range x.twins {
		first, n := p[0], p[1]
		for i, c := range first.Children {
			copyState(c, n.Children[i])
		}
		head := x.res.Lines[first.Line-1]
		l := &x.res.Lines[n.Line-1]
		if head.State != Taken {
			l.State, l.Reason = head.State, head.Reason
			continue
		}
		// What the line itself wrote (the range it stands for) goes first.
		l.Refs = append(append([]Ref(nil), l.Refs...), head.Refs...)
		l.Reason = fmt.Sprintf("%d 行目と同じ設定", first.Line)
		x.res.Notes = append(x.res.Notes, fmt.Sprintf("%d 行目（%s）は、下の行が %d 行目（%s）と同じなので、同じ設定として取り込みました",
			n.Line, conftree.Normalize(n.Text), first.Line, conftree.Normalize(first.Text)))
	}
}

// items cuts the value of an `append` into the items of the list: one line
// can carry several ("dns-server 192.0.2.53 192.0.2.54").
func items(val string) []string {
	return strings.FieldsFunc(val, func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
}

// key works out the key of a row; the device comes first by itself. For a
// table of the design data the key is made whole: the key columns of the
// definition in their order, "" for one the rule does not name.
func (x *run) key(table string, spec []model.KV, vars map[string]any) ([]model.KV, error) {
	devcol := "device"
	if table == "devices" {
		devcol = "hostname"
	}
	key := []model.KV{{Name: devcol, Value: x.device}}
	for _, kv := range spec {
		if kv.Name == devcol {
			continue
		}
		v, err := x.eng.Expand(kv.Value, vars)
		if err != nil {
			return nil, fmt.Errorf("行を見分ける列 %s（%s）: %w", kv.Name, kv.Value, err)
		}
		key = append(key, model.KV{Name: kv.Name, Value: v})
	}
	t, err := x.table(table)
	if t == nil {
		return key, err
	}
	given := map[string]string{}
	for _, kv := range key {
		if !t.IsKey(kv.Name) {
			return nil, fmt.Errorf("%s は表 %s のキーの列ではありません（キーは %s）", kv.Name, table, strings.Join(t.Key, ", "))
		}
		given[kv.Name] = kv.Value
	}
	whole := make([]model.KV, len(t.Key))
	for i, name := range t.Key {
		v, err := x.one(t, t.Column(name), given[name])
		if err != nil {
			return nil, err
		}
		whole[i] = model.KV{Name: name, Value: v}
	}
	return whole, nil
}

// table gives the definition of a table of the design data. A work table
// (x_…) has none; so has every table when no definitions were given.
func (x *run) table(name string) (*schema.Table, error) {
	if x.sc == nil || strings.HasPrefix(name, "x_") {
		return nil, nil
	}
	t := x.sc.Table(name)
	if t == nil {
		return nil, fmt.Errorf("表 %s は設計データにありません", name)
	}
	return t, nil
}

// one brings one value to the way of writing of its column.
func (x *run) one(t *schema.Table, c *schema.Column, val string) (string, error) {
	if c.Type == "ifname" && val != "" {
		name, err := x.p.IfName(val)
		if err != nil {
			return "", fmt.Errorf("シート「%s」の「%s」: %w", t.Title.JA, c.Title.JA, err)
		}
		val = name
	}
	v, err := c.Normalize(val)
	if err != nil {
		return "", fmt.Errorf("シート「%s」の「%s」: %w", t.Title.JA, c.Title.JA, err)
	}
	return v, nil
}

// values checks a value that a rule is about to put into a row, and gives it
// in the way of writing of the column: one value for `set`, the items for
// `append`.
func (x *run) values(row *model.Row, col, val string, app bool) ([]string, error) {
	vals := []string{val}
	if app {
		vals = items(val)
	}
	t, err := x.table(row.Table)
	if t == nil {
		return vals, err
	}
	c := t.Column(col)
	switch {
	case c == nil:
		return nil, fmt.Errorf("表 %s に列 %s はありません", t.Name, col)
	case c.List && !app:
		return nil, fmt.Errorf("%s の %s は値を並べる列です。規則では append で入れます", t.Name, col)
	case !c.List && app:
		return nil, fmt.Errorf("%s の %s は値が 1 つの列です。規則では set で入れます", t.Name, col)
	}
	for i, v := range vals {
		if vals[i], err = x.one(t, c, v); err != nil {
			return nil, err
		}
	}
	if t.IsKey(col) && vals[0] != row.Get(col) {
		return nil, fmt.Errorf("%s の %s はキーの列です。値は row の key に書きます", t.Name, col)
	}
	return vals, nil
}

// peek gives the row with the key if it is there, or a stand-in that is not
// in the data, so that expressions can read `row` before the line is taken.
func (x *run) peek(table string, key []model.KV) *model.Row {
	if r := x.ds.Tables[table].Find(key); r != nil {
		return r
	}
	r := &model.Row{Table: table, Key: key, Cells: map[string]*model.Cell{}}
	for _, k := range key {
		r.Cells[k.Name] = &model.Cell{Values: []string{k.Value}}
	}
	return r
}

// ---- derive (appendix B 3.6) ----

// workRec lets a derive read a work row and remembers what it read.
type workRec struct {
	r *model.Row
	x *run
}

func (o workRec) Field(name string) (any, bool) {
	o.x.touch(o.r, name)
	return cellValue(o.r.Cells[name]), true
}

func (o workRec) Fields() []string { return o.r.Columns() }

func (x *run) touch(r *model.Row, col string) {
	if x.touched == nil {
		return
	}
	if x.touched[r] == nil {
		x.touched[r] = map[string]bool{}
	}
	if col != "" {
		x.touched[r][col] = true
	}
}

// match gives the rows of a table that have the asked values, and the
// columns that were asked. It marks nothing as read: the caller does, for
// the rows it hands out. A row that was hit and not handed out (the second
// row of a lookup) is not used by the step, and its lines must not count as
// read because of it.
func (x *run) match(args []any, kwargs map[string]any) ([]*model.Row, []string, error) {
	if len(args) != 1 {
		return nil, nil, fmt.Errorf("表の名前を 1 つ書いてください")
	}
	name, _ := args[0].(string)
	t := x.ds.Tables[name]
	if t == nil {
		return nil, nil, nil
	}
	cols := make([]string, 0, len(kwargs))
	for c := range kwargs {
		if c != "sort" {
			cols = append(cols, c)
		}
	}
	sort.Strings(cols)
	// The rows of the design data hold their values in the way of writing of
	// the column: what is looked for is brought to it too.
	want := map[string]string{}
	isList := map[string]bool{}
	def, _ := x.table(name)
	for _, c := range cols {
		if kwargs[c] == nil {
			continue
		}
		want[c] = fmt.Sprint(kwargs[c])
		if col := def.Column(c); col != nil {
			isList[c] = col.List
			if v, err := x.one(def, col, want[c]); err == nil {
				want[c] = v
			}
		}
	}
	var out []*model.Row
	for _, r := range t.Rows {
		ok := true
		for _, c := range cols {
			if want[c] == "" {
				ok = false
				break
			}
			// A column that holds a list is hit by a row that has the value
			// among its items (appendix B 3.6).
			if isList[c] {
				has := false
				if cell := r.Cells[c]; cell != nil {
					for _, v := range cell.Values {
						has = has || v == want[c]
					}
				}
				if !has {
					ok = false
					break
				}
				continue
			}
			if r.Get(c) != want[c] {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, r)
		}
	}
	if by, _ := kwargs["sort"].(string); by != "" {
		sort.SliceStable(out, func(i, j int) bool { return lessNum(out[i].Get(by), out[j].Get(by)) })
	}
	return out, cols, nil
}

// asked marks a row as read by the columns it was looked up by.
func (x *run) asked(r *model.Row, cols []string) {
	x.touch(r, "")
	for _, c := range cols {
		x.touch(r, c)
	}
}

func lessNum(a, b string) bool {
	x, e1 := strconv.Atoi(a)
	y, e2 := strconv.Atoi(b)
	if e1 == nil && e2 == nil {
		return x < y
	}
	return a < b
}

func (x *run) fnLookup(args []any, kwargs map[string]any) (any, error) {
	rows, cols, err := x.match(args, kwargs)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	if len(rows) > 1 {
		x.warnf("lookup(%v): %d 行が当たりました。最初の 1 行を使います", args[0], len(rows))
	}
	x.asked(rows[0], cols)
	return workRec{rows[0], x}, nil
}

func (x *run) fnFirst(args []any, kwargs map[string]any) (any, error) {
	rows, cols, err := x.match(args, kwargs)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	x.asked(rows[0], cols)
	if by, _ := kwargs["sort"].(string); by != "" {
		x.touch(rows[0], by)
	}
	return workRec{rows[0], x}, nil
}

func (x *run) fnRows(args []any, kwargs map[string]any) (any, error) {
	rows, cols, err := x.match(args, kwargs)
	if err != nil {
		return nil, err
	}
	out := make([]any, len(rows))
	for i, r := range rows {
		x.asked(r, cols)
		out[i] = workRec{r, x}
	}
	return out, nil
}

// fnCovering gives the row whose column holds the most specific network that
// has the address inside: covering('x_ospf_networks', 'prefix', i.ipv4).
// Named arguments narrow the rows to those whose column has the value
// (vrf=i.vrf); an empty value asks for an empty column.
// fnReadAll counts every value of the work rows it is given as read, when the
// step makes its row: read_all(p, d) (spec 14.43; a line of a block that
// another line hides is read, though no value of it is taken). Anything else
// it is given (an empty lookup) is passed over. It gives the number of the
// values.
func (x *run) fnReadAll(args []any, kwargs map[string]any) (any, error) {
	n := 0
	var read func(a any)
	read = func(a any) {
		switch w := a.(type) {
		case workRec:
			x.touch(w.r, "")
			for _, c := range w.r.Columns() {
				x.touch(w.r, c)
				n++
			}
		case []any:
			// A list of rows (what rows(…) gives).
			for _, v := range w {
				read(v)
			}
		}
	}
	for _, a := range args {
		read(a)
	}
	return n, nil
}

// fnUnused counts what of the work tables it is named no step has used so
// far: unused('x_a', 'x_b'). A row no step used counts one, and so does each
// value (not of the key) of a used row that no step read: what would go
// back to "unknown" if no later step used it (the end of derive). It marks
// nothing as used. It is for a step that keeps a whole group of lines as
// they are when a part of them makes no row (spec 14.44.2).
func (x *run) fnUnused(args []any, kwargs map[string]any) (any, error) {
	n := 0
	for _, a := range args {
		name, ok := a.(string)
		if !ok {
			return nil, fmt.Errorf("unused には、作業用の表の名前を書いてください")
		}
		if !strings.HasPrefix(name, "x_") {
			return nil, fmt.Errorf("unused に書けるのは作業用の表（x_ で始まる名前）だけです: %s", name)
		}
		t := x.ds.Tables[name]
		if t == nil {
			continue
		}
		for _, r := range t.Rows {
			cols, ok := x.used[r]
			if !ok {
				n++
				continue
			}
			isKey := map[string]bool{}
			for _, k := range r.Key {
				isKey[k.Name] = true
			}
			for _, c := range r.Columns() {
				if !isKey[c] && !cols[c] {
					n++
				}
			}
		}
	}
	return n, nil
}

func (x *run) fnCovering(args []any, kwargs map[string]any) (any, error) {
	if len(args) != 3 {
		return nil, fmt.Errorf("covering には、表・列・アドレスの 3 つを書いてください")
	}
	name, _ := args[0].(string)
	col, _ := args[1].(string)
	addr := fmt.Sprint(args[2])
	t := x.ds.Tables[name]
	if t == nil || args[2] == nil || addr == "" {
		return nil, nil
	}
	if _, err := netx.IP(addr); err != nil {
		return nil, nil // "dhcp", "negotiated" …: no address to compare
	}
	conds := make([]string, 0, len(kwargs))
	for c := range kwargs {
		conds = append(conds, c)
	}
	sort.Strings(conds)
	var best *model.Row
	bestLen := -1
rows:
	for _, r := range t.Rows {
		for _, c := range conds {
			want := ""
			if kwargs[c] != nil {
				want = fmt.Sprint(kwargs[c])
			}
			if r.Get(c) != want {
				continue rows
			}
		}
		net := r.Get(col)
		if ok, err := netx.InNet(addr, net); err != nil || !ok {
			continue
		}
		if n, _ := netx.PrefixLen(net); n > bestLen {
			best, bestLen = r, n
		}
	}
	if best == nil {
		return nil, nil
	}
	x.touch(best, col)
	for _, c := range conds {
		x.touch(best, c)
	}
	return workRec{best, x}, nil
}

func (x *run) derive() {
	for _, d := range x.p.Derives {
		t := x.ds.Tables[d.For]
		if t == nil || !x.onlyIf(d) {
			continue
		}
		for _, src := range append([]*model.Row{}, t.Rows...) {
			x.touched = map[*model.Row]map[string]bool{}
			x.touch(src, "")
			err := x.deriveOne(d, src)
			if err != nil {
				reason := fmt.Sprintf("パックのまとめる規則が行を作れませんでした: %v（パックを直す人へ: 規則 %s）", err, d.ID)
				if msg, ok := said(err); ok {
					reason = msg
					x.warnf("%s: %s", x.rowName(d.For, src), msg)
				} else {
					x.warnf("%s: パックのまとめる規則が止まりました: %v（パックを直す人へ: 規則 %s）", x.rowName(d.For, src), err, d.ID)
				}
				for r := range x.touched {
					x.failed[r] = reason
				}
			}
			x.touched = nil
		}
	}

	// A work row, or a value of it, that no derive used goes back to "unknown":
	// being parked in a work table is not being taken.
	for _, name := range x.ds.TableNames() {
		if !strings.HasPrefix(name, "x_") {
			continue
		}
		for _, r := range x.ds.Tables[name].Rows {
			cols, ok := x.used[r]
			if !ok {
				lines := originLines(r.Origins)
				for _, c := range r.Cells {
					lines = append(lines, originLines(c.Origins)...)
				}
				reason := x.failed[r]
				if reason == "" {
					reason = fmt.Sprintf("パックはこの行を読みましたが、パラメータブックに入れる先がありませんでした（パックを直す人へ: 作業用の表 %s が、まとめる規則に使われていません）", name)
				}
				x.back(lines, reason)
				continue
			}
			isKey := map[string]bool{}
			for _, k := range r.Key {
				isKey[k.Name] = true
			}
			for _, col := range r.Columns() {
				if !isKey[col] && !cols[col] {
					x.back(originLines(r.Cells[col].Origins), fmt.Sprintf("パックはこの行の値を読みましたが、パラメータブックに入れていません（パックを直す人へ: 作業用の表 %s の %s を、まとめる規則が使っていません）", name, col))
				}
			}
		}
	}
}

// said gives what a rule or a step of the pack said itself about a line it
// does not take (fail(…) in one of its values): a text for a person, shown
// without the expression around it.
func said(err error) (string, bool) {
	var te *tmpl.Error
	if errors.As(err, &te) && te.Said {
		return te.Msg, true
	}
	return "", false
}

func originLines(os []model.Origin) []int {
	var out []int
	for _, o := range os {
		if o.Line > 0 {
			out = append(out, o.Line)
		}
	}
	return out
}

// ref notes on a line a cell that a derive rule filled from it, so that the
// line points at the design data and not only at the work table in between.
func (x *run) ref(line int, row *model.Row, col string) {
	if line < 1 || line > len(x.res.Lines) || strings.HasPrefix(row.Table, "x_") {
		return
	}
	l := &x.res.Lines[line-1]
	r := Ref{row.Table, row.KeyText(), col}
	for _, have := range l.Refs {
		if have == r {
			return
		}
	}
	n := len(l.Refs)
	x.undoable(func() { l.Refs = l.Refs[:n] })
	l.Refs = append(l.Refs, r)
}

// undoable notes how to take back what a step with "each" is doing, in case
// a later item of the list fails: a step makes all of its rows or none.
func (x *run) undoable(f func()) {
	if x.undo != nil {
		*x.undo = append(*x.undo, f)
	}
}

// keep notes a cell as it is, before a step with "each" changes it.
func (x *run) keep(r *model.Row, col string) {
	if x.undo == nil {
		return
	}
	var old *model.Cell
	if c := r.Cells[col]; c != nil {
		old = &model.Cell{Values: append([]string(nil), c.Values...), List: c.List, Origins: append([]model.Origin(nil), c.Origins...)}
	}
	x.undoable(func() {
		if old == nil {
			delete(r.Cells, col)
		} else {
			r.Cells[col] = old
		}
	})
}

// take takes a row out of the data so that it can be put back.
func (x *run) take(r *model.Row) {
	if at := x.ds.Index(r); at >= 0 {
		x.undoable(func() { x.ds.Restore(r, at) })
	}
	x.ds.Remove(r)
}

// remove takes out of the design data a row whose settings stand in another
// table (appendix B 3.6). Its lines stay read; they point at the row no more.
func (x *run) remove(r *model.Row) {
	x.take(r)
	gone := Ref{Table: r.Table, Key: r.KeyText()}
	for i := range x.res.Lines {
		l := &x.res.Lines[i]
		if x.undo != nil {
			old := append([]Ref(nil), l.Refs...)
			x.undoable(func() { l.Refs = old })
		}
		kept := l.Refs[:0]
		for _, have := range l.Refs {
			if have.Table != gone.Table || have.Key != gone.Key {
				kept = append(kept, have)
			}
		}
		l.Refs = kept
	}
}

// back turns lines back to "unknown".
func (x *run) back(lines []int, reason string) {
	for _, n := range lines {
		l := &x.res.Lines[n-1]
		if l.State == Taken {
			l.State, l.Reason, l.Refs = Unknown, reason, nil
		}
	}
}

func (x *run) deriveOne(d *pack.Derive, src *model.Row) error {
	vars := map[string]any{d.As: workRec{src, x}, "device": x.device}
	let := func(kv model.KV) error {
		v, err := x.eng.Eval(kv.Value, vars)
		if err != nil {
			return fmt.Errorf("let %s（%s）: %w", kv.Name, kv.Value, err)
		}
		if v == nil {
			// So that `prof.transform_set` of a missing row is empty, not an error.
			v = rowRec{}
		}
		vars[kv.Name] = v
		return nil
	}
	// Most rows of a table are not what a step is for: its "when" says no.
	// So the values of "let" that "when" reads are worked out first, and the
	// others only for a row the step takes. What a value of "let" looked at
	// counts only when the step makes a row (touched), so a row the step
	// leaves is the same either way. (With "each" the "when" is asked for
	// every item, after all of "let".)
	if d.When != "" && d.Each == "" && len(d.Let) > 0 {
		need := whenNeeds(d)
		for i, kv := range d.Let {
			if need[i] {
				if err := let(kv); err != nil {
					return err
				}
			}
		}
		v, err := x.eng.Eval(d.When, vars)
		if err != nil {
			return fmt.Errorf("when（%s）: %w", d.When, err)
		}
		if !tmpl.Truth(v) {
			return nil
		}
		for i, kv := range d.Let {
			if !need[i] {
				if err := let(kv); err != nil {
					return err
				}
			}
		}
		x.whenHeld = true
		defer func() { x.whenHeld = false }()
		return x.deriveItem(d, src, vars, false)
	}
	for _, kv := range d.Let {
		if err := let(kv); err != nil {
			return err
		}
	}
	return x.deriveItem(d, src, vars, false)
}

// onlyIf tells whether a step runs for the device at all: its "only_if",
// asked once before the rows (appendix B 3.6). What the expression looks at
// is not counted as used (no row is being made). An expression that cannot
// be worked out lets the step run: its own "when" decides then.
func (x *run) onlyIf(d *pack.Derive) bool {
	if d.OnlyIf == "" {
		return true
	}
	v, err := x.eng.Eval(d.OnlyIf, map[string]any{"device": x.device})
	if err != nil {
		x.warnf("%s: only_if（%s）: %v", d.ID, d.OnlyIf, err)
		return true
	}
	return tmpl.Truth(v)
}

// whenNeeds tells which values of "let" the "when" of a step reads, by
// itself or through another value of "let" (by the names in the text of the
// expressions: a name that only looks like one costs a value worked out too
// early, nothing else). A value that needs one that stands after it is
// taken as it comes, in the order of the step.
func whenNeeds(d *pack.Derive) []bool {
	if v, ok := whenNeed.Load(d); ok {
		return v.([]bool)
	}
	need := make([]bool, len(d.Let))
	names := func(text string, mark func(int)) {
		for i, kv := range d.Let {
			if !need[i] && hasName(text, kv.Name) {
				mark(i)
			}
		}
	}
	var mark func(int)
	mark = func(i int) {
		need[i] = true
		names(d.Let[i].Value, mark)
	}
	names(d.When, mark)
	// A value "when" needs may read one that is not needed and stands
	// before it only through a name: the walk above took those too. What is
	// left is worked out after "when", in the order of the step; one of
	// them never stands before a needed one that reads it.
	whenNeed.Store(d, need)
	return need
}

var whenNeed sync.Map // *pack.Derive → []bool

// hasName tells whether the text holds the name as a word of its own.
func hasName(text, name string) bool {
	for from := 0; ; {
		i := strings.Index(text[from:], name)
		if i < 0 {
			return false
		}
		i += from
		j := i + len(name)
		before := i == 0 || !isWord(text[i-1])
		after := j == len(text) || !isWord(text[j])
		if before && after {
			return true
		}
		from = i + 1
	}
}

func isWord(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// deriveItem is the part of a derive after its "let": once for the row, or,
// with "each", once for every item of the list (each tells that vars holds
// an item).
func (x *run) deriveItem(d *pack.Derive, src *model.Row, vars map[string]any, each bool) error {
	if d.Each != "" && !each {
		var list []any
		if tmpl.IsTemplate(d.Each) {
			// A template: every line of what it writes that is not blank is
			// an item, a text (appendix B 3.6). It may loop, which an
			// expression cannot, and include a template of the pack.
			out, err := x.eng.Expand(d.Each, vars)
			if err != nil {
				// The error of an included template says where it stands.
				var te *tmpl.Error
				if errors.As(err, &te) && !te.Said && te.Name != "" && te.Line > 0 {
					return fmt.Errorf("each %s（templates/%s の %d 行目）: %w", d.EachAs, te.Name, te.Line, err)
				}
				return fmt.Errorf("each %s: %w", d.EachAs, err)
			}
			for _, l := range strings.Split(out, "\n") {
				if l = strings.TrimSpace(l); l != "" {
					list = append(list, l)
				}
			}
		} else {
			v, err := x.eng.Eval(d.Each, vars)
			if err != nil {
				return fmt.Errorf("each %s（%s）: %w", d.EachAs, d.Each, err)
			}
			list, _ = v.([]any)
		}
		// All the items or none: what the items before a failing one did
		// is taken back, so no half of the rows stays in the data.
		var undo []func()
		x.undo = &undo
		defer func() { x.undo = nil }()
		for i, item := range list {
			vars[d.EachAs], vars[d.EachAs+"_n"] = item, i+1
			if err := x.deriveItem(d, src, vars, true); err != nil {
				for k := len(undo) - 1; k >= 0; k-- {
					undo[k]()
				}
				return err
			}
		}
		return nil
	}
	if d.When != "" && !x.whenHeld {
		v, err := x.eng.Eval(d.When, vars)
		if err != nil {
			return fmt.Errorf("when（%s）: %w", d.When, err)
		}
		if !tmpl.Truth(v) {
			return nil
		}
	}
	if d.Note != "" {
		text, err := x.eng.Expand(d.Note, vars)
		if err != nil {
			return fmt.Errorf("note（%s）: %w", d.Note, err)
		}
		// A step that goes over many rows may tell once: an empty text is
		// not told.
		if text = strings.TrimSpace(text); text != "" {
			n := len(x.notes)
			x.undoable(func() { x.notes = x.notes[:n] })
			x.notes = append(x.notes, Note{ID: d.ID, Table: src.Table, Row: src, Text: text})
		}
	}
	if d.Remove {
		x.remove(src)
		return nil
	}
	if d.Row == nil {
		var drop *model.Row
		if d.Drop != nil {
			key, err := x.key(d.Drop.Table, d.Drop.Key, vars)
			if err != nil {
				return err
			}
			drop = x.ds.Tables[d.Drop.Table].Find(key)
		}
		for _, c := range d.Clear {
			x.keep(src, c)
			delete(src.Cells, c)
		}
		if drop != nil {
			x.take(drop)
		}
		return nil
	}
	key, err := x.key(d.Row.Table, d.Row.Key, vars)
	if err != nil {
		return err
	}
	into := x.peek(d.Row.Table, key)
	vars["row"] = rowRec{into}
	var writes []write
	for i, s := range append(append([]model.KV{}, d.Set...), d.Append...) {
		col, err := x.eng.Expand(s.Name, vars)
		if err != nil {
			return fmt.Errorf("列の名前（%s）: %w", s.Name, err)
		}
		val, err := x.eng.Expand(s.Value, vars)
		if err != nil {
			return fmt.Errorf("%s: %w（パックを直す人へ: 式 %s）", x.colTitle(into, col), err, s.Value)
		}
		if val == "" {
			continue
		}
		vals, err := x.values(into, col, val, i >= len(d.Set))
		if err != nil {
			return err
		}
		writes = append(writes, write{col: col, vals: vals, append: i >= len(d.Set)})
	}
	// A list that is put anew (adapt.yaml): its items are told like those of
	// "append", and an empty value leaves the column empty.
	for _, s := range d.Replace {
		col, err := x.eng.Expand(s.Name, vars)
		if err != nil {
			return fmt.Errorf("列の名前（%s）: %w", s.Name, err)
		}
		val, err := x.eng.Expand(s.Value, vars)
		if err != nil {
			return fmt.Errorf("%s: %w（パックを直す人へ: 式 %s）", x.colTitle(into, col), err, s.Value)
		}
		w := write{col: col, append: true, replace: true}
		if strings.TrimSpace(val) != "" {
			if w.vals, err = x.values(into, col, val, true); err != nil {
				return err
			}
		} else if t, _ := x.table(into.Table); t != nil && (t.Column(col) == nil || !t.Column(col).List) {
			return fmt.Errorf("replace は値を並べる列に書きます（%s の %s）", into.Table, col)
		}
		writes = append(writes, w)
	}

	// The origin of the new values: the line that opened each row the derive
	// looked at, and the lines behind the values it read.
	seen := map[int]bool{}
	var origins []model.Origin
	for r, cols := range x.touched {
		var ls []int
		if len(r.Origins) > 0 {
			ls = originLines(r.Origins[:1])
		}
		for c := range cols {
			if cell := r.Cells[c]; cell != nil {
				ls = append(ls, originLines(cell.Origins)...)
			}
		}
		for _, l := range ls {
			if !seen[l] {
				seen[l] = true
				origins = append(origins, model.Origin{Kind: "derived", File: x.file, Line: l})
			}
		}
	}
	sort.Slice(origins, func(i, j int) bool { return origins[i].Line < origins[j].Line })
	first := model.Origin{Kind: "derived", File: x.file}
	if len(origins) > 0 {
		first = origins[0]
	}

	// An item added to a list keeps one origin: the line that opened the row
	// the derive goes over.
	item := first
	if ls := originLines(src.Origins); len(ls) > 0 {
		item.Line = ls[0]
	}

	if x.undo != nil {
		if old := x.ds.Tables[d.Row.Table].Find(key); old != nil {
			n := len(old.Origins)
			x.undoable(func() { old.Origins = old.Origins[:n] })
		} else {
			hadTable := x.ds.Tables[d.Row.Table] != nil
			x.undoable(func() {
				if r := x.ds.Tables[d.Row.Table].Find(key); r != nil {
					x.ds.Remove(r)
				}
				if !hadTable {
					x.ds.Drop(d.Row.Table)
				}
			})
		}
	}
	row := x.ds.Open(d.Row.Table, key, first)
	for _, w := range writes {
		x.keep(row, w.col)
		if w.replace {
			delete(row.Cells, w.col)
		}
		if w.append {
			for _, v := range w.vals {
				row.Append(w.col, v, item)
			}
			x.ref(item.Line, row, w.col)
			continue
		}
		old := row.Cells[w.col]
		if row.Set(w.col, w.vals[0], first) && !x.adapting {
			x.warnf("derive %s: %s", d.ID, x.again(row, w.col, old, w.vals[0]))
		}
		row.Cells[w.col].Origins = origins
		for _, o := range origins {
			x.ref(o.Line, row, w.col)
		}
	}
	for r, cols := range x.touched {
		if x.used[r] == nil {
			x.used[r] = map[string]bool{}
			x.undoable(func() { delete(x.used, r) })
		}
		for c := range cols {
			if !x.used[r][c] {
				x.undoable(func() { delete(x.used[r], c) })
			}
			x.used[r][c] = true
		}
	}
	for _, c := range d.Clear {
		x.keep(src, c)
		delete(src.Cells, c)
	}
	return nil
}

// Note is what a step of adapt.yaml tells: the pack wrote a setting in another
// way than the design data has it.
type Note struct {
	ID    string
	Table string
	Row   *model.Row // the row the step went over
	Text  string
}

// Adapt rewrites the design data of one device into what the pack can write
// (appendix B 5.7): the steps of adapt.yaml, in their order. ds holds the rows
// of that device and is changed in place. What is wrong in the pack comes
// back as warnings.
func Adapt(p *pack.Pack, sc *schema.Set, ds *model.Dataset, device string) ([]Note, []string) {
	notes, warns := AdaptPlaced(p, sc, ds, device)
	var out []string
	for _, w := range warns {
		out = append(out, w.Text)
	}
	return notes, out
}

// Warn is a warning of Adapt with the row the step stopped at (nil if
// none), the column the step named or its message names, and the value the
// step proposed for it (spec 14.52).
type Warn struct {
	Text     string
	Row      *model.Row
	Col      string
	Value    string
	HasValue bool
}

// AdaptPlaced is Adapt with the place of each warning.
func AdaptPlaced(p *pack.Pack, sc *schema.Set, ds *model.Dataset, device string) ([]Note, []Warn) {
	if len(p.Adapts) == 0 {
		return nil, nil
	}
	x := &run{p: p, sc: sc, ds: ds, device: device, res: &Result{}, adapting: true,
		used: map[*model.Row]map[string]bool{}, failed: map[*model.Row]string{}}
	x.eng = tmpl.New(tmpl.Options{IfName: p.IfName, IfShort: p.IfShort, Lex: p.Lex, Unlex: p.Unlex})
	x.eng.SetFunc("lookup", x.fnLookup)
	x.eng.SetFunc("first", x.fnFirst)
	x.eng.SetFunc("rows", x.fnRows)
	x.eng.SetFunc("covering", x.fnCovering)
	x.eng.SetFunc("read_all", x.fnReadAll)
	x.eng.SetFunc("unused", x.fnUnused)
	// The column a step names when it stops (col='…'): its place.
	x.eng.SetWhere(func(_, col, _ string) any { return col })
	var placed []Warn
	// A step may include a template of the pack (in a template "each").
	x.eng.SetLoader(func(name string) (string, bool) {
		s, ok := p.Templates[name]
		return s, ok
	})
	for _, d := range p.Adapts {
		t := ds.Tables[d.For]
		if t == nil || !x.onlyIf(d) {
			continue
		}
		for _, src := range append([]*model.Row{}, t.Rows...) {
			told := len(x.notes)
			err := x.deriveOne(d, src)
			if err == nil {
				continue
			}
			// A step that failed did nothing: it does not tell that it did.
			x.notes = x.notes[:told]
			// What the step said itself (fail(…)) is for the person who
			// reads the finding: the table and the row, and the reason.
			// The expression it stood in, and the id of the step, are not.
			before := len(x.res.Warnings)
			if msg, ok := said(err); ok {
				x.warnf("%s: %s", x.rowName(d.For, src), msg)
			} else {
				x.warnf("%s: 置き換えの手順が止まりました: %v（パックを直す人へ: 手順 %s）", x.rowName(d.For, src), err, d.ID)
			}
			for i := before; i < len(x.res.Warnings); i++ {
				w := Warn{Text: x.res.Warnings[i], Row: src}
				var te *tmpl.Error
				if errors.As(err, &te) {
					w.Col = x.namedCol(d.For, te)
					w.Value, w.HasValue = te.Value, te.HasValue && w.Col != ""
				}
				placed = append(placed, w)
			}
		}
	}
	// The warnings of the steps that did not stop (a pack that is wrong)
	// have no place.
	var out []Warn
	j := 0
	for _, t := range x.res.Warnings {
		if j < len(placed) && placed[j].Text == t {
			out = append(out, placed[j])
			j++
			continue
		}
		out = append(out, Warn{Text: t})
	}
	return x.notes, out
}

// namedCol gives the column a failed step is about (spec 14.52): the one
// it named (col='…'), else the longest heading of the table the message
// names.
func (x *run) namedCol(table string, te *tmpl.Error) string {
	t, _ := x.table(table)
	if t == nil {
		return ""
	}
	if col, ok := te.Where.(string); ok && col != "" && t.Column(col) != nil {
		return col
	}
	best, size := "", 0
	for _, c := range t.Columns {
		title := c.Title.JA
		if i := strings.Index(title, "（"); i > 0 {
			title = strings.TrimSpace(title[:i])
		}
		if title != "" && len(title) > size && strings.Contains(te.Msg, title) && !t.IsKey(c.Name) {
			best, size = c.Name, len(title)
		}
	}
	return best
}

// rowName names a row for a person: the title of its table, and its key
// without the device (the finding has the device).
// colTitle names a column of the row by its heading in the book
// (「…」), or by the name inside when the row or column is not known.
func (x *run) colTitle(r *model.Row, col string) string {
	if r != nil {
		if t, _ := x.table(r.Table); t != nil {
			if c := t.Column(col); c != nil && c.Title.JA != "" {
				return "「" + c.Title.JA + "」"
			}
		}
	}
	return "「" + col + "」"
}

// cellName names a column the way the book does: シート「…」の「…」.
func (x *run) cellName(table, col string) string {
	name, head := table, col
	if t, _ := x.table(table); t != nil {
		if t.Title.JA != "" {
			name = t.Title.JA
		}
		if c := t.Column(col); c != nil && c.Title.JA != "" {
			head = c.Title.JA
		}
	}
	return "シート「" + name + "」の「" + head + "」"
}

func (x *run) rowName(table string, r *model.Row) string {
	name := table
	t, _ := x.table(table)
	if t != nil && t.Title.JA != "" {
		name = t.Title.JA
	}
	var key []string
	for _, k := range r.Key {
		if k.Name != "device" && k.Value != "" {
			// The heading of the book, not the name inside (spec 14.47).
			head := k.Name
			if c := t.Column(k.Name); c != nil && c.Title.JA != "" {
				head = c.Title.JA
			}
			key = append(key, head+"="+k.Value)
		}
	}
	if len(key) == 0 {
		return "シート「" + name + "」"
	}
	return "シート「" + name + "」の行（" + strings.Join(key, ",") + "）"
}

// ---- defaults (appendix B 3.7) ----

// vendor notes the pack that read the text on the row of the device. The row
// is made if no line opened it: every text is one device.
func (x *run) vendor() {
	o := model.Origin{Kind: "default"}
	key := []model.KV{{Name: "hostname", Value: x.device}}
	row := x.ds.Tables["devices"].Find(key)
	if row == nil {
		row = x.ds.Open("devices", key, o)
	}
	row.Set("vendor", x.p.ID, o)
}

// FillDefaults puts into design data what Import puts into the empty columns
// of an imported configuration: the kind of each interface, from its name,
// and the defaults of the pack. With explicitOnly, only the columns the
// definitions mark as explicit get their default (spec 9.6). ds holds the
// rows of one device. What is wrong in the pack comes back as text.
func FillDefaults(p *pack.Pack, sc *schema.Set, ds *model.Dataset, device string, explicitOnly bool) []string {
	x := &run{p: p, sc: sc, ds: ds, device: device, res: &Result{}}
	x.eng = p.Engine()
	if explicitOnly {
		x.only = func(_ *schema.Table, c *schema.Column) bool { return c.Explicit }
	}
	x.kinds()
	x.defaults()
	return x.res.Warnings
}

// fill puts a value that no line gave into an empty cell, in the way of
// writing of the column. A value that does not fit is a fault of the pack: it
// is left out and reported.
func (x *run) fill(r *model.Row, col, val, what string) {
	vals := []string{val}
	if t, _ := x.table(r.Table); t != nil {
		c := t.Column(col)
		if c == nil {
			x.warnf("%s: 表 %s に列 %s はありません", what, r.Table, col)
			return
		}
		if c.List {
			vals = items(val)
		}
		for i, v := range vals {
			n, err := x.one(t, c, v)
			if err != nil {
				x.warnf("%s: %v", what, err)
				return
			}
			vals[i] = n
		}
		if c.List {
			for _, v := range vals {
				r.Append(col, v, model.Origin{Kind: "default"})
			}
			return
		}
	}
	r.Set(col, vals[0], model.Origin{Kind: "default"})
}

// kinds fills the kind of an interface from its name, where no rule set it
// (appendix B 2.3).
func (x *run) kinds() {
	t := x.ds.Tables["interfaces"]
	if t == nil {
		return
	}
	for _, r := range t.Rows {
		if r.Get("kind") != "" {
			continue
		}
		if k := x.p.IfKind(r.Get("name")); k != "" {
			x.fill(r, "kind", k, "IF の種類（パックの IF 名の決まり）")
		}
	}
}

func (x *run) defaults() {
	for _, d := range x.p.Defaults {
		t := x.ds.Tables[d.Table]
		if t == nil {
			continue
		}
		for _, r := range t.Rows {
			if r.Get(d.Column) != "" {
				continue
			}
			if x.only != nil {
				st := x.sc.Table(d.Table)
				if c := st.Column(d.Column); c == nil || !x.only(st, c) {
					continue
				}
			}
			if d.When != "" {
				v, err := x.eng.Eval(d.When, map[string]any{"row": rowRec{r}, "device": x.device})
				if err != nil {
					x.warnf("%s の既定値の条件（%s）を調べられません: %v", x.cellName(d.Table, d.Column), d.When, err)
					continue
				}
				if !tmpl.Truth(v) {
					continue
				}
			}
			x.fill(r, d.Column, d.Value, x.cellName(d.Table, d.Column)+" の既定値")
		}
	}
}
