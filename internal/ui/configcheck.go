package ui

import (
	"errors"
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/ops"
	"github.com/kojio145/configchief/internal/project"
)

// The screen of the check of new configurations (spec 14.35): which bases
// can be used, the table of signals, one device with its text and its
// findings, and the approvals given from it.

// ccShown is the check of new configurations the screen showed last, with
// what it was asked and what the run wrote.
type ccShown struct {
	o      *ops.ConfigCheckOutcome
	opt    ops.ConfigCheckOptions
	report Files
	dir    string
}

// errNoConfigCheck is what a step on the result says when none is shown.
var errNoConfigCheck = errors.New("先に「チェックする」を押してください")

// BaseView is one base of the check: whether it can be used, and why not.
type BaseView struct {
	Name   string `json:"name"` // ops.BaseBook and the like
	Title  string `json:"title"`
	Hint   string `json:"hint"` // what it is set beside, in a line
	Usable bool   `json:"usable"`
	Used   bool   `json:"used"`
	Why    string `json:"why"` // why it cannot be used or was not used ("" = used)
}

// CategoryView is one column of the table of signals.
type CategoryView struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Base  string `json:"base"` // the base the column needs ("" = none)
	Hint  string `json:"hint"` // what the column looked at, in a line
}

// ToneView is the colour of a tone of the table of signals as "RRGGBB"
// ("" = none): the screen takes them from ops.ToneColors, as the reports do.
type ToneView struct {
	Fill string `json:"fill"`
	Ink  string `json:"ink"`
}

func toneViews() map[string]ToneView {
	out := map[string]ToneView{}
	for k, c := range ops.ToneColors() {
		out[k] = ToneView{Fill: c.Fill, Ink: c.Ink}
	}
	return out
}

// ConfigCheckStartView is what the screen shows before the check runs.
type ConfigCheckStartView struct {
	NewFiles int `json:"newFiles"` // the files of input/new
	OldFiles int `json:"oldFiles"` // the files of input/old
	// Excel is the Excel files of input/new whose columns were not picked
	// (spec 14.36.2): the full path, to pick their columns.
	Excel []string `json:"excel"`
	// ExcelDone is the Excel files of input/new whose columns were read and
	// that are as they were then: told quietly (spec 14.36.2).
	ExcelDone  []ExcelDoneView     `json:"excelDone"`
	HasBook    bool                `json:"hasBook"`
	Migration  bool                `json:"migration"` // a case of 更改 (the book is made by the import)
	Bases      []BaseView          `json:"bases"`     // Used = the box is ticked at first
	Categories []CategoryView      `json:"categories"`
	Tones      map[string]ToneView `json:"tones"`
	ReadOnly   bool                `json:"readOnly"` // nothing can be approved
	By         string              `json:"by"`
	// Pairs is how the next check sets the new devices beside the old ones
	// (spec 14.40.3); Shown false when one side has no file or cannot be read.
	Pairs *PairTableView `json:"pairs"`
	// PairsErr is why the pairs cannot be told ("" = they can).
	PairsErr string `json:"pairsErr"`
}

// PairTableView is the table of the pairs of old and new devices.
type PairTableView struct {
	Shown    bool          `json:"shown"`
	Rows     []PairRowView `json:"rows"`
	Old      []string      `json:"old"`      // the old devices that can be chosen
	OldAlone []string      `json:"oldAlone"` // no new device is set beside them
}

// PairRowView is one new configuration and its old device.
type PairRowView struct {
	New     string   `json:"new"`
	Old     string   `json:"old"`     // "" = none
	How     string   `json:"how"`     // ops.PairMapping, PairPicked, PairSame; "" = none
	HowWord string   `json:"howWord"` // 新旧対照表, 選んだ組, 同じホスト名, 組にしない, 未決
	Hints   []string `json:"hints"`
}

func pairTableView(t *ops.PairTable) *PairTableView {
	v := &PairTableView{Shown: true, Rows: []PairRowView{}, Old: append([]string{}, t.Old...), OldAlone: append([]string{}, t.OldAlone...)}
	for _, r := range t.Rows {
		w := ops.PairTitle(r.How)
		switch {
		case r.How != "":
		case r.Refused:
			w = "組にしない"
		default:
			w = "未決"
		}
		v.Rows = append(v.Rows, PairRowView{New: r.New, Old: r.Old, How: r.How, HowWord: w, Hints: append([]string{}, r.Hints...)})
	}
	return v
}

