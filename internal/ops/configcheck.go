package ops

import (
	"fmt"
	"os"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/caserule"
	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/compare"
	"github.com/kojio145/configchief/internal/convert"
	"github.com/kojio145/configchief/internal/fsx"
	"github.com/kojio145/configchief/internal/importer"
	"github.com/kojio145/configchief/internal/model"
	"github.com/kojio145/configchief/internal/project"
	"github.com/kojio145/configchief/internal/textdiff"
	"github.com/kojio145/configchief/internal/tmpl"
)

// ConfigCheck reads input/new as it is and checks it without a book (spec
// 14.35): the values, the pairs, the rules of the case and the bundled ones
// on the text that was written, the samples and the bases. It writes
// out/<time>/reports/config_check.xlsx and .html.
//
// Owner: m33-core.
func (e *Env) ConfigCheck(opt ConfigCheckOptions, now time.Time) (*ConfigCheckOutcome, error) {
	return e.configCheck(opt, now, true)
}

// RecheckConfigs is ConfigCheck that writes nothing: a screen runs it again
// after an approval, and keeps the report it wrote before.
func (e *Env) RecheckConfigs(opt ConfigCheckOptions, now time.Time) (*ConfigCheckOutcome, error) {
	return e.configCheck(opt, now, false)
}

// The reasons a column of the table of signals or a check was not run.
const (
	ccNoGenerate = "新規コンフィグのチェックでは生成しないため、行っていません"
	ccNoModel    = "このチェックには、機種を書く所がありません"
	ccNoRules    = "当たるルールがありません（rules/ の案件のルールと、パックの基本ルール）"
	ccNoBook     = "パラメータブックに、この機器がありません"
	ccNoSample   = "この機器に当たる見本がありません"
)

// newConf is one new configuration that was imported.
type newConf struct {
	host, pack string
	file       *File
	res        *importer.Result
	text       string // the text of the file
	// shown gives a line (from 1) for the evidence of a finding: the secret
	// values masked whatever the case says (spec 14.35.6 item 4); plain
	// gives it as the text of the result shows it (secrets.mask_in_reports).
	shown, plain func(line int) string
	// marks gives the lines (from 1) of a finding by its key, for the
	// findings that know their lines themselves.
	marks map[string][]int
	// rows gives the lines that fed a row of the design data, by the table
	// and the key a finding names (check.RefOf).
	rows map[string]*rowLines
}

type rowLines struct {
	row   *model.Row // the row itself, for the values of its cells
	byCol map[string][]int
	open  []int // the lines that opened the row
	all   []int
}

func (d *newConf) mark(key string, lines ...int) {
next:
	for _, l := range lines {
		if l <= 0 {
			continue
		}
		for _, have := range d.marks[key] {
			if have == l {
				continue next
			}
		}
		d.marks[key] = append(d.marks[key], l)
	}
}

// linesOf gives the lines of the new configuration a finding is about.
func (d *newConf) linesOf(f check.Finding) []int {
	if ls := d.marks[f.Key]; len(ls) > 0 {
		return ls
	}
	if f.Line > 0 {
		return []int{f.Line}
	}
	if f.Ref.Table == "" {
		return nil
	}
	r := d.rows[f.Ref.Table+"\x00"+f.Ref.Key]
	if r == nil {
		return nil
	}
	if ls := r.byCol[f.Ref.Column]; f.Ref.Column != "" && len(ls) > 0 {
		// A cell a rule put together from many lines (an OSPF interface
		// from the interface and the network statements) names them all:
		// the lines that hold the value of the cell are the ones a person
		// looks for (spec 14.37.1). None holds it as it is written (a mask
		// in another form): all of them, as before.
		if len(ls) > 1 && r.row != nil {
			if v := r.row.Get(f.Ref.Column); v != "" {
				var with []int
				for _, l := range ls {
					if l >= 1 && l <= len(d.res.Lines) && hasToken(d.res.Lines[l-1].Text, v) {
						with = append(with, l)
					}
				}
				if len(with) > 0 {
					return with
				}
			}
		}
		return ls
	}
	// The row as a whole, or a column no line gave (a default): the line
	// that opened the row.
	if len(r.open) > 0 {
		return r.open[:1]
	}
	if len(r.all) > 0 {
		return r.all[:1]
	}
	return nil
}

// newDevice reads what a new configuration is made of for the check.
func (e *Env) newDevice(f *File, text string) *newConf {
	r := f.Result
	d := &newConf{host: r.Device, pack: f.Pack, file: f, res: r, text: text, marks: map[string][]int{}, rows: map[string]*rowLines{}}
	sealed := *e
	sealed.screen = true // the evidence masks the secrets always
	ms, mp := sealed.newMasker(r), e.newMasker(r)
	d.shown = func(line int) string {
		if line < 1 || line > len(r.Lines) {
			return ""
		}
		return ms.text(r.Lines[line-1])
	}
	d.plain = func(line int) string {
		if line < 1 || line > len(r.Lines) {
			return ""
		}
		return mp.text(r.Lines[line-1])
	}
	idx := rowIndex(r.Data)
	for _, l := range r.Lines {
		for _, ref := range l.Refs {
			row := idx[ref.Table+"\x00"+ref.Key]
			if row == nil {
				continue
			}
			t := e.Schema.Table(ref.Table)
			if t == nil {
				continue
			}
			k := ref.Table + "\x00" + check.RefOf(t, row, "").Key
			rl := d.rows[k]
			if rl == nil {
				rl = &rowLines{row: row, byCol: map[string][]int{}}
				d.rows[k] = rl
			}
			if ref.Column == "" {
				rl.open = appendLine(rl.open, l.Line)
			} else {
				rl.byCol[ref.Column] = appendLine(rl.byCol[ref.Column], l.Line)
			}
			rl.all = appendLine(rl.all, l.Line)
		}
	}
	return d
}

// hasToken tells whether a line holds a value as a word of its own: not
// within a longer word, a number or an address.
func hasToken(text, v string) bool {
	inWord := func(c byte) bool {
		return c == '.' || c == '_' || c == ':' || c == '/' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
	}
	for from := 0; ; {
		i := strings.Index(text[from:], v)
		if i < 0 {
			return false
		}
		i += from
		end := i + len(v)
		if (i == 0 || !inWord(text[i-1])) && (end == len(text) || !inWord(text[end])) {
			return true
		}
		from = i + 1
	}
}

func appendLine(list []int, n int) []int {
	if len(list) > 0 && list[len(list)-1] == n {
		return list
	}
	return append(list, n)
}

// ConfigCheckBases tells which bases can be used now and why the others
// cannot (spec 14.35.4), for the boxes of the screen. Nothing is read but
// the case folder; nothing is written.
func (e *Env) ConfigCheckBases() []BaseState {
	_, bk, err := e.readBook()
	bookErr := ""
	if err != nil {
		bookErr = err.Error()
	}
	return e.baseStates(bk, bookErr, ConfigCheckOptions{})
}

