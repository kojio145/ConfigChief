package ops

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/kojio145/configchief/internal/caserule"
	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/model"
	"github.com/kojio145/configchief/internal/project"
	"github.com/xuri/excelize/v2"
)

// The outcome of a check of new configurations is made by hand here: the
// engine (configcheck.go) is tested on its own.

const ccSealed = "（伏せ字 #0a1b2c3d）"

type ccBuilder struct {
	o     *ConfigCheckOutcome
	tally *check.Tally
}

func newCCBuilder() *ccBuilder {
	t := check.NewTally()
	o := &ConfigCheckOutcome{GenerateOutcome: &GenerateOutcome{Dir: "out/20261203_100000", Tally: t,
		Hits: map[string]int{}, Refused: map[string]string{}, Disabled: map[string]bool{}}}
	o.Bases = []BaseState{
		{Name: BaseBook, Usable: true, Used: true},
		{Name: BaseOld, Why: "input/old にファイルがありません"},
		{Name: BaseCustomer, Why: "mappings/ に列の割り当てがありません"},
		{Name: BaseGenerated, Usable: true, Used: true},
		{Name: BaseSamples, Usable: true, Used: true},
	}
	o.Inputs = []InputFile{{Path: "input/new/rt-a01.txt", SHA256: strings.Repeat("ab", 32)}}
	o.CaseRules = []*caserule.Rule{
		{ID: "P-001", Title: "NTP サーバーを書く", Severity: check.Error, Kind: caserule.Require},
		{ID: "B-101", Title: "Telnet を許さない", Severity: check.Warning, Kind: caserule.Forbid},
	}
	return &ccBuilder{o: o, tally: t}
}

// finding adds a finding of a device and gives it.
func (b *ccBuilder) finding(d *CheckedDevice, rule, sev, msg string, approved bool, ev ...model.KV) Judged {
	f := Judged{Finding: check.New(rule, sev, d.Host, model.Ref{}, msg, ev...)}
	if approved {
		f.Approval = &project.Approval{ID: "A-" + rule, Rule: rule, By: "tester", Reason: "例外"}
		b.o.Hits[f.Approval.ID]++
		b.o.Approvals = append(b.o.Approvals, *f.Approval)
	}
	d.Findings = append(d.Findings, f)
	b.o.Items = append(b.o.Items, f)
	cat := CategoryOf(rule)
	s := d.Signals[cat]
	s.Ran = true
	switch FindingTone(f) {
	case ToneFail:
		s.Errors++
	case ToneCheck:
		s.Warnings++
	case ToneApproved:
		s.Approved++
	default:
		s.Info++
	}
	d.Signals[cat] = s
	return f
}

// device makes a device of n lines; the line numbers in at get a finding.
func (b *ccBuilder) device(host, pack, model, group string, n int) *CheckedDevice {
	d := &CheckedDevice{Host: host, Pack: pack, Model: model, Group: group, File: "input/new/" + host + ".txt", Signals: map[string]Signal{}}
	for _, c := range CheckCategories {
		if c.Base == "" || c.Base == BaseBook || c.Base == BaseGenerated || c.Base == BaseSamples {
			d.Signals[c.ID] = Signal{Ran: true}
		} else {
			d.Signals[c.ID] = Signal{Why: "基準を使っていません"}
		}
	}
	d.Lines = append(d.Lines, CheckedLine{No: 1, Text: "hostname " + host, State: LineRead})
	for i := 2; i <= n; i++ {
		text := fmt.Sprintf(" description port-%03d", i)
		if i%10 == 0 {
			text = "!"
		}
		state := LineRead
		if text == "!" {
			state = LineIgnored
		}
		d.Lines = append(d.Lines, CheckedLine{No: i, Text: text, State: state})
	}
	for _, c := range []string{"N-901", "N-903", "N-904", "N-906", "N-911", "N-913", "N-914", "V-101", "X-301"} {
		b.tally.Look(c, host, 1)
	}
	return d
}