// SignalView is one cell of the table of signals.
type SignalView struct {
	Mark     string `json:"mark"` // ● ✕n ▲n ✓n ―
	Tone     string `json:"tone"` // fail, check, approved, pass, none
	Errors   int    `json:"errors"`
	Warnings int    `json:"warnings"`
	Approved int    `json:"approved"`
	Info     int    `json:"info"`
	Ran      bool   `json:"ran"`
	Why      string `json:"why"`   // why it did not run
	Text     string `json:"text"`  // what the cell shows (ops.SignalText)
	Title    string `json:"title"` // what it holds, in words (the tip)
}

// CheckRowView is one device of the table of signals.
type CheckRowView struct {
	Host        string                `json:"host"`
	Pack        string                `json:"pack"`
	PackTitle   string                `json:"packTitle"`
	Model       string                `json:"model"`
	Group       string                `json:"group"`
	File        string                `json:"file"`
	Verdict     string                `json:"verdict"` // ops.VerdictFail, Check or Pass
	VerdictWord string                `json:"verdictWord"`
	VerdictMark string                `json:"verdictMark"` // ✕ ▲ ●
	VerdictTone string                `json:"verdictTone"`
	Signals     map[string]SignalView `json:"signals"` // by the ID of the category
	Findings    int                   `json:"findings"`
}

// ConfigCheckView is the result of the check of new configurations.
type ConfigCheckView struct {
	Summary    string         `json:"summary"` // 不合格 3 台・要確認 5 台・合格 112 台
	Fail       int            `json:"fail"`
	Check      int            `json:"check"`
	Pass       int            `json:"pass"`
	Message    string         `json:"message"` // what the last step did ("" = nothing to tell)
	Bases      []BaseView     `json:"bases"`
	Categories []CategoryView `json:"categories"`
	Devices    []CheckRowView `json:"devices"` // fail, check, pass; by host name within
	// Kinds is the same finding of many devices as one row (spec 14.37.2).
	Kinds []KindView `json:"kinds"`
	// Whole is the findings of the case as a whole (（案件全体）), and
	// WholeRow their row of the table of signals (Host "" = none).
	Whole    []CheckFindingView  `json:"whole"`
	WholeRow CheckRowView        `json:"wholeRow"`
	Tones    map[string]ToneView `json:"tones"`
	Notes    []string            `json:"notes"`
	Unread   int                 `json:"unread"` // the unread lines of the devices shown
	Files    int                 `json:"files"`  // the files of input/new
	NotRead  int                 `json:"notRead"`
	Left     int                 `json:"left"` // errors and warnings not approved
	Report   Files               `json:"report"`
	Dir      string              `json:"dir"`
	By       string              `json:"by"`
	ReadOnly bool                `json:"readOnly"`
	// The pairs of the old base (spec 14.36.3); Old false = the old base
	// was not used.
	Old      bool       `json:"old"`
	Pairs    []PairView `json:"pairs"`
	NewAlone []string   `json:"newAlone"`
	OldAlone []string   `json:"oldAlone"`
	// Picked is the pairs chosen on the screen, by new host name, as
	// state/cc_pairs.yaml has them now.
	Picked map[string]string `json:"picked"`
}

// ExcelDoneView is an Excel file of input/new whose columns were read.
type ExcelDoneView struct {
	Name    string `json:"name"`
	Columns string `json:"columns"` // "A,C"
	Path    string `json:"path"`    // to read its columns again
}

// PairView is a new device and the old device it was set beside.
type PairView struct {
	New     string `json:"new"`
	Old     string `json:"old"`
	How     string `json:"how"` // ops.PairMapping, PairPicked, PairSame
	HowWord string `json:"howWord"`
}

// CheckLineView is one line of a new configuration with its findings.
type CheckLineView struct {
	No       int      `json:"no"`
	Text     string   `json:"text"`
	State    string   `json:"state"`    // ops.LineRead and the like
	Findings []string `json:"findings"` // the keys
	Tone     string   `json:"tone"`     // fail, check, approved, unread, "" (the strongest of its findings)
	Old      string   `json:"old"`      // beside the old configuration: same, changed, added, "" (spec 14.42.4)
}