// baseStates tells what each base needs and whether the options pick it.
func (e *Env) baseStates(bk *book.Book, bookErr string, opt ConfigCheckOptions) []BaseState {
	noBook := e.Proj.Config.Book + " がありません"
	if bookErr != "" {
		noBook = "パラメータブックを読めません（" + bookErr + "）"
	}
	var out []BaseState
	for _, name := range ConfigBases {
		s := BaseState{Name: name}
		switch name {
		case BaseBook:
			s.Usable, s.Why = bk != nil, noBook
		case BaseOld:
			paths, err := e.Proj.Inputs("old")
			switch {
			case err != nil:
				s.Why = err.Error()
			case len(paths) == 0:
				s.Why = "input/old にファイルがありません（この画面の「旧コンフィグ」の枠に置けます）"
			default:
				s.Usable = true
			}
		case BaseCustomer:
			rules, err := e.mappings()
			switch {
			case err != nil:
				s.Why = err.Error()
			case len(rules) == 0:
				s.Why = "mappings/ に列の割り当てがありません"
			default:
				s.Usable = true
			}
		case BaseGenerated:
			switch {
			case bk == nil:
				s.Why = noBook
			case len(book.Hosts(bk.Data)) == 0:
				s.Why = "パラメータブックの機器のシートに、機器がありません"
			default:
				s.Usable = true
			}
		case BaseSamples:
			s.Usable, s.Why = e.HasSamples(), "samples/ に見本がありません"
		}
		if s.Usable {
			s.Why = ""
			s.Used = opt.basePicked(name)
			if !s.Used {
				s.Why = "使わない基準に選びました"
			}
		}
		out = append(out, s)
	}
	return out
}

