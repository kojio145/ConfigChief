package ops

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/caserule"
	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/fsx"
	"github.com/kojio145/configchief/internal/report"
)

// The report of a check of new configurations (spec 14.35.6):
// config_check.xlsx and the HTML that shows the table of signals.
//
// Owner: m33-report.

// The tones of the table of signals and of the lines of a configuration:
// what a cell, a verdict or a line comes to, each with its colour. The
// xlsx form, the HTML form and the screen take the colours from here.
const (
	ToneFail     = "fail"     // an error not approved (red)
	ToneCheck    = "check"    // a warning not approved (yellow)
	ToneApproved = "approved" // approved (blue)
	TonePass     = "pass"     // looked at, nothing found (green)
	ToneNone     = "none"     // not looked at (grey)
	ToneInfo     = "info"     // information only (no colour of its own)
	ToneUnread   = "unread"   // a line no rule read (light red)
	ToneJudged   = "judged"   // a line no rule read that a person judged (grey)
)

// ToneColor is the colour of a tone as "RRGGBB": the fill and the text.
type ToneColor struct {
	Fill, Ink string
}

var toneColors = map[string]ToneColor{
	ToneFail:     {Fill: "FFD7D5", Ink: "82071E"},
	ToneCheck:    {Fill: "FFF1B8", Ink: "6F4E00"},
	ToneApproved: {Fill: "D6E8FF", Ink: "0A3069"},
	TonePass:     {Fill: "D7F5DD", Ink: "116329"},
	ToneNone:     {Fill: "EAEEF2", Ink: "57606A"},
	ToneInfo:     {Fill: "", Ink: "57606A"},
	ToneUnread:   {Fill: "FFEBE9", Ink: "82071E"},
	ToneJudged:   {Fill: "F6F8FA", Ink: "6E7781"},
}

// toneOrder is the order the tones are written in (the style of the HTML).
var toneOrder = []string{ToneFail, ToneCheck, ToneApproved, TonePass, ToneNone, ToneInfo, ToneUnread, ToneJudged}

// ToneColors gives the colour of each tone.
func ToneColors() map[string]ToneColor {
	out := make(map[string]ToneColor, len(toneColors))
	for k, v := range toneColors {
		out[k] = v
	}
	return out
}

// VerdictTone gives the tone of a verdict of a device.
func VerdictTone(v string) string {
	switch v {
	case VerdictFail:
		return ToneFail
	case VerdictCheck:
		return ToneCheck
	}
	return TonePass
}

// VerdictMark gives the mark put before the word of a verdict, so that the
// verdict does not rest on its colour alone.
func VerdictMark(v string) string {
	switch v {
	case VerdictFail:
		return "✕"
	case VerdictCheck:
		return "▲"
	}
	return "●"
}

// FindingTone gives the tone of a finding.
func FindingTone(f Judged) string {
	switch {
	case f.Severity == check.Info:
		return ToneInfo
	case f.Approval != nil:
		return ToneApproved
	case f.Severity == check.Error:
		return ToneFail
	}
	return ToneCheck
}

// FindingMark gives the mark of a finding: ✕ an error, ▲ a warning, ✓
// approved, ⓘ information.
func FindingMark(f Judged) string {
	switch FindingTone(f) {
	case ToneFail:
		return "✕"
	case ToneCheck:
		return "▲"
	case ToneApproved:
		return "✓"
	}
	return "ⓘ"
}

// SignalText gives the text of a cell of the table of signals: the mark,
// and the number of the pieces of information beside a ● (spec 14.35.5).
func SignalText(s Signal) string {
	if s.Ran && s.Tone() == TonePass && s.Info > 0 {
		return s.Mark() + " 情報" + num(s.Info)
	}
	return s.Mark()
}

// SignalTitle tells what a cell of the table of signals holds, in words
// (the tip of the cell on the screen and in the HTML form).
func SignalTitle(s Signal) string { return signalTitle(s) }

// SignalOf sums findings up into a cell of the table of signals (the row
// （案件全体） of the screen).
func SignalOf(fs []Judged) Signal { return signalOf(fs) }

// signalTitle tells what a cell of the table of signals holds, in words.
func signalTitle(s Signal) string {
	if !s.Ran {
		if s.Why != "" {
			return "見ていません: " + s.Why
		}
		return "見ていません"
	}
	return fmt.Sprintf("未承認のエラー %d・未承認の警告 %d・承認済み %d・情報 %d", s.Errors, s.Warnings, s.Approved, s.Info)
}

func tonePaint(tone string, bold bool) book.Paint {
	c := toneColors[tone]
	return book.Paint{Fill: c.Fill, Ink: c.Ink, Bold: bold}
}

// wholeHost is the name of the row of the findings of no one device.
const wholeHost = "（案件全体）"

// ccView is what the two forms of the report share.
type ccView struct {
	o      *ConfigCheckOutcome
	facts  []report.Pair
	counts []report.Pair
	notes  []string
	// used tells the columns whose base was used.
	used map[string]bool
	// byKey is every finding by its key; lineOf the line of a device a
	// finding is about (by key), as the lines of the result tell it.
	byKey  map[string]Judged
	lineOf map[string]int
	// what is where a finding is and what differs, by key (FindingWhat);
	// kinds the same finding of many devices as one row (spec 14.37).
	what  map[string]string
	short map[string]string
	kinds []FindingKind
	// whole is the signals of the row （案件全体）; nil if no finding is of
	// no one device.
	whole        map[string]Signal
	wholeVerdict string
	groups       bool
	stats        []RuleStat
}

// configRules lists the checks a check of new configurations can run, in
// the order of appendix C: N first, then the values, the pairs, the
// migration and the customer's lists.
func configRules() []check.Rule {
	out := check.NewConfigRules()
	for _, r := range check.AllRules() {
		switch check.Kind(r.ID) {
		case "V", "X", "M", "S":
			out = append(out, r)
		}
	}
	return out
}

// configUnder names the check of new configurations the findings of a rule
// of the case go under (appendix C 7).
func configUnder(r *caserule.Rule) string {
	switch r.Kind {
	case caserule.Require:
		return "N-903"
	case caserule.Forbid:
		return "N-904"
	}
	return "N-905"
}

// categoryTitle names a column of the table of signals.
func categoryTitle(id string) string {
	for _, c := range CheckCategories {
		if c.ID == id {
			return c.Title
		}
	}
	return id
}

func categoryBase(id string) string {
	for _, c := range CheckCategories {
		if c.ID == id {
			return c.Base
		}
	}
	return ""
}

// PackTitle names a pack for a person, as the reports do (its id if it has
// no title).
func (e *Env) PackTitle(id string) string { return e.packTitle(id) }

func (e *Env) packTitle(id string) string {
	if p := e.Packs[id]; p != nil {
		if t := p.Title[e.lang()]; t != "" {
			return t
		}
		if t := p.Title["ja"]; t != "" {
			return t
		}
	}
	return id
}

// approvalText tells what became of a finding: approved, open, or that it
// cannot be approved.
func approvalText(f Judged) string {
	switch {
	case f.Approval != nil:
		return "承認済み（" + f.Approval.ID + " " + f.Approval.By + "）"
	case f.Severity == check.Info:
		return "—"
	case !check.Approvable(f.RuleID):
		return "未承認（承認できません。文面を直します）"
	}
	return "未承認"
}