// OldSettingView is a setting of the device set beside the old
// configuration of its pair (spec 14.42.4).
type OldSettingView struct {
	Table string         `json:"table"`
	Where string         `json:"where"`
	State string         `json:"state"` // same, changed, missing, added
	Cells []OldValueView `json:"cells"`
	Line  int            `json:"line"`
	// OldLines and NewLines are the lines of the old configuration and of
	// the new one that gave it, as written (spec 14.45).
	OldLines []ConfLineView `json:"oldLines"`
	NewLines []ConfLineView `json:"newLines"`
}

// ConfLineView is a line of a configuration shown for a setting (spec
// 14.45): its number (0 for "…"), its text as written, and whether it is
// shown only for the lines below it.
type ConfLineView struct {
	No    int    `json:"no"`
	Text  string `json:"text"`
	Above bool   `json:"above"`
}

func confLines(ls []ops.ConfLine) []ConfLineView {
	out := []ConfLineView{}
	for _, l := range ls {
		out = append(out, ConfLineView{No: l.No, Text: l.Text, Above: l.Above})
	}
	return out
}

// OldValueView is the old value and the new one of a column.
type OldValueView struct {
	Column string `json:"column"`
	Old    string `json:"old"`
	New    string `json:"new"`
	Same   bool   `json:"same"`
}

// MissingView is a line a device ought to have and does not.
type MissingView struct {
	From    string   `json:"from"`
	Parents []string `json:"parents"`
	Text    string   `json:"text"`
	Key     string   `json:"key"`
}

// CheckFindingView is a finding of the check of new configurations: with
// its tone and mark as the table of signals has them (ops.FindingTone,
// ops.FindingMark).
type CheckFindingView struct {
	FindingView
	Tone string `json:"tone"`
	Sign string `json:"sign"`
	// What is where the finding is and what differs, in a line ("" = the
	// message tells it; spec 14.37.1).
	What string `json:"what"`
	// Short is What without the table and the row, for the right of a line.
	Short string `json:"short"`
	// OldLines and NewLines are the lines of the old configuration and of
	// the new one the finding is about, as written (M-403 to M-405; spec
	// 14.45). Both empty: none known.
	OldLines []ConfLineView `json:"oldLines"`
	NewLines []ConfLineView `json:"newLines"`
}

func checkFinding(e *ops.Env, o *ops.GenerateOutcome, f ops.Judged) CheckFindingView {
	v := CheckFindingView{FindingView: findingView(e, o, f), Tone: ops.FindingTone(f), Sign: ops.FindingMark(f), What: e.FindingWhat(f.Finding), Short: e.FindingShort(f.Finding),
		OldLines: []ConfLineView{}, NewLines: []ConfLineView{}}
	// How it is put right in this check, which writes no book.
	v.Fix = ops.ConfigFix(f.RuleID)
	return v
}

// KindView is the same finding of many devices as one row (spec 14.37.2).
type KindView struct {
	Key      string   `json:"key"`
	Rule     string   `json:"rule"`     // N-903
	CaseRule string   `json:"caseRule"` // B-115 ("" = a check of the tool)
	Tone     string   `json:"tone"`
	Sign     string   `json:"sign"` // ✕ ▲ ✓ ⓘ
	Word     string   `json:"word"` // エラー, 警告, 情報
	Title    string   `json:"title"`
	Fix      string   `json:"fix"`
	Devices  []string `json:"devices"` // （案件全体） for the case as a whole
	Count    int      `json:"count"`   // its findings
	Open     int      `json:"open"`    // errors and warnings not approved
	Approved int      `json:"approved"`
	Info     int      `json:"info"`
	// Keys is the findings of the kind that can be approved now; Errors
	// how many of them are errors.
	Keys   []string `json:"keys"`
	Errors int      `json:"errors"`
}

