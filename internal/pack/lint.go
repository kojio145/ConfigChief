package pack

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/kojio145/configchief/internal/model"
	"github.com/kojio145/configchief/internal/schema"
	"github.com/kojio145/configchief/internal/tmpl"
)

// LintResult is what the check of a pack against the table definitions found
// (appendix B 8).
type LintResult struct {
	// Problems are faults of the pack: a line that meets one of them cannot be
	// taken in.
	Problems []string
	// Valueless lists the rules that take a line without putting a value
	// anywhere ("id（file）"). They are allowed in two cases only (appendix B
	// 3.2), so a person compares the list with the README of the pack.
	Valueless []string
}

var (
	reTemplate = regexp.MustCompile(`\{\{.*?\}\}|\{%.*?%\}`)
	reLexKind  = regexp.MustCompile(`\b(?:un)?lex\(\s*['"]([^'"]*)['"]`)
)

// Lint checks the tables, columns, keys and fixed values of a pack against
// the table definitions, and the kinds of words against the lexicon.
func Lint(p *Pack, sc *schema.Set) *LintResult {
	res := &LintResult{}
	seen := map[string]bool{}
	problem := func(format string, a ...any) {
		if s := fmt.Sprintf(format, a...); !seen[s] {
			seen[s] = true
			res.Problems = append(res.Problems, s)
		}
	}

	// table gives the definition of a table; nil for a work table and for a
	// table that is not there (reported).
	table := func(where, name string) *schema.Table {
		if strings.HasPrefix(name, "x_") {
			return nil
		}
		t := sc.Table(name)
		if t == nil {
			problem("%s: 表 %s は設計データにありません", where, name)
		}
		return t
	}
	key := func(where string, t *schema.Table, kvs []model.KV) {
		if t == nil {
			return
		}
		for _, kv := range kvs {
			if kv.Name == t.DeviceColumn() || kv.Name == "device" {
				continue // filled by the tool
			}
			if !t.IsKey(kv.Name) {
				problem("%s: %s は表 %s のキーの列ではありません（キーは %s）", where, kv.Name, t.Name, strings.Join(t.Key, ", "))
				continue
			}
			fixed(problem, where, t, t.Column(kv.Name), kv.Value, false)
		}
	}
	values := func(where string, t *schema.Table, kvs []model.KV, app bool) {
		if t == nil {
			return
		}
		for _, kv := range kvs {
			if reTemplate.MatchString(kv.Name) {
				// A name made by a template ("acl_{{ dir }}"): some column must fit.
				if !anyColumn(t, kv.Name) {
					problem("%s: 表 %s に、%s に当たる列がありません", where, t.Name, kv.Name)
				}
				continue
			}
			c := t.Column(kv.Name)
			switch {
			case c == nil:
				problem("%s: 表 %s に列 %s はありません", where, t.Name, kv.Name)
			case t.IsKey(kv.Name):
				problem("%s: %s の %s はキーの列です。値は row の key に書きます", where, t.Name, kv.Name)
			case c.List && !app:
				problem("%s: %s の %s は値を並べる列です。append で入れます", where, t.Name, kv.Name)
			case !c.List && app:
				problem("%s: %s の %s は値が 1 つの列です。set で入れます", where, t.Name, kv.Name)
			default:
				fixed(problem, where, t, c, kv.Value, app)
			}
		}
	}

	// A borrowed rule is checked once more for each table it is used under.
	type visit struct {
		r     *Rule
		table string
	}
	visited := map[visit]bool{}
	valueless := map[string]bool{}
	var walk func(rs []*Rule, open string)
	walk = func(rs []*Rule, open string) {
		for _, r := range rs {
			if visited[visit{r, open}] {
				continue
			}
			visited[visit{r, open}] = true
			where := at(r.File, r.Line, "規則 "+r.ID)
			now := open
			if r.Row != nil {
				now = r.Row.Table
				key(where, table(where, now), r.Row.Key)
			}
			if len(r.Set)+len(r.Append) > 0 && now != "" {
				t := table(where, now)
				values(where, t, r.Set, false)
				values(where, t, r.Append, true)
			}
			for _, e := range r.Emit {
				t := table(where, e.Table)
				key(where, t, e.Key)
				values(where, t, e.Set, false)
				values(where, t, e.Append, true)
			}
			if r.Ignore == "" && r.SameAs == "" && r.Row == nil && len(r.Set)+len(r.Append)+len(r.Emit) == 0 {
				valueless[r.ID+"（"+r.File+"）"] = true
			}
			walk(r.Children, now)
			walk(r.Borrowed, now)
		}
	}
	walk(p.Rules, "")

	for _, d := range p.Derives {
		where := at(d.File, d.Line, "derive "+d.ID)
		if !strings.HasPrefix(d.For, "x_") && sc.Table(d.For) == nil {
			problem("%s: for の表 %s は設計データにありません", where, d.For)
		}
		if d.Remove {
			continue
		}
		t := table(where, d.Row.Table)
		key(where, t, d.Row.Key)
		values(where, t, d.Set, false)
		values(where, t, d.Append, true)
	}

	// The steps of adapt.yaml work on design data only.
	for _, d := range p.Adapts {
		where := at(d.File, d.Line, "adapt "+d.ID)
		ft := sc.Table(d.For)
		if ft == nil {
			problem("%s: for の表 %s は設計データにありません", where, d.For)
			continue
		}
		for _, c := range d.Clear {
			switch {
			case ft.Column(c) == nil:
				problem("%s: clear の列 %s は、表 %s にありません", where, c, d.For)
			case ft.IsKey(c):
				problem("%s: clear でキーの列 %s は空にできません", where, c)
			}
		}
		if d.Drop != nil {
			key(where, table(where, d.Drop.Table), d.Drop.Key)
		}
		if d.Row == nil {
			continue
		}
		t := table(where, d.Row.Table)
		key(where, t, d.Row.Key)
		values(where, t, d.Set, false)
		values(where, t, d.Append, true)
		values(where, t, d.Replace, true)
	}

	for _, d := range p.Defaults {
		where := at("defaults.yaml", d.Line, fmt.Sprintf("defaults %s.%s", d.Table, d.Column))
		t := table(where, d.Table)
		if t == nil {
			continue
		}
		c := t.Column(d.Column)
		if c == nil {
			problem("%s: 表 %s に列 %s はありません", where, d.Table, d.Column)
			continue
		}
		fixed(problem, where, t, c, d.Value, c.List)
	}

	for _, e := range p.exprs() {
		for _, m := range reLexKind.FindAllStringSubmatch(e.text, -1) {
			if _, ok := p.Lexicon[m[1]]; !ok {
				problem("%s: 語の種類「%s」が lexicon.yaml にありません", e.where, m[1])
			}
		}
	}

	// What a model does not have (G-607): a table of the design data, and
	// an expression that can be read.
	eng := tmpl.New(tmpl.Options{})
	for _, m := range p.Models {
		for _, u := range m.Unsupported {
			where := fmt.Sprintf("models.yaml %s unsupported %s", m.ID, u.Name)
			if table(where, u.Table) == nil {
				continue
			}
			if u.When != "" {
				if err := eng.Check(where, "{{ "+u.When+" }}"); err != nil {
					problem("%s: when「%s」が読めません（%v）", where, u.When, err)
				}
			}
		}
	}
	// What a series does not have (G-607), as for a model.
	for _, sr := range p.Series {
		for _, u := range sr.Unsupported {
			where := fmt.Sprintf("models.yaml series %s unsupported %s", sr.ID, u.Name)
			if table(where, u.Table) == nil {
				continue
			}
			if u.When != "" {
				if err := eng.Check(where, "{{ "+u.When+" }}"); err != nil {
					problem("%s: when「%s」が読めません（%v）", where, u.When, err)
				}
			}
		}
	}
	// The columns of the row of a port (models.yaml names.port_columns,
	// port_both): columns of the interfaces.
	if p.Names != nil {
		for _, c := range append(append([]string{}, p.Names.PortColumns...), p.Names.PortBoth...) {
			where := "models.yaml names port_columns・port_both"
			if t := table(where, "interfaces"); t != nil && t.Column(c) == nil {
				problem("%s: 表 interfaces に列 %s がありません", where, c)
			}
		}
	}
	// The functions that came with a version (G-615, G-616): a table, a
	// column of it, and an expression that can be read.
	for _, v := range p.Since {
		where := fmt.Sprintf("models.yaml since %s（%s）", v.Name, v.Version)
		t := table(where, v.Table)
		if t == nil {
			continue
		}
		if v.Column != "" && t.Column(v.Column) == nil {
			problem("%s: 表 %s に列 %s がありません", where, v.Table, v.Column)
		}
		if v.When != "" {
			if err := eng.Check(where, "{{ "+v.When+" }}"); err != nil {
				problem("%s: when「%s」が読めません（%v）", where, v.When, err)
			}
		}
	}

	for _, s := range lintBasic(p, sc, eng) {
		problem("%s", s)
	}

	for id := range valueless {
		res.Valueless = append(res.Valueless, id)
	}
	sort.Strings(res.Valueless)
	return res
}