// configCheck is ConfigCheck; write false writes nothing.
func (e *Env) configCheck(opt ConfigCheckOptions, now time.Time, write bool) (*ConfigCheckOutcome, error) {
	if opt.BasesGiven {
		for _, b := range opt.Bases {
			if !has(ConfigBases, strings.ToLower(strings.TrimSpace(b))) {
				return nil, fmt.Errorf("「%s」は基準にできません（%s か none）", b, strings.Join(ConfigBases, "・"))
			}
		}
	}
	src, err := e.importSide("new", "")
	if err != nil {
		return nil, err
	}
	realRaw, realBk, err := e.readBook()
	bookErr := ""
	if err != nil {
		bookErr, realBk = err.Error(), nil
	}
	bases := e.baseStates(realBk, bookErr, opt)
	used := map[string]bool{}
	for _, b := range bases {
		if opt.BasesGiven && opt.basePicked(b.Name) && !b.Usable {
			return nil, fmt.Errorf("基準「%s」（%s）は使えません: %s", BaseTitle(b.Name), b.Name, b.Why)
		}
		used[b.Name] = b.Used
	}
	approvals, err := e.Proj.Approvals()
	if err != nil {
		return nil, err
	}
	caseRules, ruleInputs, err := e.caseRules()
	if err != nil {
		return nil, err
	}

	// The new configurations that were imported, and the fingerprints of
	// every file of input/new.
	var devs []*newConf
	var inputs []InputFile
	for _, f := range src.Files {
		data, err := os.ReadFile(e.Proj.Path(f.Path))
		if err == nil {
			inputs = append(inputs, InputFile{Path: f.Path, SHA256: sha(data)})
		}
		if f.Result == nil {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%s を読めません（%s）", f.Path, fsx.Why(err))
		}
		devs = append(devs, e.newDevice(f, project.Decode(data)))
	}
	byHost := map[string]*newConf{}
	var hostsNew []string
	for _, d := range devs {
		byHost[d.host] = d
		hostsNew = append(hostsNew, d.host)
	}
	shown := map[string]bool{}
	for _, h := range opt.Devices {
		if h = strings.TrimSpace(h); h == "" {
			continue
		}
		if byHost[h] == nil {
			return nil, fmt.Errorf("機器「%s」は、input/new から取り込んだ機器にありません", h)
		}
		shown[h] = true
	}
	if len(shown) == 0 {
		for _, h := range hostsNew {
			shown[h] = true
		}
	}
	var groups map[string][]string
	if realBk != nil {
		groups = book.Groups(realBk.Data)
	}

	// The book made in the head only, from the new configurations as they
	// are (book --from new), with the groups of the book of the case: a
	// rule for "@group" finds its devices.
	draft := model.NewDataset("new")
	for _, name := range src.Data.TableNames() {
		for _, r := range src.Data.Tables[name].Rows {
			if name == "devices" && len(groups[r.Get("hostname")]) > 0 {
				c := *r
				c.Cells = map[string]*model.Cell{}
				for k, v := range r.Cells {
					c.Cells[k] = v
				}
				c.Cells["group"] = &model.Cell{Values: append([]string{}, groups[r.Get("hostname")]...), List: true}
				r = &c
			}
			draft.Adopt(r)
		}
	}
	raw, _, err := book.Update(nil, e.Proj.Config.Book, e.Schema, e.lang(), book.Change{Data: draft})
	if err != nil {
		return nil, err
	}
	x := *e
	x.draftBook = raw
	_, bk, err := x.readBook()
	if err != nil {
		return nil, err
	}
	ds, expandProblems := bk.Expand(e.Schema)
	hosts := book.Hosts(ds)
	devRows := map[string]*model.Row{}
	if t := ds.Tables["devices"]; t != nil {
		for _, r := range t.Rows {
			devRows[r.Get("hostname")] = r
		}
	}

	out := &ConfigCheckOutcome{
		GenerateOutcome: &GenerateOutcome{Options: GenOptions{CheckOnly: true, Dry: !write}, Dir: e.outDirName(now), Tally: check.NewTally(),
			Approvals: approvals, Hits: map[string]int{}, Refused: map[string]string{}, Disabled: map[string]bool{},
			hosts: hosts, data: ds},
		Check: opt, Bases: bases, Files: src.Files,
	}
	if realBk != nil {
		out.data = realBk.Data
	}
	if cfg, err := os.ReadFile(e.Proj.Path(project.ConfigFile)); err == nil {
		out.Inputs = append(out.Inputs, InputFile{Path: project.ConfigFile, SHA256: sha(cfg)})
	}
	out.Inputs = append(out.Inputs, inputs...)
	if used[BaseBook] || used[BaseOld] || used[BaseGenerated] {
		out.Inputs = append(out.Inputs, InputFile{Path: e.Proj.Config.Book, SHA256: sha(realRaw)})
	}
	out.Inputs = append(out.Inputs, ruleInputs...)
	tally := out.Tally
	var findings []check.Finding

	// The values, the pairs and the models (spec 14.35.2 step 2), on the
	// book in the head. The cells of that book are nowhere: the findings
	// point at the lines of the configurations instead.
	if len(hosts) > 0 {
		in := check.Input{
			Schema: e.Schema, Data: ds, Book: bk.Data,
			HasPack:      func(id string) bool { return e.Packs[id] != nil },
			Reads:        e.packReads,
			Models:       e.packModels,
			Placeholders: e.Proj.Config.Checks.Placeholders,
			PackIDs:      e.packIDs(),
		}
		var vs []check.Finding
		vs = append(vs, check.Values(in, tally)...)
		in.Filled, _, _ = x.bookData(bk)
		vs = append(vs, check.Cross(in, tally)...)
		vs = append(vs, x.bookFindings(bk, ds, expandProblems, out.GenerateOutcome)...)
		// The checks of the models; what they tell of the generation (G)
		// is left out, with what they count of it.
		mt := check.NewTally()
		for _, h := range hosts {
			vs = append(vs, check.ModelFunctions(in, h, mt)...)
			vs = append(vs, check.SeriesFunctions(in, h, mt)...)
		}
		keepTally(tally, mt)
		for _, f := range vs {
			// V-114 (no model): this check has no place to write a model
			// into (spec 14.37.1).
			if check.Kind(f.RuleID) == "G" || f.RuleID == "V-114" {
				continue
			}
			f.At = ""
			findings = append(findings, f)
		}
		// What the book in the head says is no note of the person's book.
		out.Notes = append(out.Notes, out.BookNotes...)
		out.BookNotes = nil
	}
	tally.Skip("V-113", "", ccNoGenerate)
	tally.Skip("V-114", "", ccNoModel)

	// The files that were not imported (N-902), and the lines that were not
	// read (N-901).
	tally.Look("N-902", "", len(src.Files))
	var excels []string
	for _, f := range src.Files {
		if f.Result != nil || f.Left != "" || f.Err == "" {
			continue
		}
		// An Excel file whose columns were not picked yet is no file that
		// could not be read: it is told (spec 14.36.2).
		if IsExcel(f.Path) {
			excels = append(excels, path.Base(f.Path))
			continue
		}
		nf := migFinding("N-902", "", model.Ref{}, "ファイルを取り込めませんでした: "+f.Err, model.KV{Name: "ファイル", Value: f.Path})
		nf.At = f.Path
		findings = append(findings, nf)
	}
	if len(excels) > 0 {
		out.Notes = append(out.Notes, fmt.Sprintf("Excel のファイル（%s）は、チェックでは読みません。列を選んでコンフィグにするときは、この画面の「列を選んで読む」を押してください", strings.Join(excels, "、")))
	}
	jd, err := e.judging(src, e.sideView(src))
	if err != nil {
		return nil, err
	}
	// The lines that were not read are told after the bases: with the old
	// base, they are set beside the old configuration (spec 14.42.3). They
	// keep their place in the findings.
	unreadAt := len(findings)

	// The rules on the text that was written, and on the design data.
	var packIDs []string
	for _, d := range devs {
		if !has(packIDs, d.pack) {
			packIDs = append(packIDs, d.pack)
		}
	}
	sort.Strings(packIDs)
	basic, basicInputs, err := e.basicRules(packIDs)
	if err != nil {
		return nil, err
	}
	out.Inputs = append(out.Inputs, basicInputs...)
	rules := append(append([]*caserule.Rule{}, caseRules...), basic...)
	out.CaseRules = rules
	targeted := map[string]bool{}
	findings = append(findings, e.runRules(rules, devs, ds, devRows, targeted, out, tally)...)

	// The bases (spec 14.35.4).
	ran := map[string]map[string]string{} // category → host → why not ("" = looked)
	for _, c := range CheckCategories {
		ran[c.ID] = map[string]string{}
	}
	notThere := func(cat, host, why string) {
		if _, ok := ran[cat][host]; !ok {
			ran[cat][host] = why
		}
	}
	newSet := map[string]bool{}
	for _, h := range hostsNew {
		newSet[h] = true
	}

	if used[BaseBook] {
		fs, err := e.bookBase(realBk, src, newSet, out, tally, func(h string) { notThere(CatBook, h, ccNoBook) })
		if err != nil {
			return nil, err
		}
		findings = append(findings, fs...)
	}
	if used[BaseOld] {
		fs, err := e.oldBase(realBk, src, newSet, out, tally, func(h string) { notThere(CatOld, h, ccNoOld) })
		if err != nil {
			return nil, err
		}
		findings = append(findings, fs...)
	}
	var unread []check.Finding
	for _, d := range devs {
		unread = append(unread, e.unreadLines(d, jd, out, tally)...)
	}
	if used[BaseOld] {
		tally.Look("N-915", "", len(unread))
		tally.Look("N-916", "", len(unread))
		for _, h := range out.NewAlone {
			tally.Skip("N-915", h, ccNoOld)
			tally.Skip("N-916", h, ccNoOld)
		}
	}
	findings = append(findings[:unreadAt], append(unread, findings[unreadAt:]...)...)
	if used[BaseCustomer] {
		co, err := x.Customer(false, now)
		if err != nil {
			return nil, err
		}
		for _, n := range co.Notes {
			out.Notes = append(out.Notes, "外部一覧: "+n)
		}
		for _, l := range co.Lists {
			if l.SHA256 != "" {
				out.Inputs = append(out.Inputs, InputFile{Path: l.File, SHA256: l.SHA256})
			}
		}
		for _, it := range co.Verdicts.Items {
			findings = append(findings, it.Finding)
		}
		for _, id := range []string{"S-501", "S-502", "S-503", "S-504", "S-505"} {
			tally.Look(id, "", 0)
		}
		tally.Look("S-501", "", len(co.OnlyList))
		tally.Look("S-502", "", len(co.OnlyBook))
		tally.Look("S-503", "", len(co.Cells))
	}
	if used[BaseGenerated] {
		fs, err := e.generatedBase(devs, now, tally, func(h, why string) { notThere(CatGenerated, h, why) })
		if err != nil {
			return nil, err
		}
		findings = append(findings, fs...)
	}
	missingOf := map[string][]MissingLine{}
	if used[BaseSamples] {
		var targets []SampleTarget
		for _, d := range devs {
			targets = append(targets, SampleTarget{Host: d.host, Pack: d.pack, Group: strings.Join(groups[d.host], ","), Path: d.file.Path, Text: d.text})
		}
		so, err := e.matchSamples(targets, realBk)
		if err != nil {
			return nil, err
		}
		if so != nil {
			findings = append(findings, so.Findings...)
			for _, m := range so.Missing {
				missingOf[m.Device] = append(missingOf[m.Device], m)
			}
			out.Inputs = append(out.Inputs, so.Inputs...)
			out.Notes = append(out.Notes, so.Notes...)
			for _, d := range devs {
				switch {
				case len(so.Looked[d.host]) > 0:
					tally.Look("N-906", d.host, 1)
					tally.Look("N-907", d.host, 1)
				case so.Skipped[d.host] != "":
					notThere(CatSample, d.host, so.Skipped[d.host])
					tally.Skip("N-906", d.host, so.Skipped[d.host])
					tally.Skip("N-907", d.host, so.Skipped[d.host])
				default:
					notThere(CatSample, d.host, ccNoSample)
					tally.Skip("N-906", d.host, ccNoSample)
					tally.Skip("N-907", d.host, ccNoSample)
				}
			}
		}
	}
	for _, b := range bases {
		if b.Used {
			continue
		}
		why := "基準「" + BaseTitle(b.Name) + "」を使っていません（" + b.Why + "）"
		for _, id := range baseChecks[b.Name] {
			tally.Skip(id, "", why)
		}
	}

	// What the case says of the findings: the checks switched off, the
	// severities, the approvals.
	e.judge(out.GenerateOutcome, findings)

	// The devices of the result.
	e.settleDevices(out, devs, shown, devRows, groups, targeted, ran, used, jd, missingOf)

	if !write {
		return out, nil
	}
	out.Dir = e.outDir(now)
	defer e.dropEmptyOut(out.Dir)
	if out.Report, err = e.writeConfigCheck(out, now); err != nil {
		return nil, err
	}
	fail, chk, pass := out.Verdicts()
	var usedNames []string
	for _, b := range bases {
		if b.Used {
			usedNames = append(usedNames, b.Name)
		}
	}
	if len(usedNames) == 0 {
		usedNames = []string{"なし"}
	}
	c := out.Count()
	e.Proj.Log(now, "check-configs: %d 台（不合格 %d、要確認 %d、合格 %d）、取り込めなかったファイル %d、基準 %s、未承認のエラー %d、警告 %d、承認済み %d、レポート %s",
		len(out.Devices), fail, chk, pass, countN902(out.Whole), strings.Join(usedNames, ","), c.Errors, c.Warnings, c.Approved, out.Report.XLSX)
	return out, nil
}