func kindViews(e *ops.Env, o *ops.ConfigCheckOutcome) []KindView {
	out := []KindView{}
	for _, k := range e.FindingKinds(o) {
		v := KindView{Key: k.Key, Rule: k.RuleID, CaseRule: k.CaseRule, Tone: k.Tone(), Sign: ops.KindMark(&k), Word: check.SeverityTitle(k.Severity),
			Title: k.Title, Fix: ops.ConfigFix(k.RuleID), Devices: []string{}, Count: len(k.Findings), Open: k.Open, Approved: k.Approved, Info: k.Info, Keys: []string{}}
		for _, h := range k.Devices {
			if h == "" {
				h = WholeHost
			}
			v.Devices = append(v.Devices, h)
		}
		for _, f := range k.Findings {
			if f.Approval != nil || f.Severity == check.Info || !check.Approvable(f.RuleID) {
				continue
			}
			v.Keys = append(v.Keys, f.Key)
			if f.Severity == check.Error {
				v.Errors++
			}
		}
		out = append(out, v)
	}
	return out
}

// ConfigDeviceView is one device of the result: the cells, the lines it
// lacks, its findings and its text.
type ConfigDeviceView struct {
	Row      CheckRowView       `json:"row"`
	Missing  []MissingView      `json:"missing"`
	Findings []CheckFindingView `json:"findings"`
	Lines    []CheckLineView    `json:"lines"`
	// Old is nil when the device was not set beside an old configuration.
	Old []OldSettingView `json:"old,omitempty"`
}

// WholeHost is the name the screen gives the row of the findings of no one
// device; ConfigCheckDevice gives those findings for it.
const WholeHost = "（案件全体）"

func baseViews(list []ops.BaseState) []BaseView {
	out := []BaseView{}
	for _, b := range list {
		out = append(out, BaseView{Name: b.Name, Title: ops.BaseTitle(b.Name), Hint: ops.BaseHint(b.Name), Usable: b.Usable, Used: b.Used, Why: b.Why})
	}
	return out
}

func categoryViews() []CategoryView {
	out := []CategoryView{}
	for _, c := range ops.CheckCategories {
		out = append(out, CategoryView{ID: c.ID, Title: c.Title, Base: c.Base, Hint: c.Hint})
	}
	return out
}

// ConfigCheckStart tells how many files input/new holds and which bases
// can be used. It writes nothing.
func (s *Session) ConfigCheckStart() (*ConfigCheckStartView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.begin()
	if err != nil {
		return nil, err
	}
	paths, err := e.Proj.Inputs("new")
	if err != nil {
		return nil, err
	}
	olds, err := e.Proj.Inputs("old")
	if err != nil {
		return nil, err
	}
	v := &ConfigCheckStartView{NewFiles: len(paths), OldFiles: len(olds), Excel: []string{}, Bases: baseViews(e.ConfigCheckBases()), Categories: categoryViews(),
		Tones: toneViews(), ReadOnly: s.readOnly(), By: s.name, Migration: e.Proj.Config.Kind != "new"}
	v.ExcelDone = []ExcelDoneView{}
	for _, p := range paths {
		if !ops.IsExcel(p) {
			continue
		}
		if cols, ok := e.ExcelDone(p, nil); ok {
			v.ExcelDone = append(v.ExcelDone, ExcelDoneView{Name: path.Base(p), Columns: cols, Path: e.Proj.Path(p)})
			continue
		}
		v.Excel = append(v.Excel, e.Proj.Path(p))
	}
	if _, err := os.Stat(e.Proj.BookPath()); err == nil {
		v.HasBook = true
	}
	v.Pairs = &PairTableView{Rows: []PairRowView{}, Old: []string{}, OldAlone: []string{}}
	if t, err := e.ConfigCheckPairs(); err != nil {
		v.PairsErr = err.Error()
	} else if t != nil {
		v.Pairs = pairTableView(t)
	}
	return v, nil
}