// fixed checks a value that is written out in the pack (no template in it)
// against the type of its column.
func fixed(problem func(string, ...any), where string, t *schema.Table, c *schema.Column, val string, list bool) {
	if c == nil || val == "" || reTemplate.MatchString(val) {
		return
	}
	vals := []string{val}
	if list {
		vals = strings.FieldsFunc(val, func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
	}
	for _, v := range vals {
		if _, err := c.Normalize(v); err != nil {
			problem("%s: %s の %s: %v", where, t.Name, c.Name, err)
		}
	}
}

// anyColumn tells whether a column name made by a template can be the name
// of a column: the template parts stand for any letters.
func anyColumn(t *schema.Table, name string) bool {
	var sb strings.Builder
	sb.WriteString("^")
	last := 0
	for _, loc := range reTemplate.FindAllStringIndex(name, -1) {
		sb.WriteString(regexp.QuoteMeta(name[last:loc[0]]) + `\w*`)
		last = loc[1]
	}
	sb.WriteString(regexp.QuoteMeta(name[last:]) + "$")
	re := regexp.MustCompile(sb.String())
	for _, c := range t.Columns {
		if re.MatchString(c.Name) {
			return true
		}
	}
	return false
}

// expr is one expression or template of a pack, with the place it stands in.
type expr struct {
	where string // for a message of the check against the tables: "… 規則 id"
	at    string // for a message of the loading: "file:line id"
	what  string // "when", "set speed" …
	text  string
	code  bool // an expression (when, let, each, only_if); else a template
}

// exprs lists every expression and template of the rules, the derives, the
// steps of adapt.yaml and the defaults.
func (p *Pack) exprs() []expr {
	var out []expr
	var where, place string
	code := func(what, text string) {
		if text != "" {
			out = append(out, expr{where, place, what, text, true})
		}
	}
	pairs := func(what string, lists ...[]model.KV) {
		for _, l := range lists {
			for _, kv := range l {
				out = append(out, expr{where, place, what + " の列の名前", kv.Name, false})
				if kv.Value != "" {
					out = append(out, expr{where, place, what + " " + kv.Name, kv.Value, false})
				}
			}
		}
	}
	lets := func(l []model.KV) {
		for _, kv := range l {
			code("let "+kv.Name, kv.Value)
		}
	}
	seen := map[*Rule]bool{}
	var walk func(rs []*Rule)
	walk = func(rs []*Rule) {
		for _, r := range rs {
			if seen[r] {
				continue
			}
			seen[r] = true
			where, place = at(r.File, r.Line, "規則 "+r.ID), at(r.File, r.Line, r.ID)
			code("when", r.When)
			if r.Row != nil {
				pairs("key", r.Row.Key)
			}
			pairs("set", r.Set)
			pairs("append", r.Append)
			for _, e := range r.Emit {
				pairs("emit の key", e.Key)
				pairs("emit の set", e.Set)
				pairs("emit の append", e.Append)
			}
			walk(r.Children)
		}
	}
	walk(p.Rules)
	step := func(kind string, d *Derive) {
		where, place = at(d.File, d.Line, kind+" "+d.ID), at(d.File, d.Line, d.ID)
		code("when", d.When)
		code("only_if", d.OnlyIf)
		if tmpl.IsTemplate(d.Each) {
			out = append(out, expr{where, place, "each " + d.EachAs, d.Each, false})
		} else {
			code("each "+d.EachAs, d.Each)
		}
		lets(d.Let)
		if d.Row != nil {
			pairs("key", d.Row.Key)
		}
		if d.Drop != nil {
			pairs("drop の key", d.Drop.Key)
		}
		pairs("set", d.Set)
		pairs("append", d.Append)
		pairs("replace", d.Replace)
		if d.Note != "" {
			out = append(out, expr{where, place, "note", d.Note, false})
		}
	}
	for _, d := range p.Derives {
		step("derive", d)
	}
	for _, d := range p.Adapts {
		step("adapt", d)
	}
	for _, d := range p.Defaults {
		name := fmt.Sprintf("defaults %s.%s", d.Table, d.Column)
		where, place = at("defaults.yaml", d.Line, name), at("defaults.yaml", d.Line, name)
		code("when", d.When)
	}
	return out
}