func (b *ccBuilder) onLine(d *CheckedDevice, no int, f Judged, state string) {
	l := &d.Lines[no-1]
	l.Findings = append(l.Findings, f.Key)
	if state != "" {
		l.State = state
	}
}

func (b *ccBuilder) done(devs ...*CheckedDevice) *ConfigCheckOutcome {
	for _, d := range devs {
		e, w := 0, 0
		for _, f := range d.Findings {
			switch FindingTone(f) {
			case ToneFail:
				e++
			case ToneCheck:
				w++
			}
		}
		switch {
		case e > 0:
			d.Verdict = VerdictFail
		case w > 0:
			d.Verdict = VerdictCheck
		default:
			d.Verdict = VerdictPass
		}
		b.o.Devices = append(b.o.Devices, *d)
	}
	return b.o
}

// smallOutcome is four devices of three makers and a finding of the case.
func smallOutcome() *ConfigCheckOutcome {
	b := newCCBuilder()
	a1 := b.device("rt-a01", "cisco_ios", "C-1000", "東", 30)
	b.onLine(a1, 5, b.finding(a1, "N-901", check.Warning, "読めなかった行: ip frobnicate", false), LineUnknown)
	f := b.finding(a1, "N-903", check.Error, "P-001 NTP サーバーを書く: 含むべき行がありません", false)
	a1.Findings[len(a1.Findings)-1].CaseRule = "P-001"
	b.o.Items[len(b.o.Items)-1].CaseRule = "P-001"
	a1.Missing = append(a1.Missing, MissingLine{Device: "rt-a01", From: "ルール P-001", Text: "ntp server 192.0.2.123", Key: f.Key})
	b.onLine(a1, 7, b.finding(a1, "N-913", check.Error, "パラメータブックと値が違う", false,
		model.KV{Name: "ブック", Value: "192.0.2.1"}, model.KV{Name: "コンフィグ", Value: "192.0.2.2"}), "")
	b.onLine(a1, 8, b.finding(a1, "N-914", check.Warning, "生成したものと違う", false, model.KV{Name: "パスワード", Value: ccSealed}), "")
	a1.Lines[7].Text = "username admin secret 5 ********"
	b.o.Unread = append(b.o.Unread, UnreadLine{Device: "rt-a01", File: a1.File, Line: 5, Text: "ip frobnicate"},
		UnreadLine{Device: "rt-a01", File: a1.File, Line: 6, Text: "ip frobnicate2", Judgment: "要らない"})
	a1.Lines[5].State = LineJudged

	a2 := b.device("rt-a02", "nec_ix", "IX-0001", "東", 20)
	b.onLine(a2, 3, b.finding(a2, "N-906", check.Warning, "見本にある行が無い", false), "")
	a2.Missing = append(a2.Missing, MissingLine{Device: "rt-a02", From: "見本 nec_ix.txt", Parents: []string{"interface GigaEthernet0.0"}, Text: "no shutdown", Key: a2.Findings[0].Key})

	s1 := b.device("sw-b01", "nec_qx", "QX-0001", "西", 10)
	b.onLine(s1, 2, b.finding(s1, "V-101", check.Error, "必須の値がない", true), "")
	b.finding(s1, "X-301", check.Info, "対向の情報", false)

	a3 := b.device("rt-a03", "cisco_ios", "C-1000", "", 10)

	w := Judged{Finding: check.New("N-902", check.Error, "", model.Ref{}, "input/new/broken.txt を取り込めませんでした（空のファイル）")}
	b.o.Whole = append(b.o.Whole, w)
	b.o.Items = append(b.o.Items, w)
	b.tally.Look("N-902", "", 5)
	b.o.Approvals = append(b.o.Approvals, project.Approval{ID: "A-900", Rule: "G-601", By: "tester"})
	return b.done(a1, a2, a3, s1)
}

func ccEnv(t *testing.T) *Env {
	e := newCase(t, nil)
	e.Version = "1.5.16"
	return e
}