// keepTally adds to a count what another one counted of the checks that
// are not of the generation (G).
func keepTally(to, from *check.Tally) {
	for _, r := range check.AllRules() {
		if check.Kind(r.ID) == "G" {
			continue
		}
		for dev, n := range from.Looked(r.ID) {
			to.Look(r.ID, dev, n)
		}
		for dev, why := range from.Skipped(r.ID) {
			to.Skip(r.ID, dev, why)
		}
	}
}

// The checks each base runs, for the list of checks when it is not used.
var baseChecks = map[string][]string{
	BaseBook:      {"N-911", "N-912", "N-913"},
	BaseOld:       {"M-403", "M-404", "M-405", "M-406", "M-407", "M-408", "N-915", "N-916"},
	BaseCustomer:  {"S-501", "S-502", "S-503", "S-504", "S-505"},
	BaseGenerated: {"N-914"},
	BaseSamples:   {"N-906", "N-907"},
}

func countN902(items []Judged) int {
	n := 0
	for _, f := range items {
		if f.RuleID == "N-902" {
			n++
		}
	}
	return n
}

// unreadLines gives N-901 for the lines of one configuration that no rule
// of the pack read (appendix C 7): one finding for a line and the lines
// that follow it, none for the lines a person judged "追加コンフィグで書く" or
// "要らない" (spec 8.4).
func (e *Env) unreadLines(d *newConf, jd *Judging, out *ConfigCheckOutcome, tally *check.Tally) []check.Finding {
	r := d.res
	type head struct {
		line  int
		below []int
	}
	var heads []*head
	headOf := map[int]*head{}
	seen := 0
	for _, l := range r.Lines {
		if !l.Outside {
			seen++
		}
		if l.State != importer.Unknown || l.Separator {
			continue
		}
		v, _ := jd.Line(d.file.Path, l.Line)
		parents := e.parentTexts(d, l.Line, d.plain)
		out.Unread = append(out.Unread, UnreadLine{Device: d.host, File: d.file.Path, Line: l.Line, Parents: parents,
			Text: d.plain(l.Line), Judgment: VerdictWord(v.Verdict)})
		if !v.Open() {
			continue // judged: counted as looked at
		}
		if l.Parent > 0 && r.Lines[l.Parent-1].State == importer.Unknown {
			if h := headOf[l.Parent]; h != nil {
				h.below = append(h.below, l.Line)
				headOf[l.Line] = h
				continue
			}
		}
		h := &head{line: l.Line}
		heads = append(heads, h)
		headOf[l.Line] = h
	}
	tally.Look("N-901", d.host, seen)
	// The lines of the old configuration set beside this one (spec
	// 14.42.3); nil: not set beside one.
	old := out.oldShapes[d.host]
	var findings []check.Finding
	done := map[string]bool{}
	for _, h := range heads {
		l := r.Lines[h.line-1]
		inOld := old != nil
		for _, n := range append([]int{h.line}, h.below...) {
			if inOld && !old[lineShape(r, n)] {
				inOld = false
			}
		}
		ev := []model.KV{{Name: "行", Value: strings.TrimSpace(d.shown(h.line))}}
		if l.Parent > 0 {
			ev = append(ev, model.KV{Name: "上の行", Value: strings.TrimSpace(d.shown(l.Parent))})
		}
		msg := "読めなかった行です（パックの取り込み規則に当たりません。打ち間違いか、パックがまだ読めない設定です）"
		if l.Reason != "" {
			msg += "。" + l.Reason
		}
		if n := len(h.below); n > 0 {
			msg += fmt.Sprintf("。下の %d 行も含みます", n)
		}
		id := "N-901"
		switch {
		case inOld:
			id = "N-915"
			msg = "読めなかった行です。組にした旧コンフィグにも同じ形であります（旧と同じ。旧から引き継いだ行です）"
			if n := len(h.below); n > 0 {
				msg += fmt.Sprintf("。下の %d 行も含みます", n)
			}
		case old != nil:
			msg += "。組にした旧コンフィグにはありません（旧に無い）"
		}
		fs := []check.Finding{migFinding(id, d.host, model.Ref{}, msg, ev...)}
		if id == "N-901" && old != nil {
			m := "読めなかった行が、組にした旧コンフィグにありません（旧に無い設定です）"
			if n := len(h.below); n > 0 {
				m += fmt.Sprintf("。下の %d 行も含みます", n)
			}
			fs = append(fs, migFinding("N-916", d.host, model.Ref{}, m, ev...))
		}
		for _, f := range fs {
			f.Line = h.line
			d.mark(f.Key, append([]int{h.line}, h.below...)...)
			if done[f.Key] {
				continue // the same line below the same line: one finding
			}
			done[f.Key] = true
			findings = append(findings, f)
		}
	}
	return findings
}

// lineShape is a line of a configuration with the lines it hangs below,
// the spaces made one: the shape the lines of a new configuration and an
// old one are set beside each other by (spec 14.42.3).
func lineShape(r *importer.Result, n int) string {
	var parts []string
	for ; n > 0 && n <= len(r.Lines); n = r.Lines[n-1].Parent {
		parts = append([]string{strings.Join(strings.Fields(r.Lines[n-1].Text), " ")}, parts...)
	}
	return strings.Join(parts, "\x00")
}

// oldShapesOf gives, by new host name, the shapes of the lines of the old
// configuration set beside it.
func oldShapesOf(old *Source, pairs []OldPair) map[string]map[string]bool {
	byHost := map[string]*importer.Result{}
	for _, f := range old.Files {
		if f.Result != nil && f.Left == "" {
			byHost[f.Result.Device] = f.Result
		}
	}
	out := map[string]map[string]bool{}
	for _, p := range pairs {
		r := byHost[p.Old]
		if r == nil {
			continue
		}
		set := map[string]bool{}
		for _, l := range r.Lines {
			if !l.Separator {
				set[lineShape(r, l.Line)] = true
			}
		}
		out[p.New] = set
	}
	return out
}