// kindMark is the mark of a kind of findings, as a finding has it.
func kindMark(k *FindingKind) string {
	switch k.Tone() {
	case ToneFail:
		return "✕"
	case ToneCheck:
		return "▲"
	case ToneApproved:
		return "✓"
	}
	return "ⓘ"
}

// KindMark gives the mark of a kind of findings: ✕ ▲ ✓ ⓘ.
func KindMark(k *FindingKind) string { return kindMark(k) }

// kindHosts names the devices of a kind, the first max of them (0 = all);
// the case as a whole is named （案件全体）.
func kindHosts(k *FindingKind, max int) []string {
	var out []string
	for i, h := range k.Devices {
		if max > 0 && i >= max {
			out = append(out, fmt.Sprintf("ほか %d 台", len(k.Devices)-max))
			break
		}
		if h == "" {
			h = wholeHost
		}
		out = append(out, h)
	}
	return out
}

func evidenceText(f Judged) string {
	var ev []string
	for _, kv := range f.Evidence {
		ev = append(ev, kv.Name+"="+kv.Value)
	}
	return strings.Join(ev, "; ")
}

// signalOf sums findings up into a cell of the table of signals.
func signalOf(fs []Judged) Signal {
	s := Signal{Ran: true}
	for _, f := range fs {
		switch FindingTone(f) {
		case ToneInfo:
			s.Info++
		case ToneApproved:
			s.Approved++
		case ToneFail:
			s.Errors++
		default:
			s.Warnings++
		}
	}
	return s
}

func (e *Env) configCheckView(o *ConfigCheckOutcome, now time.Time) *ccView {
	v := &ccView{o: o, used: map[string]bool{}, byKey: map[string]Judged{}, lineOf: map[string]int{}, what: map[string]string{}, short: map[string]string{}}
	if o.GenerateOutcome == nil {
		o.GenerateOutcome = &GenerateOutcome{}
	}
	if o.Tally == nil {
		o.Tally = check.NewTally()
	}
	usedBase := map[string]bool{}
	for _, b := range o.Bases {
		if b.Used {
			usedBase[b.Name] = true
		}
	}
	for _, c := range CheckCategories {
		v.used[c.ID] = c.Base == "" || usedBase[c.Base]
	}
	for _, f := range o.Items {
		v.byKey[f.Key] = f
	}
	for _, f := range o.Whole {
		v.byKey[f.Key] = f
	}
	v.kinds = e.FindingKinds(o)
	defer func() {
		for k, f := range v.byKey {
			if w := e.FindingWhat(f.Finding); w != "" {
				v.what[k] = w
				v.short[k] = e.FindingShort(f.Finding)
			}
		}
	}()
	for _, d := range o.Devices {
		for _, f := range d.Findings {
			if _, ok := v.byKey[f.Key]; !ok {
				v.byKey[f.Key] = f
			}
		}
		for _, l := range d.Lines {
			for _, k := range l.Findings {
				if _, ok := v.lineOf[k]; !ok {
					v.lineOf[k] = l.No
				}
			}
		}
		if d.Group != "" {
			v.groups = true
		}
	}
	if len(o.Whole) > 0 {
		by := map[string][]Judged{}
		for _, f := range o.Whole {
			by[CategoryOf(f.RuleID)] = append(by[CategoryOf(f.RuleID)], f)
		}
		v.whole = map[string]Signal{}
		for cat, fs := range by {
			v.whole[cat] = signalOf(fs)
		}
		all := signalOf(o.Whole)
		switch {
		case all.Errors > 0:
			v.wholeVerdict = VerdictFail
		case all.Warnings > 0:
			v.wholeVerdict = VerdictCheck
		default:
			v.wholeVerdict = VerdictPass
		}
	}

	// The cover (spec 13.3, 14.35.6).
	v.facts = e.facts(now)
	v.facts = append(v.facts, report.Pair{Label: "実施内容", Value: "新規コンフィグのチェック（input/new をそのまま調べました。パラメータブックは書き換えていません）"})
	if len(o.Check.Devices) > 0 {
		v.facts = append(v.facts, report.Pair{Label: "対象の機器", Value: strings.Join(o.Check.Devices, ", ") + "（対向と機器の間のルールは全機器を見ています）"})
	}
	if o.Dir != "" {
		v.facts = append(v.facts, report.Pair{Label: "出力フォルダ", Value: o.Dir})
	}
	packSet := map[string]bool{}
	for _, d := range o.Devices {
		if d.Pack != "" {
			packSet[d.Pack] = true
		}
	}
	for _, f := range o.Files {
		if f != nil && f.Pack != "" {
			packSet[f.Pack] = true
		}
	}
	var packs []string
	for id := range packSet {
		s := id
		if p := e.Packs[id]; p != nil {
			s += " " + p.Version
		}
		packs = append(packs, s)
	}
	sort.Strings(packs)
	v.facts = append(v.facts, report.Pair{Label: "メーカーパック", Value: strings.Join(packs, ", ")})
	var usedNames []string
	for _, b := range o.Bases {
		if b.Used {
			usedNames = append(usedNames, BaseTitle(b.Name))
		}
	}
	if len(usedNames) == 0 {
		usedNames = []string{"なし"}
	}
	v.facts = append(v.facts, report.Pair{Label: "使った基準", Value: strings.Join(usedNames, "、")})
	for _, b := range o.Bases {
		if b.Used {
			continue
		}
		why := b.Why
		if why == "" {
			why = "使わないことにしました"
		}
		v.facts = append(v.facts, report.Pair{Label: "使わなかった基準 " + BaseTitle(b.Name), Value: why})
	}
	for _, in := range o.Inputs {
		v.facts = append(v.facts, report.Pair{Label: "入力 " + in.Path, Value: "SHA-256 " + in.SHA256})
	}

	v.stats = e.ruleStats(o.GenerateOutcome, configRules(), configUnder)
	for i := range v.stats {
		s := &v.stats[i]
		cat := CategoryOf(s.Rule.ID)
		if s.Under != "" {
			cat = CatRule
		}
		if s.State == wordNotRun && !v.used[cat] {
			s.Note = "基準「" + BaseTitle(categoryBase(cat)) + "」を使っていません"
		}
	}
	ran, notRun := 0, 0
	for _, s := range v.stats {
		switch {
		case s.Under != "":
		case s.State == wordNotRun:
			notRun++
		default:
			ran++
		}
	}
	fail, chk, pass := o.Verdicts()
	badFiles := 0
	for _, f := range o.Files {
		if f != nil && f.Err != "" && f.Left == "" {
			badFiles++
		}
	}
	missing := 0
	for _, d := range o.Devices {
		missing += len(d.Missing)
	}
	c := o.Count()
	v.counts = []report.Pair{
		{Label: "機器", Value: num(len(o.Devices))},
		{Label: "不合格の機器", Value: num(fail)},
		{Label: "要確認の機器", Value: num(chk)},
		{Label: "合格の機器", Value: num(pass)},
		{Label: "取り込めなかったファイル", Value: num(badFiles)},
		{Label: "読めなかった行", Value: num(len(o.Unread))},
		{Label: "無い行", Value: num(missing)},
		{Label: "未承認のエラー", Value: num(c.Errors)},
		{Label: "未承認の警告", Value: num(c.Warnings)},
		{Label: "承認済みの指摘", Value: num(c.Approved)},
		{Label: "情報", Value: num(c.Info)},
		{Label: "実施したチェック", Value: num(ran)},
		{Label: "未実施のチェック", Value: num(notRun)},
	}

	if o.Unverified != "" {
		v.notes = append(v.notes, "未承認の指摘が残っているため、出力フォルダに、未承認の印のファイル（UNVERIFIED.txt）を置きました。")
	}
	if notRun > 0 {
		v.notes = append(v.notes, fmt.Sprintf("実施していないチェックが %d 項目あります。「チェック項目」のシートに、理由つきで未実施と書いています（OK ではありません）。", notRun))
	}
	for _, n := range o.BookNotes {
		v.notes = append(v.notes, "パラメータブック: "+n)
	}
	v.notes = append(v.notes, o.Notes...)
	v.notes = append(v.notes, "秘密の値は、コンフィグの文面でも指摘の根拠でも伏せています（根拠は「伏せ字 #…」）。")
	return v
}