func TestConfigCheckReport(t *testing.T) {
	e := ccEnv(t)
	o := smallOutcome()
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.Local)
	files, err := e.writeConfigCheck(o, now)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(files.XLSX, "/reports/config_check.xlsx") || !strings.HasSuffix(files.HTML, "/reports/config_check.html") {
		t.Fatalf("files = %+v", files)
	}

	// The xlsx form.
	f, err := excelize.OpenFile(e.Proj.Path(files.XLSX))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	want := []string{"表紙", "一覧", "指摘ごと", "指摘", "無い行", "読めなかった行", "チェック項目", "承認"}
	if got := f.GetSheetList(); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("sheets = %v, want %v", got, want)
	}
	rows, _ := f.GetRows("一覧")
	if len(rows) != 6 {
		t.Fatalf("一覧 has %d rows, want the heading, the case and 4 devices: %v", len(rows), rows)
	}
	head := strings.Join(rows[0], ",")
	if !strings.HasPrefix(head, "機器,メーカー,機種,グループ,判定,読めない行,値,対向,ルール,見本,ブック,旧,一覧,生成元") {
		t.Errorf("heading = %s", head)
	}
	if rows[1][0] != wholeHost || rows[1][4] != "✕ 不合格" || rows[1][5] != "✕1" {
		t.Errorf("the row of the case = %v", rows[1])
	}
	if rows[2][0] != "rt-a01" || rows[2][4] != "✕ 不合格" || rows[2][5] != "▲1" || rows[2][8] != "✕1" || rows[2][10] != "✕1" || rows[2][11] != "―" || rows[2][13] != "▲1" {
		t.Errorf("rt-a01 = %v", rows[2])
	}
	if rows[5][0] != "sw-b01" || rows[5][4] != "● 合格" || rows[5][6] != "✓1" || rows[5][7] != "● 情報1" {
		t.Errorf("sw-b01 = %v", rows[5])
	}
	// The colours: of a verdict, of a signal, of a column not looked at.
	fill := func(sheet, cell string) string {
		id, err := f.GetCellStyle(sheet, cell)
		if err != nil {
			t.Fatal(err)
		}
		st, err := f.GetStyle(id)
		if err != nil || st == nil || len(st.Fill.Color) == 0 {
			return ""
		}
		c := strings.ToUpper(strings.TrimPrefix(st.Fill.Color[0], "#"))
		if len(c) == 8 {
			c = c[2:]
		}
		return c
	}
	for cell, tone := range map[string]string{"E3": ToneFail, "I3": ToneFail, "F3": ToneCheck, "L3": ToneNone, "G6": ToneApproved, "H6": TonePass, "E4": ToneCheck, "E5": TonePass} {
		if got := fill("一覧", cell); got != toneColors[tone].Fill {
			t.Errorf("一覧!%s is filled %q, want %s (%s)", cell, got, toneColors[tone].Fill, tone)
		}
	}
	if fill("一覧", "A3") != "" {
		t.Error("the host name is filled")
	}
	// The heading is frozen and filtered (book.WriteGrids).
	panes, err := f.GetPanes("一覧")
	if err != nil || !panes.Freeze || panes.YSplit != 1 {
		t.Errorf("panes = %+v, %v", panes, err)
	}

	found, _ := f.GetRows("指摘")
	if len(found) != 1+len(o.Items) {
		t.Fatalf("指摘 has %d rows", len(found))
	}
	var n913 []string
	for _, r := range found {
		if len(r) > 1 && r[1] == "N-913" {
			n913 = r
		}
	}
	if n913 == nil || n913[7] != "input/new/rt-a01.txt" || n913[8] != "7" || n913[5] == "" {
		t.Errorf("N-913 = %v", n913)
	}
	miss, _ := f.GetRows("無い行")
	if len(miss) != 3 || miss[2][2] != "interface GigaEthernet0.0" || miss[1][5] != "N-903" {
		t.Errorf("無い行 = %v", miss)
	}
	unread, _ := f.GetRows("読めなかった行")
	if len(unread) != 3 || unread[1][5] != "未判定" || unread[2][5] != "要らない" {
		t.Errorf("読めなかった行 = %v", unread)
	}
	items, _ := f.GetRows("チェック項目")
	ids := map[string][]string{}
	for _, r := range items[1:] {
		ids[r[0]] = r
	}
	for _, id := range []string{"N-901", "N-914", "V-101", "X-301", "M-403", "S-501", "P-001", "B-101"} {
		if ids[id] == nil {
			t.Errorf("チェック項目 has no %s", id)
		}
	}
	if ids["G-601"] != nil {
		t.Error("チェック項目 has the checks of the generation")
	}
	if r := ids["P-001"]; r == nil || r[1] != "案件のルール（N-903）" {
		t.Errorf("P-001 = %v", r)
	}
	if r := ids["B-101"]; r == nil || r[1] != "基本ルール（N-904）" {
		t.Errorf("B-101 = %v", r)
	}
	if r := ids["M-403"]; r == nil || r[4] != "未実施" || !strings.Contains(r[11], "旧コンフィグ") {
		t.Errorf("M-403 = %v", r)
	}
	appr, _ := f.GetRows("承認")
	if len(appr) != 3 {
		t.Errorf("承認 = %v", appr)
	}
	cover, _ := f.GetRows("表紙")
	coverText := fmt.Sprint(cover)
	for _, w := range []string{"使った基準", "使わなかった基準 外部一覧", "mappings/ に列の割り当てがありません", "SHA-256", "ConfigChief 1.5.16", "不合格の機器"} {
		if !strings.Contains(coverText, w) {
			t.Errorf("表紙 has no %q", w)
		}
	}

	// The HTML form.
	page, err := os.ReadFile(e.Proj.Path(files.HTML))
	if err != nil {
		t.Fatal(err)
	}
	checkCCPage(t, e, o, string(page))
	if !strings.Contains(string(page), ccSealed) || !strings.Contains(string(page), "secret 5 ********") {
		t.Error("the sealed values are not in the page")
	}
	if p := os.Getenv("CC_SAMPLE_HTML"); p != "" {
		_ = os.WriteFile(filepath.Join(p, "config_check_small.html"), page, 0o644)
	}
}