// parentTexts gives the lines a line hangs below, the outermost first.
func (e *Env) parentTexts(d *newConf, line int, text func(int) string) []string {
	var out []string
	r := d.res
	for p := r.Lines[line-1].Parent; p > 0; p = r.Lines[p-1].Parent {
		out = append([]string{strings.TrimSpace(text(p))}, out...)
	}
	return out
}

// runRules runs the rules of the case and the bundled ones (appendix C 4,
// 7): those of lines on the text of each new configuration as it was
// written (N-903, N-904), those of rows on the design data it gave (N-905).
func (e *Env) runRules(rules []*caserule.Rule, devs []*newConf, ds *model.Dataset, devRows map[string]*model.Row,
	targeted map[string]bool, out *ConfigCheckOutcome, tally *check.Tally) []check.Finding {
	vendor := func(host string) string { return devRows[host].Get("vendor") }
	targets := map[string][]string{}
	hasKind := map[string]bool{}
	for _, r := range rules {
		hasKind[ccRuleCheck(r)] = true
		tally.Look(r.ID, "", 0)
		targets[r.ID] = r.Targets(ds, vendor)
		for _, h := range targets[r.ID] {
			targeted[h] = true
		}
		if len(targets[r.ID]) == 0 {
			out.Notes = append(out.Notes, fmt.Sprintf("ルール %s（%s）の対象「%s」は、どの機器にも当たりません",
				r.ID, r.File, strings.Join(r.Devices, ", ")))
		}
	}
	for _, id := range []string{"N-903", "N-904", "N-905"} {
		if hasKind[id] {
			tally.Look(id, "", 0)
		} else {
			tally.Skip(id, "", ccNoRules)
		}
	}
	var findings []check.Finding
	for _, d := range devs {
		p := e.Packs[d.pack]
		text := caserule.Text{Shown: d.shown, Comment: func(body string) bool {
			if p == nil {
				return false
			}
			for _, pre := range p.Options.CommentPrefixes {
				if strings.HasPrefix(body, pre) {
					return true
				}
			}
			return false
		}}
		for _, l := range d.res.Lines {
			if l.Outside {
				text.Lines = append(text.Lines, "") // the rest of a terminal log
			} else {
				text.Lines = append(text.Lines, l.Text)
			}
		}
		for _, id := range []string{"N-903", "N-904"} {
			if hasKind[id] {
				tally.Look(id, d.host, 1)
			}
		}
		for _, r := range rules {
			if !r.OfLines() || !has(targets[r.ID], d.host) {
				continue
			}
			tally.Look(r.ID, d.host, 1)
			for _, f := range r.Lines(d.host, text) {
				findings = append(findings, f.As(ccRuleCheck(r)))
			}
		}
	}
	engines := map[string]*tmpl.Engine{}
	data := &caserule.Data{Schema: e.Schema, All: ds, Project: e.projectVars(),
		Engine: func(host string) *tmpl.Engine {
			id := vendor(host)
			if engines[id] == nil {
				if p := e.Packs[id]; p != nil {
					engines[id] = p.Engine()
				} else {
					engines[id] = tmpl.New(tmpl.Options{})
				}
			}
			return engines[id]
		}}
	for _, r := range rules {
		if r.OfLines() {
			continue
		}
		for _, f := range r.Rows(data, targets[r.ID], func(host string, n int) {
			tally.Look(r.ID, host, n)
			tally.Look("N-905", host, n)
		}) {
			f.At = "" // a cell of the book in the head
			findings = append(findings, f.As("N-905"))
		}
	}
	return findings
}

// ccRuleCheck gives the check of new configurations a rule's findings go
// under.
func ccRuleCheck(r *caserule.Rule) string {
	switch r.Kind {
	case caserule.Require:
		return "N-903"
	case caserule.Forbid:
		return "N-904"
	}
	return "N-905"
}

// onlyHosts gives the rows of a dataset that are of the hosts (and those of
// the tables that are not per device), and the hosts left out.
func (e *Env) onlyHosts(ds *model.Dataset, hosts map[string]bool) (*model.Dataset, []string) {
	out := model.NewDataset(ds.Source)
	var left []string
	for _, name := range ds.TableNames() {
		t := e.Schema.Table(name)
		devCol := ""
		if t != nil {
			devCol = t.DeviceColumn()
		}
		for _, r := range ds.Tables[name].Rows {
			if devCol != "" && !hosts[r.Get(devCol)] {
				if h := r.Get(devCol); h != "" && !has(left, h) {
					left = append(left, h)
				}
				continue
			}
			out.Adopt(r)
		}
	}
	sort.Slice(left, func(i, j int) bool { return tmpl.NaturalLess(left[i], left[j]) })
	return out, left
}

// bookBase sets the new configurations beside the book of the case, as the
// comparison of the new side with the book does (spec 12.3): N-911 to
// N-913. The devices of the book that input/new does not have are told,
// not compared.
func (e *Env) bookBase(bk *book.Book, src *Source, newSet map[string]bool, out *ConfigCheckOutcome, tally *check.Tally, absent func(string)) ([]check.Finding, error) {
	design, expand, notes := e.bookData(bk)
	for _, p := range expand {
		out.Notes = append(out.Notes, "パラメータブック: "+p.String())
	}
	for _, n := range notes {
		if strings.Contains(n, "既定値を補わずに") {
			out.Notes = append(out.Notes, n)
		}
	}
	design, left := e.onlyHosts(design, newSet)
	if len(left) > 0 {
		out.Notes = append(out.Notes, fmt.Sprintf("パラメータブックにあって input/new に無い機器（%s）は、突き合わせていません", strings.Join(left, "、")))
	}
	inBook := map[string]bool{}
	for _, h := range book.Hosts(bk.Data) {
		inBook[h] = true
	}
	for h := range newSet {
		if !inBook[h] {
			absent(h)
			tally.Skip("N-911", h, ccNoBook)
			tally.Skip("N-912", h, ccNoBook)
			tally.Skip("N-913", h, ccNoBook)
		}
	}
	newData, _ := e.onlyHosts(src.Data, inBook)
	res := compare.Datasets(e.Schema, newData, design)
	var findings []check.Finding
	for _, x := range res.OnlyA {
		ref, ev := e.rowRef(x.Row)
		findings = append(findings, migFinding("N-912", x.Device, ref, "新コンフィグにあって、パラメータブックに無い行です", ev...))
	}
	for _, x := range res.OnlyB {
		ref, ev := e.rowRef(x.Row)
		f := migFinding("N-911", x.Device, ref, "パラメータブックにあって、新コンフィグに無い行です", ev...)
		f.At = check.CellAt(x.Row, "")
		findings = append(findings, f)
	}
	for _, x := range res.Cells {
		f := e.cellFinding(x, false)
		nf := migFinding("N-913", f.Device, f.Ref, "パラメータブックと新コンフィグで値が違います",
			model.KV{Name: "ブック", Value: f.Evidence[0].Value}, model.KV{Name: "新", Value: f.Evidence[1].Value})
		nf.At = check.CellAt(x.BRow, x.Column)
		findings = append(findings, nf)
	}
	n := res.Rows + len(res.OnlyA) + len(res.OnlyB)
	for _, id := range []string{"N-911", "N-912", "N-913"} {
		tally.Look(id, "", n)
	}
	return findings, nil
}