// writeConfigCheck writes config_check.xlsx and .html into
// out/<time>/reports (the folder of o.Dir) and gives the files.
func (e *Env) writeConfigCheck(o *ConfigCheckOutcome, now time.Time) (Files, error) {
	v := e.configCheckView(o, now)
	d := e.configCheckDoc(v)
	var page bytes.Buffer
	if err := e.configCheckHTML(v, &page); err != nil {
		return Files{}, err
	}
	base := e.outDir(now)
	defer e.dropEmptyOut(base)
	dir := base + "/reports"
	if err := os.MkdirAll(e.Proj.Path(dir), 0o755); err != nil {
		return Files{}, fmt.Errorf("%s を作れません（%s）", dir, fsx.Why(err))
	}
	out := Files{XLSX: dir + "/config_check.xlsx", HTML: dir + "/config_check.html"}
	var buf bytes.Buffer
	if err := d.WriteXLSX(&buf); err != nil {
		return Files{}, err
	}
	if err := os.WriteFile(e.Proj.Path(out.XLSX), buf.Bytes(), 0o644); err != nil {
		return Files{}, fmt.Errorf("%s を書けません（%s）", out.XLSX, fsx.Why(err))
	}
	if err := os.WriteFile(e.Proj.Path(out.HTML), page.Bytes(), 0o644); err != nil {
		return Files{}, fmt.Errorf("%s を書けません（%s）", out.HTML, fsx.Why(err))
	}
	return out, nil
}

