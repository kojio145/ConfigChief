package ui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/ops"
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
	Usable bool   `json:"usable"`
	Used   bool   `json:"used"`
	Why    string `json:"why"` // why it cannot be used or was not used ("" = used)
}

// CategoryView is one column of the table of signals.
type CategoryView struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Base  string `json:"base"` // the base the column needs ("" = none)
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
	NewFiles   int                 `json:"newFiles"` // the files of input/new
	Bases      []BaseView          `json:"bases"`    // Used = the box is ticked at first
	Categories []CategoryView      `json:"categories"`
	Tones      map[string]ToneView `json:"tones"`
	ReadOnly   bool                `json:"readOnly"` // nothing can be approved
	By         string              `json:"by"`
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
}

// CheckLineView is one line of a new configuration with its findings.
type CheckLineView struct {
	No       int      `json:"no"`
	Text     string   `json:"text"`
	State    string   `json:"state"`    // ops.LineRead and the like
	Findings []string `json:"findings"` // the keys
	Tone     string   `json:"tone"`     // fail, check, approved, unread, "" (the strongest of its findings)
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
}

func checkFinding(e *ops.Env, o *ops.GenerateOutcome, f ops.Judged) CheckFindingView {
	return CheckFindingView{FindingView: findingView(e, o, f), Tone: ops.FindingTone(f), Sign: ops.FindingMark(f)}
}

// ConfigDeviceView is one device of the result: the cells, the lines it
// lacks, its findings and its text.
type ConfigDeviceView struct {
	Row      CheckRowView       `json:"row"`
	Missing  []MissingView      `json:"missing"`
	Findings []CheckFindingView `json:"findings"`
	Lines    []CheckLineView    `json:"lines"`
}

// WholeHost is the name the screen gives the row of the findings of no one
// device; ConfigCheckDevice gives those findings for it.
const WholeHost = "（案件全体）"

func baseViews(list []ops.BaseState) []BaseView {
	out := []BaseView{}
	for _, b := range list {
		out = append(out, BaseView{Name: b.Name, Title: ops.BaseTitle(b.Name), Usable: b.Usable, Used: b.Used, Why: b.Why})
	}
	return out
}

func categoryViews() []CategoryView {
	out := []CategoryView{}
	for _, c := range ops.CheckCategories {
		out = append(out, CategoryView{ID: c.ID, Title: c.Title, Base: c.Base})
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
	return &ConfigCheckStartView{NewFiles: len(paths), Bases: baseViews(e.ConfigCheckBases()), Categories: categoryViews(),
		Tones: toneViews(), ReadOnly: s.readOnly(), By: s.name}, nil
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
		v.Findings = append(v.Findings, fv)
		switch {
		case fv.State == "info":
		case fv.State == "approved":
			tone[f.Key] = "approved"
		case f.RuleID == "N-901":
			tone[f.Key] = "unread"
		case f.Severity == check.Error:
			tone[f.Key] = "fail"
		default:
			tone[f.Key] = "check"
		}
	}
	rank := map[string]int{"": 0, "approved": 1, "unread": 2, "check": 3, "fail": 4}
	for _, l := range lines {
		lv := CheckLineView{No: l.No, Text: l.Text, State: l.State, Findings: append([]string{}, l.Findings...)}
		for _, k := range l.Findings {
			if rank[tone[k]] > rank[lv.Tone] {
				lv.Tone = tone[k]
			}
		}
		v.Lines = append(v.Lines, lv)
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
		if f.Result == nil && f.Left == "" {
			v.NotRead++
		}
	}
	for i := range o.Devices {
		v.Devices = append(v.Devices, checkRow(e, &o.Devices[i]))
	}
	if r := wholeRow(o); r != nil {
		v.WholeRow = *r
	}
	for _, f := range o.Whole {
		v.Whole = append(v.Whole, checkFinding(e, o.GenerateOutcome, f))
	}
	return v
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