// oldBase sets the old configurations beside the new ones, as the
// comparison of the old side with the new one does (spec 12.3): M-403 to
// M-406 and M-408, approved as that comparison is. Which old device a new
// one is set beside is told by pairs (spec 14.36.3); no book is needed.
// ccNoOld tells why a new device is not set beside the old side.
const ccNoOld = "旧コンフィグに、この機器と組になる旧機器がありません（新旧対照表・この画面で選んだ組・同じホスト名のどれにも当たらない）"

func (e *Env) oldBase(bk *book.Book, src *Source, newSet map[string]bool, out *ConfigCheckOutcome, tally *check.Tally, absent func(host string)) ([]check.Finding, error) {
	old, err := e.importSide("old", "")
	if err != nil {
		return nil, err
	}
	for _, f := range old.Files {
		if data, err := os.ReadFile(e.Proj.Path(f.Path)); err == nil {
			out.Inputs = append(out.Inputs, InputFile{Path: f.Path, SHA256: sha(data)})
		}
	}
	if raw, err := os.ReadFile(e.Proj.Path(project.CcPairsFile)); err == nil {
		out.Inputs = append(out.Inputs, InputFile{Path: project.CcPairsFile, SHA256: sha(raw)})
	}
	picks, err := e.Proj.CcPairs()
	if err != nil {
		return nil, err
	}
	devs, ifs, fromBook := e.ccPairs(bk, old.Data, src.Data, newSet, picks, out)
	out.oldShapes = oldShapesOf(old, out.OldPairs)
	out.oldConf, out.newConf = map[string]*confText{}, map[string]*confText{}
	used := func(s *Source, host string) *importer.Result {
		for _, f := range s.Files {
			if f.Result != nil && f.Left == "" && f.Result.Device == host {
				return f.Result
			}
		}
		return nil
	}
	for _, p := range out.OldPairs {
		out.oldConf[p.New] = e.confOf(used(old, p.Old))
		out.newConf[p.New] = e.confOf(used(src, p.New))
	}
	a := convert.Apply(e.Schema, old.Data, devs, ifs, e.names)
	// M-407 is no finding here: the old devices that are no pair are told
	// (spec 14.36.3). M-406 is of the pairs of 新旧対照表 only.
	a.NoReason = nil
	var undecided []convert.Note
	for _, n := range a.Undecided {
		if fromBook[a.Hosts[n.Device]] {
			undecided = append(undecided, n)
		}
	}
	a.Undecided = undecided
	findings := mappingFindings(a)
	oldData, _ := e.onlyHosts(a.Data, newSet)
	if len(out.OldAlone) > 0 {
		out.Notes = append(out.Notes, fmt.Sprintf("新コンフィグと組にならなかった旧機器（%s）は、突き合わせていません", strings.Join(out.OldAlone, "、")))
	}
	for _, f := range old.Files {
		if f.Err != "" && f.Left == "" {
			out.Notes = append(out.Notes, fmt.Sprintf("旧コンフィグ %s を取り込めないので、突き合わせていません: %s", f.Path, f.Err))
		}
	}
	// A new device no old device maps to is a device of its own: every line
	// of it would be "new, not old" (M-404). It is left out and told of.
	inOld := map[string]bool{}
	for _, p := range out.OldPairs {
		inOld[p.New] = true
	}
	for _, h := range out.NewAlone {
		absent(h)
		for _, id := range []string{"M-403", "M-404", "M-405"} {
			tally.Skip(id, h, ccNoOld)
		}
	}
	if len(out.NewAlone) > 0 {
		out.Notes = append(out.Notes, fmt.Sprintf("旧と組にならなかった新コンフィグ（%s）は、旧と突き合わせていません", strings.Join(out.NewAlone, "、")))
	}
	newData, _ := e.onlyHosts(src.Data, inOld)
	res := compare.Datasets(e.Schema, oldData, newData)
	out.oldRows = keepOldRows(res, out.OldPairs)
	diff := e.diffFindings(res, true)
	out.keepFindingLines(res, diff)
	findings = append(findings, diff...)
	n := res.Rows + len(res.OnlyA) + len(res.OnlyB)
	for _, id := range []string{"M-403", "M-404", "M-405"} {
		tally.Look(id, "", n)
	}
	for _, id := range []string{"M-406", "M-408"} {
		tally.Look(id, "", 0)
	}
	tally.Skip("M-407", "", "このチェックでは、組にならなかった旧機器をお知らせにします")
	return findings, nil
}

// pairing is how the new devices were set beside the old ones.
type pairing struct {
	have     []book.DeviceMap
	how      map[string]string // new host → how ("" = no pair)
	taken    map[string]bool   // old hosts set already
	fromBook map[string]bool   // new hosts paired by 新旧対照表
	bookIfs  []book.IfMap
	oldHosts []string
}

// pairUp sets each new device beside an old one (spec 14.36.3): by
// 新旧対照表（機器）, then by the pairs chosen on the screen, then by the
// same host name. A pair chosen as PairNone keeps the new device from any
// old one (also of the same host name).
func pairUp(bk *book.Book, old, nw *model.Dataset, newSet map[string]bool, picks []project.CcPair) *pairing {
	pr := &pairing{how: map[string]string{}, taken: map[string]bool{}, fromBook: map[string]bool{}, oldHosts: book.Hosts(old)}
	oldSet := map[string]bool{}
	for _, h := range pr.oldHosts {
		oldSet[h] = true
	}
	newRow := map[string]*model.Row{}
	if nw != nil {
		if t := nw.Tables["devices"]; t != nil {
			for _, r := range t.Rows {
				newRow[r.Get("hostname")] = r
			}
		}
	}
	if bk != nil {
		for _, d := range bk.Devices {
			if !oldSet[d.OldHost] || pr.taken[d.OldHost] {
				continue
			}
			switch {
			case d.Out:
				// Not carried over: no pair, and no other pair either.
				pr.taken[d.OldHost] = true
				pr.have = append(pr.have, d)
			case d.NewHost != "":
				// 新旧対照表 says where the old device goes: it is no pair
				// of another device, also when that one is not in input/new.
				pr.taken[d.OldHost] = true
				if newSet[d.NewHost] && pr.how[d.NewHost] == "" {
					pr.how[d.NewHost] = PairMapping
					pr.fromBook[d.NewHost] = true
					pr.have = append(pr.have, d)
				}
			}
		}
		for _, m := range bk.Ifs {
			if pr.fromBook[m.NewHost] {
				pr.bookIfs = append(pr.bookIfs, m)
			}
		}
	}
	mapped := func(newHost, oldHost, kind string) {
		pr.taken[oldHost] = true
		pr.how[newHost] = kind
		d := book.DeviceMap{OldHost: oldHost, NewHost: newHost}
		if r := newRow[newHost]; r != nil {
			d.NewVendor, d.NewModel = r.Get("vendor"), r.Get("model")
		}
		pr.have = append(pr.have, d)
	}
	refused := map[string]bool{}
	for _, p := range picks {
		if p.Old == PairNone {
			if pr.how[p.New] == "" {
				refused[p.New] = true
			}
			continue
		}
		if newSet[p.New] && oldSet[p.Old] && pr.how[p.New] == "" && !pr.taken[p.Old] {
			mapped(p.New, p.Old, PairPicked)
		}
	}
	for _, h := range pr.oldHosts {
		if !pr.taken[h] && newSet[h] && pr.how[h] == "" && !refused[h] {
			mapped(h, h, PairSame)
		}
	}
	return pr
}