// SetConfigCheckPair keeps the old device a person chose for a new one on
// the screen (state/cc_pairs.yaml; spec 14.36.3); old "" takes the choice
// away. It is used from the next check.
func (s *Session) SetConfigCheckPair(newHost, oldHost string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	newHost, oldHost = strings.TrimSpace(newHost), strings.TrimSpace(oldHost)
	if newHost == "" {
		return "", errors.New("新コンフィグの機器を選んでください")
	}
	e, err := s.beginWrite()
	if err != nil {
		return "", err
	}
	list, err := e.Proj.CcPairs()
	if err != nil {
		return "", err
	}
	var next []project.CcPair
	for _, p := range list {
		// One old device for a new one, and an old device once ("-", none,
		// is no device).
		if p.New != newHost && (oldHost == "" || oldHost == ops.PairNone || p.Old != oldHost) {
			next = append(next, p)
		}
	}
	if oldHost != "" {
		next = append(next, project.CcPair{New: newHost, Old: oldHost})
	}
	if err := e.Proj.SaveCcPairs(next); err != nil {
		return "", err
	}
	if oldHost == "" {
		return fmt.Sprintf("%s の旧機器の選択を外しました。次の「チェックする」から使います", newHost), nil
	}
	if oldHost == ops.PairNone {
		return fmt.Sprintf("%s は旧機器と組にしません（旧と比べません）。次の「チェックする」から使います", newHost), nil
	}
	return fmt.Sprintf("%s を旧機器 %s と組にしました。次の「チェックする」から使います", newHost, oldHost), nil
}

// RunConfigCheck checks the new configurations with the bases ticked (none
// = no base) and shows the devices asked for (none = all), and writes the
// report (spec 14.35). A case that is only read is checked too: only out/
// is written.
func (s *Session) RunConfigCheck(bases, devices []string) (*ConfigCheckView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.begin()
	if err != nil {
		return nil, err
	}
	opt := ops.ConfigCheckOptions{Bases: append([]string{}, bases...), BasesGiven: true, Devices: append([]string{}, devices...)}
	o, err := e.ConfigCheck(opt, s.now())
	if err != nil {
		return nil, err
	}
	s.cc = &ccShown{o: o, opt: opt, report: Files{o.Report.XLSX, o.Report.HTML}, dir: o.Dir}
	return s.configCheckView(e, ""), nil
}

// ConfigCheckDevice gives one device of the result that is shown.
func (s *Session) ConfigCheckDevice(host string) (*ConfigDeviceView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.env == nil || s.cc == nil {
		return nil, errNoConfigCheck
	}
	e, o := s.env, s.cc.o
	if host == WholeHost {
		v := &ConfigDeviceView{Row: CheckRowView{Host: WholeHost, Signals: map[string]SignalView{}}, Missing: []MissingView{}, Findings: []CheckFindingView{}, Lines: []CheckLineView{}}
		if r := wholeRow(o); r != nil {
			v.Row = *r
		}
		for _, f := range o.Whole {
			v.Findings = append(v.Findings, checkFinding(e, o.GenerateOutcome, f))
		}
		return v, nil
	}
	var d *ops.CheckedDevice
	for i := range o.Devices {
		if o.Devices[i].Host == host {
			d = &o.Devices[i]
		}
	}
	if d == nil {
		return nil, fmt.Errorf("機器「%s」は、チェックの結果にありません", host)
	}
	lines, err := e.ScreenLines(o, host)
	if err != nil {
		return nil, err
	}
	v := &ConfigDeviceView{Row: checkRow(e, d), Missing: []MissingView{}, Findings: []CheckFindingView{}, Lines: []CheckLineView{}}
	tone := map[string]string{}
	for _, f := range d.Findings {
		fv := checkFinding(e, o.GenerateOutcome, f)
		if f.Line > 0 && f.Line <= len(lines) {
			fv.Text = lines[f.Line-1].Text
		}
		if fl, ok := o.LinesOf(f.Key); ok {
			fv.OldLines, fv.NewLines = confLines(fl.Old), confLines(fl.New)
		}
		v.Findings = append(v.Findings, fv)
		switch {
		case fv.State == "info":
		case fv.State == "approved":
			tone[f.Key] = "approved"
		case f.RuleID == "N-901", f.RuleID == "N-916":
			tone[f.Key] = "unread"
		case f.Severity == check.Error:
			tone[f.Key] = "fail"
		default:
			tone[f.Key] = "check"
		}
	}
	rank := map[string]int{"": 0, "approved": 1, "unread": 2, "check": 3, "fail": 4}
	for _, l := range lines {
		lv := CheckLineView{No: l.No, Text: l.Text, State: l.State, Findings: append([]string{}, l.Findings...), Old: l.Old}
		for _, k := range l.Findings {
			if rank[tone[k]] > rank[lv.Tone] {
				lv.Tone = tone[k]
			}
		}
		v.Lines = append(v.Lines, lv)
	}
	if d.Old != nil {
		v.Old = []OldSettingView{}
		for _, s := range d.Old {
			sv := OldSettingView{Table: s.Table, Where: s.Where, State: s.State, Line: s.Line, Cells: []OldValueView{},
				OldLines: confLines(s.OldLines), NewLines: confLines(s.NewLines)}
			for _, c := range s.Cells {
				sv.Cells = append(sv.Cells, OldValueView{Column: c.Column, Old: c.Old, New: c.New, Same: c.Same})
			}
			v.Old = append(v.Old, sv)
		}
	}
	for _, m := range d.Missing {
		v.Missing = append(v.Missing, MissingView{From: m.From, Parents: append([]string{}, m.Parents...), Text: m.Text, Key: m.Key})
	}
	return v, nil
}