// configCheckDoc builds the xlsx form (spec 14.35.6).
func (e *Env) configCheckDoc(v *ccView) *report.Doc {
	o := v.o
	d := &report.Doc{Title: "新規コンフィグのチェック結果", Cover: "表紙", Facts: v.facts, Counts: v.counts, Notes: v.notes}

	// The table of signals.
	list := report.Sheet{Name: "一覧", Header: []string{"機器", "メーカー", "機種"}}
	if v.groups {
		list.Header = append(list.Header, "グループ")
	}
	list.Header = append(list.Header, "判定")
	verdictCol := len(list.Header) - 1
	for _, c := range CheckCategories {
		list.Header = append(list.Header, c.Title)
	}
	list.Header = append(list.Header, "未承認のエラー", "未承認の警告", "承認済み", "情報", "ファイル")
	addRow := func(cells []string, verdict string, sig func(cat string) (Signal, bool), cnt Count, file string) {
		row := append([]string{}, cells...)
		paint := make([]book.Paint, len(list.Header))
		if verdict != "" {
			row = append(row, VerdictMark(verdict)+" "+VerdictTitle(verdict))
			paint[verdictCol] = tonePaint(VerdictTone(verdict), true)
		} else {
			row = append(row, "")
		}
		for i, c := range CheckCategories {
			s, ok := sig(c.ID)
			if !ok {
				row = append(row, "")
				continue
			}
			row = append(row, SignalText(s))
			paint[verdictCol+1+i] = tonePaint(s.Tone(), false)
		}
		row = append(row, num(cnt.Errors), num(cnt.Warnings), num(cnt.Approved), num(cnt.Info), file)
		list.Rows = append(list.Rows, row)
		list.Paint = append(list.Paint, paint)
	}
	countOf := func(fs []Judged) Count {
		s := signalOf(fs)
		return Count{Errors: s.Errors, Warnings: s.Warnings, Approved: s.Approved, Info: s.Info}
	}
	lead := []string{wholeHost, "", ""}
	if v.groups {
		lead = append(lead, "")
	}
	if v.whole != nil {
		addRow(lead, v.wholeVerdict, func(cat string) (Signal, bool) {
			s, ok := v.whole[cat]
			return s, ok
		}, countOf(o.Whole), "")
	}
	for _, dev := range o.Devices {
		cells := []string{dev.Host, e.packTitle(dev.Pack), dev.Model}
		if v.groups {
			cells = append(cells, dev.Group)
		}
		addRow(cells, dev.Verdict, func(cat string) (Signal, bool) {
			s := dev.Signals[cat]
			if !v.used[cat] && !s.Ran && s.Why == "" {
				s.Why = "基準を使っていません"
			}
			return s, true
		}, countOf(dev.Findings), dev.File)
	}

	// The findings: where in the file instead of the cell of a book.
	files := map[string]string{}
	lines := map[string][]CheckedLine{}
	for _, dev := range o.Devices {
		files[dev.Host] = dev.File
		lines[dev.Host] = dev.Lines
	}
	// The same finding of many devices on one row (spec 14.37.2).
	kinds := report.Sheet{Name: "指摘ごと", Lead: "同じ指摘を 1 行にまとめた表です。並びは 未承認のエラー → 未承認の警告 → 承認済みだけ → 情報、同じ中は台数の多い順です。1 件ずつは「指摘」にあります。",
		Header: []string{"重大度", "ID", "ルール", "内容", "台数", "未承認", "承認済み", "情報", "機器"}}
	for i := range v.kinds {
		k := &v.kinds[i]
		kinds.Rows = append(kinds.Rows, []string{kindMark(k) + " " + check.SeverityTitle(k.Severity), k.RuleID, k.CaseRule, k.Title,
			num(len(k.Devices)), num(k.Open), num(k.Approved), num(k.Info), strings.Join(kindHosts(k, 0), "、")})
		kinds.Paint = append(kinds.Paint, []book.Paint{tonePaint(k.Tone(), false)})
	}

	found := report.Sheet{Name: "指摘", Lead: "指摘の一覧です。承認は、指摘 ID に結び付きます。",
		Header: []string{"重大度", "ID", "ルール", "機器", "内容", "直し方", "承認", "ファイル", "コンフィグの行", "文面", "表", "表の行", "列", "根拠", "指摘 ID"}, Code: []int{9}}
	for _, f := range o.Items {
		dev := f.Device
		if dev == "" {
			dev = wholeHost
		}
		line, text := "", ""
		if n, ok := v.lineOf[f.Key]; ok {
			line = num(n)
			if ls := lines[f.Device]; n >= 1 && n <= len(ls) {
				text = ls[n-1].Text
			}
		} else if f.Line > 0 {
			line = num(f.Line)
		}
		table, col := "", ""
		if f.Ref.Table != "" {
			table = e.tableTitle(f.Ref.Table)
		}
		if f.Ref.Column != "" {
			col = e.columnTitle(f.Ref.Table, f.Ref.Column)
		}
		found.Rows = append(found.Rows, []string{FindingMark(f) + " " + check.SeverityTitle(f.Severity), f.RuleID, f.CaseRule, dev, f.Message,
			ConfigFix(f.RuleID), approvalText(f), files[f.Device], line, text, table, e.keyLabel(f.Ref.Table, f.Ref.Key), col, evidenceText(f), f.Key})
		found.Paint = append(found.Paint, []book.Paint{tonePaint(FindingTone(f), false)})
	}

	// The lines that ought to be there.
	miss := report.Sheet{Name: "無い行", Lead: "含むべき行・見本の行・パラメータブックにある行のうち、コンフィグに無いものです。「入るところ」は、その行が入るはずの親の行です。",
		Header: []string{"機器", "由来", "入るところ", "文面", "重大度", "ID", "承認", "指摘 ID"}, Code: []int{2, 3}}
	for _, dev := range o.Devices {
		for _, m := range dev.Missing {
			sev, id, appr := "", "", ""
			var paint []book.Paint
			if f, ok := v.byKey[m.Key]; ok {
				sev, id, appr = FindingMark(f)+" "+check.SeverityTitle(f.Severity), f.RuleID, approvalText(f)
				paint = []book.Paint{{}, {}, {}, {}, tonePaint(FindingTone(f), false)}
			}
			host := m.Device
			if host == "" {
				host = dev.Host
			}
			miss.Rows = append(miss.Rows, []string{host, m.From, strings.Join(m.Parents, " › "), m.Text, sev, id, appr, m.Key})
			miss.Paint = append(miss.Paint, paint)
		}
	}

	// The lines no rule read.
	unread := report.Sheet{Name: "読めなかった行", Lead: "パックの規則に当たらなかった行です（打ち間違い・未対応の疑い）。判定した行は、指摘にしていません。",
		Header: []string{"機器", "ファイル", "行番号", "親の行", "文面", "判定"}, Code: []int{3, 4}}
	for _, u := range o.Unread {
		j, tone := u.Judgment, ToneJudged
		if j == "" {
			j, tone = "未判定", ToneUnread
		}
		unread.Rows = append(unread.Rows, []string{u.Device, u.File, num(u.Line), strings.Join(u.Parents, " › "), u.Text, j})
		unread.Paint = append(unread.Paint, []book.Paint{{}, {}, {}, {}, {}, tonePaint(tone, false)})
	}

	// The settings beside the old configurations (spec 14.42.4): a row a
	// column of a setting. Only when a device was set beside an old one.
	oldSheet := report.Sheet{Name: "旧との対応", Lead: "旧と組にした台の設定を、旧コンフィグの設定と並べた表です。＝ 旧と同じ・≠ 旧と値が違う・✕ 引き継げていない（旧にあって新に無い）・＋ 旧に無い（新しく足した）。",
		Header: []string{"機器", "旧と比べて", "設定", "場所", "項目", "旧の値", "新の値", "新の行番号"}}
	oldWords := map[string]string{OldSame: "＝ 旧と同じ", OldChanged: "≠ 旧と値が違う", OldMissing: "✕ 引き継げていない", OldAdded: "＋ 旧に無い（新しく足した）"}
	oldTones := map[string]string{OldSame: TonePass, OldChanged: ToneCheck, OldMissing: ToneFail, OldAdded: ToneApproved}
	for _, dev := range o.Devices {
		for _, s := range dev.Old {
			cells := s.Cells
			if len(cells) == 0 {
				cells = []OldValue{{}}
			}
			for _, c := range cells {
				word, tone := oldWords[s.State], oldTones[s.State]
				if s.State == OldChanged && c.Same {
					word, tone = oldWords[OldSame], TonePass
				}
				line := ""
				if s.Line > 0 {
					line = num(s.Line)
				}
				oldSheet.Rows = append(oldSheet.Rows, []string{dev.Host, word, s.Table, s.Where, c.Column, c.Old, c.New, line})
				oldSheet.Paint = append(oldSheet.Paint, []book.Paint{{}, tonePaint(tone, false), {}, {}, {}, {}, {}, {}})
			}
		}
	}

	// The checks.
	items := report.Sheet{Name: "チェック項目", Lead: "このチェックで行える項目のすべてと、その後に案件のルール・基本ルールです。実施していないものは「未実施」と理由を書いています。",
		Header: []string{"ID", "種類", "重大度", "内容", "状態", "単位", "対象", "OK", "指摘のある対象", "承認済み", "指摘の件数", "備考"}}
	for _, s := range v.stats {
		sev := check.SeverityTitle(s.Severity)
		if s.Severity == "" {
			sev = "ルールごと"
		}
		kind := categoryTitle(CategoryOf(s.Rule.ID))
		if s.Under != "" {
			kind = "案件のルール（" + s.Under + "）"
			if strings.HasPrefix(s.Rule.ID, "B-") {
				kind = "基本ルール（" + s.Under + "）"
			}
		}
		row := []string{s.Rule.ID, kind, sev, s.Rule.Title, s.State, s.Unit,
			num(s.Total), num(s.OK), num(s.Open), num(s.Approved), num(s.Findings), s.Note}
		tone := TonePass
		switch {
		case s.State == wordNotRun:
			row[6], row[7], row[8], row[9], row[10] = "", "", "", "", ""
			tone = ToneNone
		case s.Open > 0 && s.Severity == check.Error:
			tone = ToneFail
		case s.Open > 0:
			tone = ToneCheck
		case s.State == wordSettled:
			tone = ToneApproved
		case s.State == wordNothing:
			tone = ToneNone
		}
		items.Rows = append(items.Rows, row)
		items.Paint = append(items.Paint, []book.Paint{{}, {}, {}, {}, tonePaint(tone, false)})
	}

	// The approvals.
	appr := report.Sheet{Name: "承認", Lead: "この案件の承認と、今回それぞれが当たった指摘の件数です。",
		Header: []string{"ID", "対象", "チェック", "機器", "理由", "承認者", "日時", "今回の件数", "備考"}}
	caseIDs := map[string]bool{}
	for _, r := range o.CaseRules {
		caseIDs[r.ID] = true
	}
	for _, a := range o.Approvals {
		rule, dev := a.Rule, a.Device
		if a.Scope != nil {
			rule, dev = a.Scope.Rule, a.Scope.Devices
		}
		note, hits := o.Refused[a.ID], num(o.Hits[a.ID])
		var paint []book.Paint
		switch {
		case note == "" && o.Hits[a.ID] == 0 && !configApproval(rule, caseIDs):
			note, hits = "このチェックでは行わない項目の承認です（生成のチェックなど）", "—"
		case note == "" && o.Hits[a.ID] == 0:
			note = "今回、当たる指摘はありません（指摘がなくなったか、根拠の値が変わりました）"
			paint = []book.Paint{{}, {}, {}, {}, {}, {}, {}, {}, tonePaint(ToneCheck, false)}
		case note != "":
			paint = []book.Paint{{}, {}, {}, {}, {}, {}, {}, {}, tonePaint(ToneCheck, false)}
		}
		appr.Rows = append(appr.Rows, []string{a.ID, e.ApprovalTarget(a), rule, dev, a.ReasonText(), a.By, a.At, hits, note})
		appr.Paint = append(appr.Paint, paint)
	}

	d.Sheets = []report.Sheet{list, kinds, found, miss, unread, items, appr}
	if len(oldSheet.Rows) > 0 {
		d.Sheets = []report.Sheet{list, kinds, found, miss, unread, oldSheet, items, appr}
	}
	return d
}