// checkCCPage checks what every page holds: nothing from outside, a row of
// every device, the data of every device, and nothing of this computer.
func checkCCPage(t *testing.T, e *Env, o *ConfigCheckOutcome, page string) {
	t.Helper()
	for _, w := range []string{"http://", "https://", "//cdn", "fetch(", "XMLHttpRequest", "WebSocket", "EventSource", "sendBeacon", "import(", "<link", " src="} {
		if strings.Contains(page, w) {
			t.Errorf("the page contains %q", w)
		}
	}
	for _, w := range []string{e.Proj.Dir, filepath.ToSlash(e.Proj.Dir)} {
		if strings.Contains(page, w) {
			t.Error("the page names the case folder")
		}
	}
	if home, err := os.UserHomeDir(); err == nil && strings.Contains(page, home) {
		t.Error("the page names the home folder")
	}
	rows := regexp.MustCompile(`<tr class="unit" data-h="([^"]*)"`).FindAllStringSubmatch(page, -1)
	if len(rows) != len(o.Devices) {
		t.Fatalf("%d rows of devices, want %d", len(rows), len(o.Devices))
	}
	for i, d := range o.Devices {
		if rows[i][1] != d.Host {
			t.Errorf("row %d = %s, want %s", i, rows[i][1], d.Host)
		}
		re := regexp.MustCompile(`<script type="application/json" id="j` + fmt.Sprint(i) + `">(.*?)</script>`)
		m := re.FindStringSubmatch(page)
		if m == nil {
			t.Fatalf("no data of %s", d.Host)
		}
		var dd ccDevice
		if err := json.Unmarshal([]byte(m[1]), &dd); err != nil {
			t.Fatalf("the data of %s: %v", d.Host, err)
		}
		if dd.Host != d.Host || len(dd.Lines) != len(d.Lines) || len(dd.Signals) != len(CheckCategories) {
			t.Errorf("the data of %s: %d lines, %d signals", d.Host, len(dd.Lines), len(dd.Signals))
		}
	}
	if len(o.Whole) > 0 && !strings.Contains(page, `<tr class="whole">`) {
		t.Error("no row of the case")
	}
}