// ApproveConfigCheck approves findings of the result that is shown, one
// approval each with one reason (spec 14.35.7, appendix C 3.2). The check
// runs again; it writes nothing, the report of the run stays.
func (s *Session) ApproveConfigCheck(keys []string, reason, by string) (*ConfigCheckView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.env == nil || s.cc == nil {
		return nil, errNoConfigCheck
	}
	if len(keys) == 0 {
		return nil, errors.New("承認する指摘を選んでください")
	}
	e, err := s.beginWrite()
	if err != nil {
		return nil, err
	}
	now := s.now()
	done, left, err := e.ApproveFindings(s.cc.o.Items, keys, reason, by, now)
	if err != nil {
		return nil, err
	}
	if name := strings.TrimSpace(by); name != s.name {
		s.setName(name)
	}
	return s.recheckConfigs(e, manyApproved(len(done), left))
}

// UnapproveConfigCheck takes an approval away and runs the check again.
func (s *Session) UnapproveConfigCheck(id string) (*ConfigCheckView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.env == nil || s.cc == nil {
		return nil, errNoConfigCheck
	}
	e, err := s.beginWrite()
	if err != nil {
		return nil, err
	}
	if err := e.Unapprove(id, s.now()); err != nil {
		return nil, err
	}
	return s.recheckConfigs(e, "承認を取り消しました")
}

// recheckConfigs runs the check of new configurations again with what was
// asked before, writing nothing.
func (s *Session) recheckConfigs(e *ops.Env, done string) (*ConfigCheckView, error) {
	o, err := e.RecheckConfigs(s.cc.opt, s.now())
	if err != nil {
		return nil, fmt.Errorf("%s。ただし、チェックをやり直せませんでした: %v", done, err)
	}
	s.cc.o = o
	msg := done
	if s.cc.report.XLSX != "" {
		msg += "（レポートは、承認の前に書いたものです。書き直すには、もう一度「チェックする」を押してください）"
	}
	return s.configCheckView(e, msg), nil
}

func checkRow(e *ops.Env, d *ops.CheckedDevice) CheckRowView {
	r := CheckRowView{Host: d.Host, Pack: d.Pack, PackTitle: e.PackTitle(d.Pack), Model: d.Model, Group: d.Group, File: d.File, Verdict: d.Verdict,
		VerdictWord: ops.VerdictTitle(d.Verdict), VerdictMark: ops.VerdictMark(d.Verdict), VerdictTone: ops.VerdictTone(d.Verdict),
		Signals: map[string]SignalView{}, Findings: len(d.Findings)}
	for _, c := range ops.CheckCategories {
		r.Signals[c.ID] = signalView(d.Signals[c.ID])
	}
	return r
}

func signalView(sg ops.Signal) SignalView {
	return SignalView{Mark: sg.Mark(), Tone: sg.Tone(), Errors: sg.Errors, Warnings: sg.Warnings,
		Approved: sg.Approved, Info: sg.Info, Ran: sg.Ran, Why: sg.Why, Text: ops.SignalText(sg), Title: ops.SignalTitle(sg)}
}