// ccPairs sets each new device beside an old one (pairUp). It gives the rows
// of the two mappings Apply takes, the new hosts paired by 新旧対照表, and
// puts the pairs and the devices that are no pair into out.
func (e *Env) ccPairs(bk *book.Book, old, nw *model.Dataset, newSet map[string]bool, picks []project.CcPair, out *ConfigCheckOutcome) ([]book.DeviceMap, []book.IfMap, map[string]bool) {
	pr := pairUp(bk, old, nw, newSet, picks)
	have, how, taken, fromBook, bookIfs, oldHosts := pr.have, pr.how, pr.taken, pr.fromBook, pr.bookIfs, pr.oldHosts
	// The interfaces of the pairs not of 新旧対照表: the proposal of the
	// models, then the same name; what is still open keeps its name.
	_, proposed := convert.ProposeWith(old, nw, have, e.shapes, e.names)
	ifs := append([]book.IfMap{}, bookIfs...)
	for _, m := range proposed {
		if fromBook[m.NewHost] || how[m.NewHost] == "" {
			continue
		}
		if m.NewIf == "" {
			m.NewIf = m.OldIf
		}
		ifs = append(ifs, m)
	}
	var news []string
	for h := range newSet {
		news = append(news, h)
	}
	sort.Slice(news, func(i, j int) bool { return tmpl.NaturalLess(news[i], news[j]) })
	byNew := map[string]string{}
	for _, d := range have {
		if d.NewHost != "" {
			byNew[d.NewHost] = d.OldHost
		}
	}
	out.OldPairs, out.NewAlone, out.OldAlone = nil, nil, nil
	for _, h := range news {
		if how[h] == "" {
			out.NewAlone = append(out.NewAlone, h)
			continue
		}
		out.OldPairs = append(out.OldPairs, OldPair{New: h, Old: byNew[h], How: how[h]})
	}
	for _, h := range oldHosts {
		if !taken[h] {
			out.OldAlone = append(out.OldAlone, h)
		}
	}
	sort.Slice(out.OldAlone, func(i, j int) bool { return tmpl.NaturalLess(out.OldAlone[i], out.OldAlone[j]) })
	return have, ifs, fromBook
}

// generatedBase sets each new configuration beside the one the book of the
// case gives now (nothing is written), block by block (spec 12.2): one N-914
// for each run of lines that differ under the same lines.
func (e *Env) generatedBase(devs []*newConf, now time.Time, tally *check.Tally, skip func(host, why string)) ([]check.Finding, error) {
	gen, err := e.Generate(GenOptions{Dry: true, CheckOnly: true}, now)
	if err != nil {
		return nil, err
	}
	runs := map[string]*DeviceRun{}
	for i := range gen.Devices {
		runs[gen.Devices[i].Host] = &gen.Devices[i]
	}
	var findings []check.Finding
	ps := e.Packset()
	for _, d := range devs {
		run := runs[d.host]
		why := ""
		switch {
		case run == nil:
			why = ccNoBook
		case run.Output == nil:
			why = "今のブックから生成できませんでした（" + run.Why + "）"
		case run.Output.Failed:
			why = "今のブックから、コンフィグを最後まで生成できませんでした（" + run.Why + "）"
		}
		if why != "" {
			skip(d.host, why)
			tally.Skip("N-914", d.host, why)
			continue
		}
		tally.Look("N-914", d.host, 1)
		a := ps.listing(d.host+"（生成）", run.Output.Text, run.Pack)
		b := ps.listing(d.file.Path, d.text, d.pack)
		res := textdiff.Tree(a.Source, b.Source, textdiff.TreeOptions{Stamps: true, Secrets: true})
		findings = append(findings, generatedFindings(d, run, &res)...)
	}
	return findings, nil
}

// generatedFindings gives one N-914 for each run of rows that differ under
// the same headings.
func generatedFindings(d *newConf, run *DeviceRun, res *textdiff.TreeResult) []check.Finding {
	type block struct {
		level   int
		parents []textdiff.Row
		rows    []textdiff.Row
	}
	var blocks []*block
	var cur *block
	res.Walk(func(_ int, row textdiff.Row, parents []textdiff.Row) {
		if row.Noise || row.Op == textdiff.Same {
			cur = nil
			return
		}
		if cur != nil && row.Level >= cur.level && sameRows(parents[:cur.level], cur.parents) {
			cur.rows = append(cur.rows, row)
			return
		}
		cur = &block{level: row.Level, parents: append([]textdiff.Row{}, parents...), rows: []textdiff.Row{row}}
		blocks = append(blocks, cur)
	})
	genText := func(line int) string {
		if run.Output == nil || line < 1 {
			return ""
		}
		return run.Output.Shown(line)
	}
	text := func(r textdiff.Row) string {
		if r.BLine > 0 {
			return strings.TrimSpace(d.shown(r.BLine))
		}
		return strings.TrimSpace(genText(r.ALine))
	}
	var findings []check.Finding
	seen := map[string]bool{}
	for _, b := range blocks {
		var path, genLines, newLines []string
		for _, p := range b.parents {
			path = append(path, text(p))
		}
		add, del, chg := 0, 0, 0
		var lines []int
		for _, r := range b.rows {
			switch r.Op {
			case textdiff.Add:
				add++
			case textdiff.Del:
				del++
			default:
				chg++
			}
			if r.ALine > 0 {
				genLines = append(genLines, strings.TrimRight(genText(r.ALine), " \t\r"))
			}
			if r.BLine > 0 {
				newLines = append(newLines, strings.TrimRight(d.shown(r.BLine), " \t\r"))
				lines = append(lines, r.BLine)
			}
		}
		if len(lines) == 0 {
			// Lines only the generated text has: the line they go below.
			for i := len(b.parents) - 1; i >= 0; i-- {
				if b.parents[i].BLine > 0 {
					lines = append(lines, b.parents[i].BLine)
					break
				}
			}
		}
		msg := fmt.Sprintf("今のブックから生成したコンフィグと違います（新コンフィグにだけある行 %d、生成にだけある行 %d、違う行 %d）", add, del, chg)
		f := migFinding("N-914", d.host, model.Ref{}, msg,
			model.KV{Name: "上の行", Value: strings.Join(path, " > ")},
			model.KV{Name: "生成", Value: strings.Join(genLines, "\n")},
			model.KV{Name: "新コンフィグ", Value: strings.Join(newLines, "\n")})
		if len(lines) > 0 {
			f.Line = lines[0]
		}
		d.mark(f.Key, lines...)
		if seen[f.Key] {
			continue
		}
		seen[f.Key] = true
		findings = append(findings, f)
	}
	return findings
}

func sameRows(a, b []textdiff.Row) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ALine != b[i].ALine || a[i].BLine != b[i].BLine {
			return false
		}
	}
	return true
}