// A line that would end the script is written so that it does not.
func TestConfigCheckReportScriptText(t *testing.T) {
	e := ccEnv(t)
	b := newCCBuilder()
	d := b.device("rt-a01", "cisco_ios", "", "", 3)
	d.Lines[1].Text = "banner motd </script><b>x</b>"
	o := b.done(d)
	v := e.configCheckView(o, time.Now())
	var page bytes.Buffer
	if err := e.configCheckHTML(v, &page); err != nil {
		t.Fatal(err)
	}
	if strings.Count(page.String(), "</script>") != 2 {
		t.Errorf("the text of a line ends a script")
	}
	checkCCPage(t, e, o, page.String())
}

// 300 devices of 500 lines are written in a few seconds (spec 14.35.8).
func TestConfigCheckReportMany(t *testing.T) {
	e := ccEnv(t)
	b := newCCBuilder()
	packs := []string{"cisco_ios", "nec_ix", "nec_qx"}
	var devs []*CheckedDevice
	for i := 0; i < 300; i++ {
		d := b.device(fmt.Sprintf("rt-%c%03d", 'a'+i%5, i), packs[i%3], fmt.Sprintf("M-%d", i%4), fmt.Sprintf("site-%d", i%7), 500)
		switch i % 10 {
		case 0:
			b.onLine(d, 40, b.finding(d, "N-913", check.Error, "パラメータブックと値が違う", false,
				model.KV{Name: "ブック", Value: fmt.Sprintf("198.18.%d.1", i%250)}), "")
		case 1, 2:
			b.onLine(d, 41, b.finding(d, "N-901", check.Warning, "読めなかった行", false), LineUnknown)
		case 3:
			b.onLine(d, 42, b.finding(d, "N-914", check.Warning, "手で直した所", true), "")
		}
		devs = append(devs, d)
	}
	o := b.done(devs...)
	start := time.Now()
	files, err := e.writeConfigCheck(o, time.Date(2026, 12, 3, 10, 0, 0, 0, time.Local))
	took := time.Since(start)
	if err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(e.Proj.Path(files.HTML))
	if err != nil {
		t.Fatal(err)
	}
	xl, _ := os.Stat(e.Proj.Path(files.XLSX))
	t.Logf("300 devices of 500 lines: %v; HTML %d KB, xlsx %d KB", took, len(page)/1024, xl.Size()/1024)
	if took > 3*time.Second {
		t.Errorf("writing took %v", took)
	}
	if len(page) > 20<<20 {
		t.Errorf("the page is %d MB", len(page)>>20)
	}
	checkCCPage(t, e, o, string(page))
	// The table of signals stands before the data of the devices: the
	// browser shows it before it reads the rest.
	if strings.Index(string(page), "</table>\n<section id=\"detail\"") > strings.Index(string(page), `<script type="application/json"`) {
		t.Error("the data comes before the table")
	}
	if p := os.Getenv("CC_SAMPLE_HTML"); p != "" {
		_ = os.WriteFile(filepath.Join(p, "config_check_300.html"), page, 0o644)
	}
}

// The same outcome gives the same files.
func TestConfigCheckReportSame(t *testing.T) {
	e := ccEnv(t)
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.Local)
	a, err := e.writeConfigCheck(smallOutcome(), now)
	if err != nil {
		t.Fatal(err)
	}
	b, err := e.writeConfigCheck(smallOutcome(), now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	read := func(p string) string {
		data, err := os.ReadFile(e.Proj.Path(p))
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(data), "10:01:00", "10:00:00")
	}
	if read(a.HTML) != read(b.HTML) {
		t.Error("the HTML differs")
	}
}