// wholeRow is the row （案件全体） of the table of signals, as the HTML form
// has it: only the columns with findings are filled (nil = no finding).
func wholeRow(o *ops.ConfigCheckOutcome) *CheckRowView {
	if len(o.Whole) == 0 {
		return nil
	}
	by := map[string][]ops.Judged{}
	for _, f := range o.Whole {
		by[ops.CategoryOf(f.RuleID)] = append(by[ops.CategoryOf(f.RuleID)], f)
	}
	verdict := ops.VerdictPass
	switch all := ops.SignalOf(o.Whole); {
	case all.Errors > 0:
		verdict = ops.VerdictFail
	case all.Warnings > 0:
		verdict = ops.VerdictCheck
	}
	r := &CheckRowView{Host: WholeHost, Verdict: verdict, VerdictWord: ops.VerdictTitle(verdict), VerdictMark: ops.VerdictMark(verdict),
		VerdictTone: ops.VerdictTone(verdict), Signals: map[string]SignalView{}, Findings: len(o.Whole)}
	for cat, fs := range by {
		r.Signals[cat] = signalView(ops.SignalOf(fs))
	}
	return r
}

func (s *Session) configCheckView(e *ops.Env, msg string) *ConfigCheckView {
	o := s.cc.o
	fail, chk, pass := o.Verdicts()
	v := &ConfigCheckView{
		Summary: fmt.Sprintf("不合格 %d 台・要確認 %d 台・合格 %d 台", fail, chk, pass),
		Fail:    fail, Check: chk, Pass: pass, Message: msg,
		Bases: baseViews(o.Bases), Categories: categoryViews(), Devices: []CheckRowView{}, Whole: []CheckFindingView{},
		WholeRow: CheckRowView{Signals: map[string]SignalView{}}, Tones: toneViews(),
		Notes: append([]string{}, o.Notes...), Unread: len(o.Unread), Files: len(o.Files), Left: o.Left(),
		Report: s.cc.report, Dir: s.cc.dir, By: s.name, ReadOnly: s.readOnly(),
	}
	for _, f := range o.Files {
		if f.Result == nil && f.Left == "" && !ops.IsExcel(f.Path) {
			v.NotRead++
		}
	}
	v.Pairs, v.NewAlone, v.OldAlone, v.Picked = []PairView{}, append([]string{}, o.NewAlone...), append([]string{}, o.OldAlone...), map[string]string{}
	for _, b := range o.Bases {
		if b.Name == ops.BaseOld && b.Used {
			v.Old = true
		}
	}
	for _, p := range o.OldPairs {
		v.Pairs = append(v.Pairs, PairView{New: p.New, Old: p.Old, How: p.How, HowWord: ops.PairTitle(p.How)})
	}
	if list, err := e.Proj.CcPairs(); err == nil {
		for _, p := range list {
			v.Picked[p.New] = p.Old
		}
	}
	for i := range o.Devices {
		v.Devices = append(v.Devices, checkRow(e, &o.Devices[i]))
	}
	v.Kinds = kindViews(e, o)
	if r := wholeRow(o); r != nil {
		v.WholeRow = *r
	}
	for _, f := range o.Whole {
		v.Whole = append(v.Whole, checkFinding(e, o.GenerateOutcome, f))
	}
	return v
}

// RulesDraftView is what making a draft of the table of rules did.
type RulesDraftView struct {
	Path    string   `json:"path"`
	Rules   int      `json:"rules"`
	Stopped int      `json:"stopped"`
	Devices int      `json:"devices"`
	Notes   []string `json:"notes"`
}

// WriteRulesDraft makes a draft of the table of rules (rules/draft.xlsx)
// from the new configurations: the lines on share percent of the devices of
// a vendor or more (0 = the default), of the devices named (none = all),
// the devices put together by the first head letters of their host names
// too (0 = by vendor alone)
// (spec 14.38).
func (s *Session) WriteRulesDraft(share, head int, devices []string) (*RulesDraftView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.beginWrite()
	if err != nil {
		return nil, err
	}
	o, err := e.WriteRulesDraft(ops.RulesDraftOptions{Share: share, Head: head, Devices: devices}, s.now())
	if err != nil {
		return nil, err
	}
	return &RulesDraftView{Path: o.Path, Rules: o.Rules, Stopped: o.Stopped, Devices: o.Devices, Notes: append([]string{}, o.Notes...)}, nil
}

// WriteRulesTemplate writes the template of the table of rules
// (rules/rules.xlsx; appendix C 4.5) and tells where.
func (s *Session) WriteRulesTemplate() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.beginWrite()
	if err != nil {
		return "", err
	}
	return e.WriteRulesTemplate(s.now())
}