// configApproval tells whether an approval names a check a check of new
// configurations can make a finding of ("" = any: an approval of one
// finding).
func configApproval(rule string, caseIDs map[string]bool) bool {
	if rule == "" || caseIDs[rule] || strings.HasPrefix(rule, "B-") {
		return true
	}
	switch check.Kind(rule) {
	case "N", "V", "X", "M", "S":
		return true
	}
	return false
}

// The data of a device the HTML form holds, to build its section when it is
// opened (spec 14.35.8: the page shows the table of signals first).
type ccFinding struct {
	ID       string `json:"i"`
	Severity string `json:"s"`
	Tone     string `json:"t"`
	Mark     string `json:"k"`
	Message  string `json:"m"`
	What     string `json:"w,omitempty"` // where it is and what differs (spec 14.37.1)
	Short    string `json:"h,omitempty"` // the same for the right of a line
	Evidence string `json:"e,omitempty"`
	Approval string `json:"a"`
	Fix      string `json:"x,omitempty"`
	Line     int    `json:"n,omitempty"`
	Rule     string `json:"c,omitempty"`
}

type ccMissing struct {
	From    string `json:"f"`
	Parents string `json:"p,omitempty"`
	Text    string `json:"t"`
	Finding int    `json:"k"` // in Findings; -1 = none
}

type ccSignal struct {
	Title string `json:"c"`
	Text  string `json:"k"`
	Tone  string `json:"t"`
	Why   string `json:"w"`
}

type ccDevice struct {
	Host     string      `json:"h"`
	Verdict  string      `json:"v"`
	Tone     string      `json:"vt"`
	Pack     string      `json:"p,omitempty"`
	Model    string      `json:"m,omitempty"`
	Group    string      `json:"g,omitempty"`
	File     string      `json:"f,omitempty"`
	Signals  []ccSignal  `json:"s"`
	Missing  []ccMissing `json:"M,omitempty"`
	Findings []ccFinding `json:"F,omitempty"`
	// Lines: a line no finding is about and a rule read is its text; any
	// other is [text, state, [finding, ...]].
	Lines []any `json:"L,omitempty"`
}

func (v *ccView) findingData(f Judged, line int) ccFinding {
	return ccFinding{ID: f.RuleID, Severity: check.SeverityTitle(f.Severity), Tone: FindingTone(f), Mark: FindingMark(f),
		Message: f.Message, What: v.what[f.Key], Short: v.short[f.Key], Evidence: evidenceText(f), Approval: approvalText(f), Fix: ConfigFix(f.RuleID), Line: line, Rule: f.CaseRule}
}

func (e *Env) deviceData(v *ccView, dev CheckedDevice) ccDevice {
	d := ccDevice{Host: dev.Host, Verdict: VerdictMark(dev.Verdict) + " " + VerdictTitle(dev.Verdict), Tone: VerdictTone(dev.Verdict),
		Pack: e.packTitle(dev.Pack), Model: dev.Model, Group: dev.Group, File: dev.File}
	for _, c := range CheckCategories {
		s := dev.Signals[c.ID]
		why := s.Why
		if !s.Ran && why == "" && !v.used[c.ID] {
			why = "基準を使っていません"
		}
		d.Signals = append(d.Signals, ccSignal{Title: c.Title, Text: SignalText(s), Tone: s.Tone(), Why: why})
	}
	index := map[string]int{}
	add := func(f Judged) int {
		if i, ok := index[f.Key]; ok {
			return i
		}
		index[f.Key] = len(d.Findings)
		line := f.Line
		if n, ok := v.lineOf[f.Key]; ok {
			line = n
		}
		d.Findings = append(d.Findings, v.findingData(f, line))
		return index[f.Key]
	}
	for _, f := range dev.Findings {
		add(f)
	}
	for _, m := range dev.Missing {
		k := -1
		if f, ok := v.byKey[m.Key]; ok {
			k = add(f)
		}
		d.Missing = append(d.Missing, ccMissing{From: m.From, Parents: strings.Join(m.Parents, " › "), Text: m.Text, Finding: k})
	}
	for _, l := range dev.Lines {
		var fs []int
		for _, k := range l.Findings {
			if f, ok := v.byKey[k]; ok {
				fs = append(fs, add(f))
			}
		}
		if len(fs) == 0 && l.State == LineRead {
			d.Lines = append(d.Lines, l.Text)
			continue
		}
		state := l.State
		if fs == nil {
			fs = []int{}
		}
		d.Lines = append(d.Lines, []any{l.Text, state, fs})
	}
	return d
}

func (e *Env) wholeData(v *ccView) ccDevice {
	d := ccDevice{Host: wholeHost, Verdict: VerdictMark(v.wholeVerdict) + " " + VerdictTitle(v.wholeVerdict), Tone: VerdictTone(v.wholeVerdict)}
	for _, c := range CheckCategories {
		s, ok := v.whole[c.ID]
		if !ok {
			d.Signals = append(d.Signals, ccSignal{Title: c.Title, Text: "", Tone: ToneInfo})
			continue
		}
		d.Signals = append(d.Signals, ccSignal{Title: c.Title, Text: SignalText(s), Tone: s.Tone()})
	}
	for _, f := range v.o.Whole {
		d.Findings = append(d.Findings, v.findingData(f, 0))
	}
	return d
}

// scriptJSON writes a value as JSON that may stand inside a script element:
// the encoder writes <, > and & as < and so on.
func scriptJSON(sb *bytes.Buffer, val any) error {
	data, err := json.Marshal(val)
	if err != nil {
		return err
	}
	sb.Write(data)
	return nil
}