// settleDevices makes the devices of the result: their findings, the lines
// of their texts with the findings on them, the lines they lack, the cells
// of the table of signals and the verdicts (spec 14.35.5).
func (e *Env) settleDevices(out *ConfigCheckOutcome, devs []*newConf, shown map[string]bool, devRows map[string]*model.Row,
	groups map[string][]string, targeted map[string]bool, ran map[string]map[string]string, used map[string]bool,
	jd *Judging, missingOf map[string][]MissingLine) {
	byHost := map[string]*newConf{}
	for _, d := range devs {
		byHost[d.host] = d
	}
	// The findings by device; those of no device that was read, and of the
	// devices shown, are kept.
	of := map[string][]Judged{}
	var items []Judged
	for _, f := range out.Items {
		d := byHost[f.Device]
		switch {
		case d == nil:
			out.Whole = append(out.Whole, f)
		case !shown[f.Device]:
			continue
		default:
			if lines := d.linesOf(f.Finding); len(lines) > 0 {
				if f.Line == 0 {
					f.Line = lines[0]
				}
				for _, l := range lines {
					d.mark(f.Key, l)
				}
			}
			of[f.Device] = append(of[f.Device], f)
		}
		items = append(items, f)
	}
	out.Items = items
	var unread []UnreadLine
	for _, u := range out.Unread {
		if shown[u.Device] {
			unread = append(unread, u)
		}
	}
	out.Unread = unread

	for _, d := range devs {
		if !shown[d.host] {
			continue
		}
		cd := CheckedDevice{Host: d.host, Pack: d.pack, File: d.file.Path, Group: strings.Join(groups[d.host], ","),
			Signals: map[string]Signal{}, Findings: of[d.host]}
		if r := devRows[d.host]; r != nil {
			cd.Model = r.Get("model")
		}
		for _, c := range CheckCategories {
			s := Signal{Ran: true}
			switch {
			case c.Base != "" && !used[c.Base]:
				s.Ran, s.Why = false, baseWhy(out.Bases, c.Base)
			case c.ID == CatRule && !targeted[d.host]:
				s.Ran, s.Why = false, ccNoRules
			}
			if why, ok := ran[c.ID][d.host]; ok && s.Ran {
				s.Ran, s.Why = false, why
			}
			cd.Signals[c.ID] = s
		}
		onLine := map[int][]string{}
		for _, f := range cd.Findings {
			cat := CategoryOf(f.RuleID)
			s := cd.Signals[cat]
			if !s.Ran {
				// A finding where the column did not run (a sample that
				// could not be put on tells why): the column shows it.
				s.Ran, s.Why = true, ""
			}
			switch {
			case f.Severity == check.Info:
				s.Info++
			case f.Approval != nil:
				s.Approved++
			case f.Severity == check.Error:
				s.Errors++
			default:
				s.Warnings++
			}
			cd.Signals[cat] = s
			for _, l := range d.marks[f.Key] {
				if !has(onLine[l], f.Key) {
					onLine[l] = append(onLine[l], f.Key)
				}
			}
			switch {
			case f.RuleID == "N-903":
				m := MissingLine{Device: d.host, From: "ルール " + f.CaseRule, Key: f.Key}
				for _, kv := range f.Evidence {
					switch kv.Name {
					case "正規表現":
						m.Text = plainLine(kv.Value)
					case "上の行":
						m.Parents = []string{kv.Value}
					}
				}
				cd.Missing = append(cd.Missing, m)
			case f.RuleID == "N-911":
				cd.Missing = append(cd.Missing, MissingLine{Device: d.host, From: "パラメータブック", Text: e.Where(f.Finding), Key: f.Key})
			}
		}
		keys := map[string]bool{}
		for _, f := range cd.Findings {
			keys[f.Key] = true
		}
		for _, m := range missingOf[d.host] {
			if m.Key == "" || keys[m.Key] {
				cd.Missing = append(cd.Missing, m)
			}
		}
		lineOld := map[int]string{}
		if r := out.oldRows[d.host]; r != nil {
			cd.Old = e.oldSettings(d, r, lineOld, out.oldConf[d.host], out.newConf[d.host])
		}
		for _, l := range d.res.Lines {
			cl := CheckedLine{No: l.Line, Text: d.plain(l.Line), Findings: onLine[l.Line], Old: lineOld[l.Line]}
			switch {
			case l.Separator || l.State == importer.Ignored:
				cl.State = LineIgnored
			case l.State == importer.Taken:
				cl.State = LineRead
			default:
				cl.State = LineUnknown
				if v, ok := jd.Line(d.file.Path, l.Line); ok && !v.Open() {
					cl.State = LineJudged
				}
			}
			cd.Lines = append(cd.Lines, cl)
		}
		cd.Verdict = VerdictPass
		for _, s := range cd.Signals {
			switch {
			case s.Errors > 0:
				cd.Verdict = VerdictFail
			case s.Warnings > 0 && cd.Verdict == VerdictPass:
				cd.Verdict = VerdictCheck
			}
		}
		out.Devices = append(out.Devices, cd)
	}
	rank := map[string]int{VerdictFail: 0, VerdictCheck: 1, VerdictPass: 2}
	sort.SliceStable(out.Devices, func(i, j int) bool {
		a, b := out.Devices[i], out.Devices[j]
		if rank[a.Verdict] != rank[b.Verdict] {
			return rank[a.Verdict] < rank[b.Verdict]
		}
		return tmpl.NaturalLess(a.Host, b.Host)
	})
}

// baseWhy tells why a base was not used.
func baseWhy(bases []BaseState, name string) string {
	for _, b := range bases {
		if b.Name == name {
			return "基準「" + BaseTitle(name) + "」を使っていません（" + b.Why + "）"
		}
	}
	return "基準「" + BaseTitle(name) + "」を使っていません"
}

// ScreenLines gives the lines of a device of the result as a screen shows
// them: the secret values masked whatever the case says (spec 14). The
// result masks them only when secrets.mask_in_reports says so; then the
// lines are given as they are, else the file is read again.
func (e *Env) ScreenLines(o *ConfigCheckOutcome, host string) ([]CheckedLine, error) {
	var d *CheckedDevice
	for i := range o.Devices {
		if o.Devices[i].Host == host {
			d = &o.Devices[i]
		}
	}
	if d == nil {
		return nil, fmt.Errorf("機器「%s」は、チェックの結果にありません", host)
	}
	lines := append([]CheckedLine{}, d.Lines...)
	if e.Proj.Config.Secrets.MaskInReports {
		return lines, nil
	}
	p := e.Packs[d.Pack]
	if p == nil {
		return nil, fmt.Errorf("パック %s がありません", d.Pack)
	}
	text, err := project.ReadText(e.Proj.Path(d.File))
	if err != nil {
		return nil, fmt.Errorf("%s を%s", d.File, err.Error())
	}
	res, err := importer.Import(p, e.Schema, d.File, text)
	if err != nil {
		return nil, err
	}
	m := e.forScreen().newMasker(res)
	for i := range lines {
		if n := lines[i].No; n >= 1 && n <= len(res.Lines) {
			lines[i].Text = m.text(res.Lines[n-1])
		}
	}
	return lines, nil
}