// configCheckHTML writes the HTML form: one file that needs nothing from
// outside and sends nothing (spec 14.35.6).
func (e *Env) configCheckHTML(v *ccView, sb *bytes.Buffer) error {
	o := v.o
	esc := html.EscapeString
	title := "新規コンフィグのチェック結果"
	if n := e.Proj.Config.Name; n != "" {
		title += "（" + n + "）"
	}
	sb.WriteString("<!DOCTYPE html>\n<html lang=\"ja\">\n<head>\n<meta charset=\"utf-8\">\n<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	sb.WriteString("<title>" + esc(title) + "</title>\n<style>" + ccStyle)
	for _, t := range toneOrder {
		c := toneColors[t]
		fill := "transparent"
		if c.Fill != "" {
			fill = "#" + c.Fill
		}
		fmt.Fprintf(sb, ".t-%s{background:%s;color:#%s}\n", t, fill, c.Ink)
	}
	sb.WriteString("</style>\n</head>\n<body>\n<h1 id=\"top\">" + esc(title) + "</h1>\n")

	// The summary.
	fail, chk, pass := o.Verdicts()
	sb.WriteString("<div class=\"tiles\">\n")
	for _, t := range []struct {
		v string
		n int
	}{{VerdictFail, fail}, {VerdictCheck, chk}, {VerdictPass, pass}} {
		fmt.Fprintf(sb, "<button type=\"button\" class=\"tile t-%s\" data-f=\"%s\"><span class=\"big\">%d</span><span>%s %s（台）</span></button>\n",
			VerdictTone(t.v), t.v, t.n, VerdictMark(t.v), VerdictTitle(t.v))
	}
	sb.WriteString("</div>\n")
	sb.WriteString("<table class=\"cols\"><tr><th>項目</th>")
	for _, c := range CheckCategories {
		sb.WriteString("<th title=\"" + esc(c.Hint) + "\">" + esc(c.Title) + "</th>")
	}
	sb.WriteString("</tr>\n")
	for _, r := range []struct{ label, tone, mark string }{{"不合格の台数", ToneFail, "✕"}, {"要確認の台数", ToneCheck, "▲"}} {
		sb.WriteString("<tr><th>" + r.label + "</th>")
		for _, c := range CheckCategories {
			if !v.used[c.ID] {
				sb.WriteString("<td class=\"t-none\" title=\"基準を使っていません\">―</td>")
				continue
			}
			n := 0
			for _, d := range o.Devices {
				if d.Signals[c.ID].Tone() == r.tone {
					n++
				}
			}
			if n == 0 {
				sb.WriteString("<td class=\"num\">0</td>")
				continue
			}
			fmt.Fprintf(sb, "<td class=\"num t-%s\">%s %d</td>", r.tone, r.mark, n)
		}
		sb.WriteString("</tr>\n")
	}
	sb.WriteString("</table>\n")

	sb.WriteString("<details class=\"facts\"><summary>実施の記録（案件・日時・版・基準・入力の指紋）と件数</summary>\n<table class=\"facts\">\n")
	for _, p := range v.facts {
		sb.WriteString("<tr><th>" + esc(p.Label) + "</th><td>" + esc(p.Value) + "</td></tr>\n")
	}
	for _, p := range v.counts {
		sb.WriteString("<tr><th>" + esc(p.Label) + "</th><td class=\"num\">" + esc(p.Value) + "</td></tr>\n")
	}
	sb.WriteString("</table>\n</details>\n")
	for _, n := range v.notes {
		sb.WriteString("<p class=\"note\">" + esc(n) + "</p>\n")
	}

	// The same finding of many devices on one row (spec 14.37.2), folded.
	if len(v.kinds) > 0 {
		host := map[string]int{}
		for i, d := range o.Devices {
			host[d.Host] = i
		}
		fmt.Fprintf(sb, "<details class=\"facts kinds\"><summary>指摘ごとのまとめ（%d 種類。同じ指摘を 1 行に）</summary>\n", len(v.kinds))
		sb.WriteString("<table class=\"kinds\"><tr><th>重大度</th><th>ID</th><th>内容</th><th>台数</th><th>未承認</th><th>承認済み</th><th>機器</th></tr>\n")
		for i := range v.kinds {
			k := &v.kinds[i]
			id := k.RuleID
			if k.CaseRule != "" {
				id += "<br>" + esc(k.CaseRule)
			}
			var names []string
			for j, h := range k.Devices {
				if j >= 30 {
					names = append(names, fmt.Sprintf("ほか %d 台", len(k.Devices)-j))
					break
				}
				switch n, ok := host[h]; {
				case h == "":
					names = append(names, "<a href=\"#dw\">"+wholeHost+"</a>")
				case ok:
					names = append(names, fmt.Sprintf("<a href=\"#d%d\">%s</a>", n, esc(h)))
				default:
					names = append(names, esc(h))
				}
			}
			fmt.Fprintf(sb, "<tr><td class=\"nw t-%s\">%s %s</td><td class=\"nw\">%s</td><td>%s</td><td class=\"num\">%d</td><td class=\"num\">%d</td><td class=\"num\">%d</td><td>%s</td></tr>\n",
				k.Tone(), kindMark(k), check.SeverityTitle(k.Severity), id, esc(k.Title), len(k.Devices), k.Open, k.Approved, strings.Join(names, "、"))
		}
		sb.WriteString("</table>\n</details>\n")
	}

	// The table of signals.
	sb.WriteString("<h2>信号の表</h2>\n<p class=\"legend\">● 指摘なし　✕ 未承認のエラー　▲ 未承認の警告　✓ 承認済み　― 見ていない（未実施・対象なし・基準を使わない）。機器名を押すと、その機器のコンフィグと指摘を開きます。</p>\n")
	sb.WriteString("<div class=\"ctl\"><label>表示 <select id=\"flt\"><option value=\"all\">全部</option><option value=\"check\">要確認以上</option><option value=\"fail\">不合格だけ</option><option value=\"pass\">合格だけ</option></select></label>\n")
	sb.WriteString("<label>ホスト名 <input id=\"q\" type=\"search\" placeholder=\"一部で検索\"></label>\n")
	sb.WriteString("<label>まとめ方 <select id=\"by\"><option value=\"\">なし</option><option value=\"pack\">メーカー</option><option value=\"model\">機種</option>")
	if v.groups {
		sb.WriteString("<option value=\"group\">グループ</option>")
	}
	sb.WriteString("<option value=\"head\">ホスト名の頭</option></select></label>\n<label><select id=\"n\" disabled>")
	for i := 1; i <= 16; i++ {
		sel := ""
		if i == 4 {
			sel = " selected"
		}
		fmt.Fprintf(sb, "<option value=\"%d\"%s>%d</option>", i, sel, i)
	}
	sb.WriteString("</select> 文字</label> <span id=\"cnt\"></span></div>\n")
	sb.WriteString("<noscript><p class=\"note\">スクリプトが止められているため、絞り込みと機器ごとの節は使えません。</p></noscript>\n")
	width := 4 + len(CheckCategories)
	fmt.Fprintf(sb, "<table id=\"sig\" data-w=\"%d\"><thead><tr><th>機器</th><th>メーカー</th><th>機種</th><th title=\"その台の結論（未承認のエラーがあれば不合格、警告だけなら要確認）\">判定</th>", width)
	for _, c := range CheckCategories {
		sb.WriteString("<th title=\"" + esc(c.Hint) + "\">" + esc(c.Title) + "</th>")
	}
	sb.WriteString("</tr></thead>\n<tbody>\n")
	if v.whole != nil {
		vt := VerdictTone(v.wholeVerdict)
		fmt.Fprintf(sb, "<tr class=\"whole\"><td><a href=\"#dw\">%s</a></td><td></td><td></td><td class=\"t-%s\">%s %s</td>",
			wholeHost, vt, VerdictMark(v.wholeVerdict), VerdictTitle(v.wholeVerdict))
		for _, c := range CheckCategories {
			s, ok := v.whole[c.ID]
			if !ok {
				sb.WriteString("<td></td>")
				continue
			}
			fmt.Fprintf(sb, "<td class=\"s t-%s\" title=\"%s\">%s</td>", s.Tone(), esc(signalTitle(s)), esc(SignalText(s)))
		}
		sb.WriteString("</tr>\n")
	}
	for i, d := range o.Devices {
		pack := e.packTitle(d.Pack)
		vt := VerdictTone(d.Verdict)
		fmt.Fprintf(sb, "<tr class=\"unit\" data-h=\"%s\" data-v=\"%s\" data-p=\"%s\" data-m=\"%s\" data-g=\"%s\"><td><a href=\"#d%d\">%s</a></td><td>%s</td><td>%s</td><td class=\"t-%s\">%s %s</td>",
			esc(d.Host), esc(d.Verdict), esc(pack), esc(d.Model), esc(d.Group), i, esc(d.Host), esc(pack), esc(d.Model), vt, VerdictMark(d.Verdict), VerdictTitle(d.Verdict))
		for _, c := range CheckCategories {
			s := d.Signals[c.ID]
			if !s.Ran && s.Why == "" && !v.used[c.ID] {
				s.Why = "基準を使っていません"
			}
			fmt.Fprintf(sb, "<td class=\"s t-%s\" title=\"%s\">%s</td>", s.Tone(), esc(signalTitle(s)), esc(SignalText(s)))
		}
		sb.WriteString("</tr>\n")
	}
	sb.WriteString("</tbody></table>\n")
	sb.WriteString("<section id=\"detail\" hidden></section>\n")

	// The data of the sections of the devices, read when one is opened.
	if v.whole != nil {
		sb.WriteString("<script type=\"application/json\" id=\"jw\">")
		if err := scriptJSON(sb, e.wholeData(v)); err != nil {
			return err
		}
		sb.WriteString("</script>\n")
	}
	for i, d := range o.Devices {
		fmt.Fprintf(sb, "<script type=\"application/json\" id=\"j%d\">", i)
		if err := scriptJSON(sb, e.deviceData(v, d)); err != nil {
			return err
		}
		sb.WriteString("</script>\n")
	}
	sb.WriteString("<script>" + ccScript + "</script>\n</body>\n</html>\n")
	return nil
}

// The style of the HTML form: the fonts of the other reports (report.style).
const ccStyle = `
body { font-family: "Yu Gothic UI", "Meiryo", "Segoe UI", sans-serif; margin: 24px; color: #1f2328; background: #fff; -webkit-print-color-adjust: exact; print-color-adjust: exact; }
h1 { font-size: 22px; margin: 0 0 12px; }
h2 { font-size: 17px; margin: 28px 0 6px; padding-top: 8px; border-top: 2px solid #d0d7de; }
h3 { font-size: 15px; margin: 20px 0 6px; }
p { margin: 4px 0 8px; }
p.note { color: #7d4e00; }
p.legend, p.sub { color: #57606a; font-size: 13px; }
span.what { color: #57606a; font-size: 12px; }
table { border-collapse: collapse; font-size: 13px; }
th, td { border: 1px solid #d0d7de; padding: 3px 8px; text-align: left; vertical-align: top; }
th { background: #d9e1f2; }
td.num { text-align: right; }
td.nw, th { white-space: nowrap; }
.tiles { display: flex; gap: 12px; flex-wrap: wrap; margin: 8px 0 12px; }
.tile { border: 1px solid #d0d7de; border-radius: 6px; padding: 8px 18px; min-width: 150px; text-align: left; font: inherit; cursor: pointer; }
.tile span { display: block; }
.tile .big { font-size: 40px; font-weight: bold; line-height: 1.1; }
table.cols td { text-align: center; min-width: 52px; }
details.facts { margin: 12px 0; }
details.facts summary { cursor: pointer; color: #0969da; }
table.facts th { background: #f6f8fa; font-weight: normal; }
.ctl { display: flex; gap: 14px; flex-wrap: wrap; align-items: center; margin: 8px 0; font-size: 13px; }
.ctl input, .ctl select { font: inherit; }
#cnt { color: #57606a; }
#sig thead th { position: sticky; top: 0; z-index: 2; }
#sig td.s { text-align: center; white-space: nowrap; }
#sig tr.whole td { border-bottom: 2px solid #8c959f; }
#sig tr.grp th { background: #eef1f4; cursor: pointer; font-weight: bold; }
#sig a, #detail a { color: #0969da; }
#detail { margin-top: 24px; }
#detail h2 .v { font-size: 14px; padding: 2px 8px; border-radius: 4px; margin-left: 8px; }
table.cfg { width: 100%; }
table.cfg td { border: none; border-bottom: 1px solid #eaeef2; padding: 1px 6px; }
table.cfg td.no { color: #6e7781; text-align: right; width: 4em; user-select: none; }
table.cfg td.code, td.code { font-family: Consolas, "MS Gothic", monospace; white-space: pre-wrap; word-break: break-all; }
table.cfg td.why { font-size: 12px; width: 40%; }
table.cfg tr.hit { cursor: pointer; }
table.cfg tr.ign td.code { color: #6e7781; }
table.cfg tr.fx td { background: #fff; border: 1px solid #d0d7de; }
table.cfg tr.target td { outline: 2px solid #0969da; }
ul.fx { margin: 2px 0; padding-left: 18px; }
@media print { #sig thead th { position: static; } .ctl, noscript { display: none; } .tile { cursor: default; } }
`

// The script of the HTML form. It reads nothing from outside and sends
// nothing: it sorts the rows of the page and builds the section of a device
// from the data in the page.
const ccScript = `
(function () {
  var tbody = document.querySelector('#sig tbody');
  var width = +document.getElementById('sig').getAttribute('data-w');
  var whole = tbody.querySelector('tr.whole');
  var rows = [].slice.call(tbody.querySelectorAll('tr.unit'));
  var flt = document.getElementById('flt'), q = document.getElementById('q');
  var by = document.getElementById('by'), n = document.getElementById('n');
  var shut = {};
  function h(s) {
    return String(s).replace(/[&<>"]/g, function (c) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c];
    });
  }
  function key(r) {
    var d = r.dataset;
    switch (by.value) {
      case 'pack': return d.p || '（メーカーなし）';
      case 'model': return d.m || '（機種なし）';
      case 'group': return d.g || '（グループなし）';
      case 'head': return d.h.slice(0, +n.value);
    }
    return '';
  }
  function shown(r) {
    var v = r.dataset.v, f = flt.value;
    if (f === 'fail' && v !== 'fail') return false;
    if (f === 'check' && v === 'pass') return false;
    if (f === 'pass' && v !== 'pass') return false;
    var s = q.value.trim().toLowerCase();
    return !s || r.dataset.h.toLowerCase().indexOf(s) >= 0;
  }
  function draw() {
    n.disabled = by.value !== 'head';
    var frag = document.createDocumentFragment(), seen = 0;
    if (whole) frag.appendChild(whole);
    if (!by.value) {
      rows.forEach(function (r) {
        r.hidden = !shown(r);
        if (!r.hidden) seen++;
        frag.appendChild(r);
      });
    } else {
      var groups = {}, order = [];
      rows.forEach(function (r) {
        var k = key(r);
        if (!groups[k]) { groups[k] = []; order.push(k); }
        groups[k].push(r);
      });
      order.sort();
      order.forEach(function (k) {
        var g = groups[k], fail = 0, chk = 0, vis = 0;
        g.forEach(function (r) {
          if (r.dataset.v === 'fail') fail++;
          else if (r.dataset.v === 'check') chk++;
          if (shown(r)) vis++;
        });
        var gk = by.value + '\u0000' + k;
        var tr = document.createElement('tr');
        tr.className = 'grp';
        tr.hidden = vis === 0;
        tr.innerHTML = '<th colspan="' + width + '">' + (shut[gk] ? '▶ ' : '▼ ') + h(k) + '　' + g.length + ' 台' +
          '（<span class="t-fail">✕ 不合格 ' + fail + '</span>・<span class="t-check">▲ 要確認 ' + chk + '</span>）</th>';
        tr.addEventListener('click', function () { shut[gk] = !shut[gk]; draw(); });
        frag.appendChild(tr);
        g.forEach(function (r) {
          var ok = shown(r);
          if (ok) seen++;
          r.hidden = !ok || !!shut[gk];
          frag.appendChild(r);
        });
      });
    }
    tbody.textContent = '';
    tbody.appendChild(frag);
    document.getElementById('cnt').textContent = seen + ' / ' + rows.length + ' 台';
  }
  [flt, by, n].forEach(function (el) { el.addEventListener('change', draw); });
  q.addEventListener('input', draw);
  [].forEach.call(document.querySelectorAll('.tile'), function (t) {
    t.addEventListener('click', function () {
      var f = t.getAttribute('data-f');
      flt.value = f;
      draw();
      document.getElementById('sig').scrollIntoView();
    });
  });

  var cache = {}, cur = null;
  function data(id) {
    if (!cache[id]) {
      var el = document.getElementById('j' + id);
      if (!el) return null;
      cache[id] = JSON.parse(el.textContent);
    }
    return cache[id];
  }
  function finding(f, id) {
    var at = f.n ? '<a href="#d' + id + '-' + f.n + '">' + f.n + '</a>' : '';
    return '<tr><td class="nw t-' + f.t + '">' + h(f.k + ' ' + f.s) + '</td><td class="nw">' + h(f.i) + (f.c ? '<br>' + h(f.c) : '') +
      '</td><td>' + at + '</td><td>' + h(f.m) + (f.w ? '<br><span class="what">' + h(f.w) + '</span>' : '') + '</td><td>' + h(f.e || '') + '</td><td>' + h(f.a) + '</td><td>' + h(f.x || '') + '</td></tr>';
  }
  var worst = { fail: 5, check: 4, approved: 3, info: 2 };
  function build(d, id) {
    var s = '<h2>' + h(d.h) + '<span class="v t-' + d.vt + '">' + h(d.v) + '</span></h2>';
    var facts = [];
    if (d.p) facts.push('メーカー ' + h(d.p));
    if (d.m) facts.push('機種 ' + h(d.m));
    if (d.g) facts.push('グループ ' + h(d.g));
    if (d.f) facts.push('ファイル ' + h(d.f));
    s += '<p class="sub">' + facts.join('　') + '　<a href="#top">信号の表へ戻る</a></p>';
    s += '<table class="cols"><tr>';
    d.s.forEach(function (g) { s += '<th>' + h(g.c) + '</th>'; });
    s += '</tr><tr>';
    d.s.forEach(function (g) { s += '<td class="t-' + g.t + '" title="' + h(g.w || '') + '">' + h(g.k) + '</td>'; });
    s += '</tr></table>';
    var whys = d.s.filter(function (g) { return g.w; });
    if (whys.length) {
      s += '<p class="sub">' + whys.map(function (g) { return '― ' + h(g.c) + ': ' + h(g.w); }).join('　') + '</p>';
    }
    var F = d.F || [];
    if (d.M && d.M.length) {
      s += '<h3>無い行（' + d.M.length + ' 行）</h3><table><tr><th>判定</th><th>由来</th><th>入るところ</th><th>文面</th></tr>';
      d.M.forEach(function (m) {
        var f = m.k >= 0 ? F[m.k] : null;
        s += '<tr><td class="nw t-' + (f ? f.t : 'info') + '">' + (f ? h(f.k + ' ' + f.s + ' ' + f.i) : '') + '</td><td>' + h(m.f) +
          '</td><td class="code">' + h(m.p || '（いちばん上）') + '</td><td class="code">' + h(m.t) + '</td></tr>';
      });
      s += '</table>';
    }
    s += '<h3>指摘（' + F.length + ' 件）</h3>';
    if (F.length) {
      s += '<table><tr><th>重大度</th><th>ID</th><th>行</th><th>内容</th><th>根拠</th><th>承認</th><th>直し方</th></tr>';
      F.forEach(function (f) { s += finding(f, id); });
      s += '</table>';
    } else {
      s += '<p class="sub">ありませんでした</p>';
    }
    if (d.L && d.L.length) {
      s += '<h3>コンフィグの全文（' + d.L.length + ' 行）</h3><p class="sub">色の付いた行を押すと、その行の指摘が開きます。薄い赤は読めなかった行、灰色は判定済みの行です。</p><table class="cfg">';
      d.L.forEach(function (l, i) {
        var no = i + 1;
        if (typeof l === 'string') {
          s += '<tr id="L' + no + '"><td class="no">' + no + '</td><td class="code">' + h(l) + '</td><td class="why"></td></tr>';
          return;
        }
        var fs = l[2], tone = '', top = null;
        fs.forEach(function (k) {
          var f = F[k];
          if (f && (!top || worst[f.t] > worst[top.t])) top = f;
        });
        var cls = '';
        if (top && top.t !== 'info') tone = top.t;
        else if (l[1] === 'unknown') tone = 'unread';
        else if (l[1] === 'judged') tone = 'judged';
        if (tone) cls = 't-' + tone;
        if (l[1] === 'ignored') cls += ' ign';
        var why = '';
        if (top) {
          why = h(top.k + ' ' + top.i + ' ' + (top.h || top.m));
          if (fs.length > 1) why += '（ほか ' + (fs.length - 1) + ' 件）';
          cls += ' hit';
        } else if (l[1] === 'unknown') {
          why = '読めなかった行';
        } else if (l[1] === 'judged') {
          why = '判定済み';
        }
        s += '<tr id="L' + no + '" class="' + cls + '" data-f="' + fs.join(',') + '"><td class="no">' + no + '</td><td class="code">' +
          h(l[0]) + '</td><td class="why">' + why + '</td></tr>';
      });
      s += '</table>';
    }
    return s;
  }
  function toggle(tr) {
    var next = tr.nextElementSibling;
    if (next && next.className === 'fx') { next.remove(); return; }
    var F = (cur && cur.F) || [], ids = tr.getAttribute('data-f');
    if (!ids) return;
    var s = '<td></td><td colspan="2"><ul class="fx">';
    ids.split(',').forEach(function (k) {
      var f = F[+k];
      if (!f) return;
      s += '<li><span class="t-' + f.t + '">' + h(f.k + ' ' + f.s) + '</span> ' + h(f.i) + (f.c ? '（' + h(f.c) + '）' : '') + ' ' + h(f.m) + (f.w ? '<br>' + h(f.w) : '') +
        (f.e ? '<br>根拠: ' + h(f.e) : '') + '<br>承認: ' + h(f.a) + (f.x ? '<br>直し方: ' + h(f.x) : '') + '</li>';
    });
    var row = document.createElement('tr');
    row.className = 'fx';
    row.innerHTML = s + '</ul></td>';
    tr.parentNode.insertBefore(row, tr.nextSibling);
  }
  var sec = document.getElementById('detail');
  sec.addEventListener('click', function (ev) {
    var tr = ev.target.closest('table.cfg tr.hit');
    if (tr) toggle(tr);
  });
  var openID = null;
  function show() {
    var m = /^#d(w|\d+)(?:-(\d+))?$/.exec(location.hash);
    if (!m) { sec.hidden = true; openID = null; return; }
    if (openID !== m[1]) {
      cur = data(m[1]);
      if (!cur) { sec.hidden = true; return; }
      sec.innerHTML = build(cur, m[1]);
      openID = m[1];
    }
    sec.hidden = false;
    var old = sec.querySelector('tr.target');
    if (old) old.classList.remove('target');
    var ln = m[2] && document.getElementById('L' + m[2]);
    if (ln) {
      ln.classList.add('target');
      var next = ln.nextElementSibling;
      if (ln.classList.contains('hit') && !(next && next.className === 'fx')) toggle(ln);
      ln.scrollIntoView({ block: 'center' });
    } else {
      sec.scrollIntoView();
    }
  }
  window.addEventListener('hashchange', show);
  window.addEventListener('beforeprint', function () {
    var f = document.querySelector('details.facts');
    if (f) f.open = true;
  });
  draw();
  show();
})();
`
