package ops

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/project"
)

// The made-up new configurations of the tests of the check of new
// configurations: two Cisco routers whose link is in two OSPF areas, one
// of them with a line no rule reads, a reference to an ACL that is not
// there and the HTTP server on; an NEC IX and an NEC QX that are in order.
var ccDevices = []string{"rt-a01", "rt-a02", "ix-a01", "qx-a01"}

func ccFiles(t *testing.T, extra map[string]string) map[string]string {
	t.Helper()
	files := map[string]string{}
	for _, n := range ccDevices {
		data, err := os.ReadFile("testdata/newcheck/" + n + ".txt")
		if err != nil {
			t.Fatal(err)
		}
		files["input/new/"+n+".txt"] = string(data)
	}
	for k, v := range extra {
		files[k] = v
	}
	return files
}

const ccRules = `rules:
  - id: P-001
    title: SSH の版 2 を指定している
    severity: error
    devices: "vendor:cisco_ios"
    require_line: '^ip ssh version 2$'
  - id: P-002
    title: HTTP サーバを止めている
    severity: error
    devices: "vendor:cisco_ios"
    forbid_line: '^ip http server$'
  - id: P-003
    title: NTP サーバはルータの間でそろえる
    severity: warning
    devices: "vendor:cisco_ios"
    equal_across: {table: ntp_servers, column: server}
  - id: P-004
    title: VTY には時間切れがある
    severity: error
    devices: "rt-*"
    under: '^line vty'
    require_line: '^exec-timeout '
`

func checked(t *testing.T, o *ConfigCheckOutcome, host string) *CheckedDevice {
	t.Helper()
	for i := range o.Devices {
		if o.Devices[i].Host == host {
			return &o.Devices[i]
		}
	}
	t.Fatalf("no device %s in the result", host)
	return nil
}

func ccFindings(d *CheckedDevice, rule string) []Judged {
	var out []Judged
	for _, f := range d.Findings {
		if f.RuleID == rule {
			out = append(out, f)
		}
	}
	return out
}

func lineOf(d *CheckedDevice, no int) CheckedLine {
	for _, l := range d.Lines {
		if l.No == no {
			return l
		}
	}
	return CheckedLine{}
}

// The new configurations are checked as they are, with no book: the files
// that were not read, the lines no rule read, the values, the pairs and the
// rules of the case on the text that was written. Each device gets its
// verdict and the cells of the table of signals; nothing but the log (and
// the report) is written.
func TestConfigCheckWithoutBook(t *testing.T) {
	e := newCase(t, ccFiles(t, map[string]string{"input/new/empty.txt": "", "rules/case.yaml": ccRules}))
	e.Proj.Config.Checks.Disable = []string{"B-*"} // TestConfigCheckBasicRules has them
	o, err := e.ConfigCheck(ConfigCheckOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	// The order: fail, check, pass; by host name within.
	var order []string
	for _, d := range o.Devices {
		order = append(order, d.Host+":"+d.Verdict)
	}
	if got := strings.Join(order, " "); got != "rt-a01:fail rt-a02:check ix-a01:pass qx-a01:pass" {
		t.Errorf("devices = %s", got)
	}
	if f, c, p := o.Verdicts(); f != 1 || c != 1 || p != 2 {
		t.Errorf("verdicts = %d %d %d", f, c, p)
	}

	// N-902: the empty file, of the case as a whole, not approvable.
	if len(o.Whole) != 1 || o.Whole[0].RuleID != "N-902" || o.Whole[0].At != "input/new/empty.txt" || check.Approvable("N-902") {
		t.Errorf("the case as a whole = %+v", o.Whole)
	}

	a01 := checked(t, o, "rt-a01")
	// N-901: the line and the line below it are one finding.
	unread := ccFindings(a01, "N-901")
	if len(unread) != 1 || unread[0].Line != 6 || !strings.Contains(unread[0].Message, "下の 1 行も含みます") {
		t.Fatalf("N-901 = %+v", unread)
	}
	for _, no := range []int{6, 7} {
		if l := lineOf(a01, no); l.State != LineUnknown || !has(l.Findings, unread[0].Key) {
			t.Errorf("line %d = %+v", no, l)
		}
	}
	// N-903 and N-904 on the text that was written, with the rule of the
	// case and the line of the file.
	req := ccFindings(a01, "N-903")
	if len(req) != 1 || req[0].CaseRule != "P-001" || req[0].Severity != check.Error {
		t.Errorf("N-903 = %+v", req)
	}
	forb := ccFindings(a01, "N-904")
	if len(forb) != 1 || forb[0].CaseRule != "P-002" || forb[0].Line != 4 || !has(lineOf(a01, 4).Findings, forb[0].Key) {
		t.Errorf("N-904 = %+v", forb)
	}
	if len(a01.Missing) != 1 || a01.Missing[0].From != "ルール P-001" || a01.Missing[0].Text != "^ip ssh version 2$" {
		t.Errorf("the missing lines = %+v", a01.Missing)
	}
	// The values and the pairs, on the lines they came from.
	v := ccFindings(a01, "V-106")
	if len(v) != 1 || v[0].Line != 15 || v[0].At != "" {
		t.Errorf("V-106 = %+v", v)
	}
	if x := ccFindings(a01, "X-331"); len(x) != 1 {
		t.Errorf("X-331 = %+v", x)
	}
	sig := a01.Signals
	for cat, want := range map[string]string{CatUnread: "▲1", CatValue: "✕1", CatPeer: "✕1", CatRule: "✕2", CatBook: "―", CatSample: "―", CatGenerated: "―"} {
		if got := sig[cat].Mark(); got != want {
			t.Errorf("rt-a01 %s = %s, want %s", cat, got, want)
		}
	}
	if s := sig[CatBook]; s.Ran || !strings.Contains(s.Why, "パラメータブック") {
		t.Errorf("the column of the book = %+v", s)
	}

	// N-905 on the design data: the NTP server of rt-a02 is not the one of
	// rt-a01, the first device.
	a02 := checked(t, o, "rt-a02")
	if n := ccFindings(a02, "N-905"); len(n) != 1 || n[0].CaseRule != "P-003" || n[0].Severity != check.Warning {
		t.Errorf("N-905 = %+v", n)
	}
	if got := a02.Signals[CatRule].Mark(); got != "▲1" {
		t.Errorf("rt-a02 rule = %s", got)
	}
	// The rule of lines below a parent: both have exec-timeout.
	for _, d := range o.Devices {
		for _, f := range d.Findings {
			if f.CaseRule == "P-004" {
				t.Errorf("P-004 on %s: %s", d.Host, f.Message)
			}
		}
	}
	// The NEC devices: no rule is for them.
	ix := checked(t, o, "ix-a01")
	if s := ix.Signals[CatRule]; s.Ran || s.Mark() != "―" {
		t.Errorf("ix-a01 rule = %+v", s)
	}
	if ix.Signals[CatValue].Mark() != "●" || ix.Signals[CatUnread].Mark() != "●" {
		t.Errorf("ix-a01 = %+v", ix.Signals)
	}
	for _, f := range o.Items {
		if check.Kind(f.RuleID) == "G" {
			t.Errorf("a check of the generation: %s %s", f.RuleID, f.Message)
		}
	}
	if !o.Tally.Ran("N-901") || !o.Tally.Ran("N-903") || o.Tally.Skipped("V-113")[""] == "" {
		t.Errorf("the tally")
	}
	if o.Left() == 0 {
		t.Error("nothing is left")
	}

	// Nothing but the log was written: no book, no judgments.
	for _, rel := range []string{e.Proj.Config.Book, "state/judgments.yaml", "state/approvals.yaml"} {
		if exists(e, rel) {
			t.Errorf("%s was written", rel)
		}
	}
	if !strings.Contains(read(t, e, "state/log.txt"), "check-configs: 4 台（不合格 1、要確認 1、合格 2）、取り込めなかったファイル 1") {
		t.Errorf("the log:\n%s", read(t, e, "state/log.txt"))
	}

	// The bases that are not there cannot be asked for.
	if _, err := e.ConfigCheck(ConfigCheckOptions{Bases: []string{"book"}, BasesGiven: true}, at); err == nil || !strings.Contains(err.Error(), "パラメータブック") {
		t.Errorf("--base book without a book: %v", err)
	}
	if _, err := e.ConfigCheck(ConfigCheckOptions{Bases: []string{"paper"}, BasesGiven: true}, at); err == nil {
		t.Error("an unknown base")
	}
	if _, err := e.ConfigCheck(ConfigCheckOptions{Devices: []string{"rt-z99"}}, at); err == nil {
		t.Error("an unknown device")
	}
}

// The devices asked for are the ones shown; the pairs and the rules across
// devices still look at all of them.
func TestConfigCheckDevices(t *testing.T) {
	e := newCase(t, ccFiles(t, map[string]string{"input/new/empty.txt": "", "rules/case.yaml": ccRules}))
	o, err := e.RecheckConfigs(ConfigCheckOptions{Devices: []string{"rt-a02"}}, at)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Devices) != 1 || o.Devices[0].Host != "rt-a02" {
		t.Fatalf("devices = %+v", o.Devices)
	}
	if n := ccFindings(&o.Devices[0], "N-905"); len(n) != 1 {
		t.Errorf("N-905 looks at rt-a01 too: %+v", n)
	}
	for _, f := range o.Items {
		if f.Device != "rt-a02" && f.Device != "" {
			t.Errorf("a finding of %s", f.Device)
		}
	}
	for _, u := range o.Unread {
		if u.Device != "rt-a02" {
			t.Errorf("an unread line of %s", u.Device)
		}
	}
	if len(o.Whole) != 1 {
		t.Errorf("the case as a whole = %+v", o.Whole)
	}
	// RecheckConfigs writes nothing.
	if exists(e, "state/log.txt") || exists(e, "out") {
		t.Error("something was written")
	}
}

// The judgments of the unread lines count (spec 8.4), and an approval turns
// a finding blue.
func TestConfigCheckJudgedAndApproved(t *testing.T) {
	e := newCase(t, ccFiles(t, nil))
	src, err := e.Import("new", "")
	if err != nil {
		t.Fatal(err)
	}
	jd, err := e.judging(src, e.sideView(src))
	if err != nil || len(jd.Groups) != 1 {
		t.Fatalf("groups = %v, %v", jd, err)
	}
	o, err := e.RecheckConfigs(ConfigCheckOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	a01 := checked(t, o, "rt-a01")
	unread := ccFindings(a01, "N-901")
	if len(unread) != 1 || len(o.Unread) != 2 || o.Unread[0].Judgment != "未判定" || o.Unread[1].Parents[0] != "made-up-feature alpha" {
		t.Fatalf("N-901 = %+v, unread lines %+v", unread, o.Unread)
	}
	// The approval.
	done, left, err := e.ApproveFindings(o.Items, []string{unread[0].Key}, "検証で確認", "担当A", at)
	if err != nil || len(done) != 1 || len(left) != 0 {
		t.Fatalf("approve: %v %v %v", done, left, err)
	}
	o, err = e.RecheckConfigs(ConfigCheckOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	if got := checked(t, o, "rt-a01").Signals[CatUnread].Mark(); got != "✓1" {
		t.Errorf("approved = %s", got)
	}
	// The judgment: the lines are judged, and no finding.
	if _, err := e.JudgeLines(JudgeRequest{Source: "new", Group: jd.Groups[0].ID, Verdict: project.VerdictNotNeeded, Reason: "使わない", By: "担当A"}, at); err != nil {
		t.Fatal(err)
	}
	o, err = e.RecheckConfigs(ConfigCheckOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	a01 = checked(t, o, "rt-a01")
	if n := ccFindings(a01, "N-901"); len(n) != 0 {
		t.Errorf("N-901 after the judgment = %+v", n)
	}
	if l := lineOf(a01, 6); l.State != LineJudged {
		t.Errorf("line 6 = %+v", l)
	}
	if a01.Signals[CatUnread].Mark() != "●" || o.Unread[0].Judgment != "要らない" {
		t.Errorf("unread = %s, %+v", a01.Signals[CatUnread].Mark(), o.Unread)
	}
}

// The bases (spec 14.35.4): the book (N-911 to N-913), the old side with
// the mapping of the book (M), and the configuration the book gives now
// (N-914). The book is not written, and "--base none" uses none of them.
func TestConfigCheckBases(t *testing.T) {
	files := map[string]string{}
	for k, v := range ccFiles(t, nil) {
		if strings.Contains(k, "/rt-") {
			files[k] = v
			files[strings.Replace(k, "input/new/", "input/old/", 1)] = v
		}
	}
	e := newCase(t, files)
	e.Proj.Config.Checks.Disable = []string{"B-*"}
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	if _, err := e.MakeBook("new", false, at); err != nil {
		t.Fatal(err)
	}
	// The new configurations change after the book was made.
	a01 := strings.Replace(files["input/new/rt-a01.txt"], " description to rt-a02", " description to rt-a02 now", 1)
	a02 := strings.Replace(files["input/new/rt-a02.txt"], "ntp server 203.0.113.124", "ntp server 203.0.113.200", 1)
	for name, text := range map[string]string{"rt-a01": a01, "rt-a02": a02} {
		if err := writeTestFile(e.Proj.Path("input/new/"+name+".txt"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	before, err := os.ReadFile(e.Proj.BookPath())
	if err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(e.Proj.BookPath())

	o, err := e.ConfigCheck(ConfigCheckOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for _, b := range o.Bases {
		used[b.Name] = b.Used
	}
	if !used[BaseBook] || !used[BaseOld] || !used[BaseGenerated] || used[BaseCustomer] || used[BaseSamples] {
		t.Errorf("bases = %+v", o.Bases)
	}
	d1, d2 := checked(t, o, "rt-a01"), checked(t, o, "rt-a02")
	// The book.
	if f := ccFindings(d1, "N-913"); len(f) != 1 || f[0].Line != 13 || f[0].Evidence[0].Value != "to rt-a02" || f[0].Evidence[1].Value != "to rt-a02 now" {
		t.Errorf("N-913 = %+v", f)
	}
	if f := ccFindings(d2, "N-912"); len(f) != 1 || f[0].Line != 18 {
		t.Errorf("N-912 = %+v", f)
	}
	n911 := ccFindings(d2, "N-911")
	if len(n911) != 1 || !strings.Contains(n911[0].At, "!") {
		t.Fatalf("N-911 = %+v", n911)
	}
	if len(d2.Missing) != 1 || d2.Missing[0].From != "パラメータブック" || d2.Missing[0].Key != n911[0].Key || !strings.Contains(d2.Missing[0].Text, "203.0.113.124") {
		t.Errorf("the missing lines = %+v", d2.Missing)
	}
	// The old side.
	if f := ccFindings(d1, "M-405"); len(f) != 1 || f[0].Line != 13 {
		t.Errorf("M-405 = %+v", f)
	}
	if len(ccFindings(d2, "M-403")) != 1 || len(ccFindings(d2, "M-404")) != 1 {
		t.Errorf("M-403/M-404 = %+v", d2.Findings)
	}
	// The configuration the book gives: the NTP line differs; rt-a01 is
	// not generated (its ACL is not there).
	var ntp *Judged
	for _, f := range ccFindings(d2, "N-914") {
		if f.Line == 18 {
			ntp = &f
		}
	}
	if ntp == nil || ntp.Evidence[1].Value != "ntp server 203.0.113.124" || ntp.Evidence[2].Value != "ntp server 203.0.113.200" || !has(lineOf(d2, 18).Findings, ntp.Key) {
		t.Errorf("N-914 = %+v", ccFindings(d2, "N-914"))
	}
	if s := d1.Signals[CatGenerated]; s.Ran || !strings.Contains(s.Why, "V-106") {
		t.Errorf("rt-a01 generated = %+v", s)
	}
	for cat, want := range map[string]string{CatBook: "✕1 ▲1", CatOld: "✕1 ▲1", CatList: "―"} {
		if got := d2.Signals[cat].Mark(); got != want {
			t.Errorf("rt-a02 %s = %s, want %s", cat, got, want)
		}
	}
	// The book is as it was.
	after, err := os.ReadFile(e.Proj.BookPath())
	if err != nil {
		t.Fatal(err)
	}
	info2, _ := os.Stat(e.Proj.BookPath())
	if string(after) != string(before) || !info2.ModTime().Equal(info.ModTime()) {
		t.Error("the book was written")
	}

	// --base none.
	o, err = e.RecheckConfigs(ConfigCheckOptions{BasesGiven: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range o.Items {
		if k := check.Kind(f.RuleID); k == "M" || f.RuleID == "N-911" || f.RuleID == "N-912" || f.RuleID == "N-913" || f.RuleID == "N-914" {
			t.Errorf("a finding of a base: %s", f.RuleID)
		}
	}
	d2 = checked(t, o, "rt-a02")
	if s := d2.Signals[CatBook]; s.Ran || s.Mark() != "―" || !strings.Contains(s.Why, "使わない") {
		t.Errorf("the book with no base = %+v", s)
	}
	if o.Tally.Skipped("N-911")[""] == "" {
		t.Error("N-911 is not told as not run")
	}
	// One base alone.
	o, err = e.RecheckConfigs(ConfigCheckOptions{Bases: []string{"old"}, BasesGiven: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	if d2 = checked(t, o, "rt-a02"); d2.Signals[CatBook].Ran || !d2.Signals[CatOld].Ran {
		t.Errorf("old alone = %+v", d2.Signals)
	}
}

// A new device no old device maps to is not set beside the old side: its
// lines are not "new, not old" (M-404) one by one; the column tells why.
func TestConfigCheckOldAlone(t *testing.T) {
	files := map[string]string{}
	for k, v := range ccFiles(t, nil) {
		if strings.Contains(k, "/rt-") {
			files[k] = v
		}
	}
	files["input/old/rt-a01.txt"] = files["input/new/rt-a01.txt"]
	e := newCase(t, files)
	e.Proj.Config.Checks.Disable = []string{"B-*"}
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	if _, err := e.MakeBook("new", false, at); err != nil {
		t.Fatal(err)
	}
	o, err := e.RecheckConfigs(ConfigCheckOptions{Bases: []string{"old"}, BasesGiven: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	d2 := checked(t, o, "rt-a02")
	for _, id := range []string{"M-403", "M-404", "M-405"} {
		if f := ccFindings(d2, id); len(f) != 0 {
			t.Errorf("rt-a02 %s = %+v", id, f)
		}
	}
	if s := d2.Signals[CatOld]; s.Ran || !strings.Contains(s.Why, "旧機器がありません") {
		t.Errorf("rt-a02 old = %+v", s)
	}
	if s := checked(t, o, "rt-a01").Signals[CatOld]; !s.Ran {
		t.Errorf("rt-a01 old = %+v", s)
	}
}

// The customer's lists are set beside the book made in the head from the
// new configurations (S), with no book of the case.
func TestConfigCheckCustomer(t *testing.T) {
	e := newCase(t, ccFiles(t, map[string]string{
		"input/customer/links_v1.csv": "ホスト名,説明\nrt-a01,to rt-a02 planned\nrt-a02,to rt-a01\n",
		"mappings/links.yaml": `version: 1
file: links*.csv
header_row: 1
rows:
  - table: interfaces
    columns:
      - {to: device, column: ホスト名}
      - {to: name, value: GigabitEthernet0/0}
      - {to: description, column: 説明}
`,
	}))
	o, err := e.RecheckConfigs(ConfigCheckOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	d1, d2 := checked(t, o, "rt-a01"), checked(t, o, "rt-a02")
	if f := ccFindings(d1, "S-503"); len(f) != 1 || f[0].Line != 13 {
		t.Errorf("S-503 = %+v", f)
	}
	if d1.Signals[CatList].Mark() != "✕1" || d2.Signals[CatList].Mark() != "●" {
		t.Errorf("list = %s, %s", d1.Signals[CatList].Mark(), d2.Signals[CatList].Mark())
	}
	if exists(e, e.Proj.Config.Book) || exists(e, "state/list_files.yaml") {
		t.Error("something was written")
	}
}

// Spec 14.35.8: 300 devices of 500 lines each are checked within 20
// seconds (with no base: the import and the values and pairs). As in
// TestBulkTime, a check over the limit on a busy machine is done again
// before it fails. "go test -short" leaves it out.
func TestConfigCheckTime(t *testing.T) {
	if testing.Short() {
		t.Skip("300 devices take a while")
	}
	const limit, work = 20 * time.Second, 50 * time.Second
	e := bulkCase(t, bulkDevices, bulkLines)
	var o *ConfigCheckOutcome
	var err error
	took := timed(func() { o, err = e.RecheckConfigs(ConfigCheckOptions{}, at) })
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Devices) != bulkDevices {
		t.Fatalf("%d devices", len(o.Devices))
	}
	t.Logf("%d devices of %d lines: %v", bulkDevices, bulkLines, took)
	said := []string{took.String()}
	for i := 0; i < bulkTries && tooSlow(took, limit, work); i++ {
		took = timed(func() { _, err = e.RecheckConfigs(ConfigCheckOptions{}, at) })
		if err != nil {
			t.Fatal(err)
		}
		said = append(said, took.String())
	}
	if tooSlow(took, limit, work) {
		t.Errorf("the check took %s; the limit is %v", strings.Join(said, ", "), limit)
	}
}

// A folder of files none of which could be read: no device, the files of
// the case as a whole.
func TestConfigCheckNothingRead(t *testing.T) {
	e := newCase(t, map[string]string{"input/new/a.txt": "", "input/new/b.txt": "just some words\n"})
	o, err := e.RecheckConfigs(ConfigCheckOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Devices) != 0 || len(o.Whole) != 2 || o.Left() != 2 {
		t.Errorf("devices %+v, whole %+v", o.Devices, o.Whole)
	}
	if _, err := newCase(t, nil).RecheckConfigs(ConfigCheckOptions{}, at); err == nil || !strings.Contains(err.Error(), "input/new にファイルがありません") {
		t.Errorf("no file: %v", err)
	}
}

// The rules bundled with the packs (appendix C 4.7) run on the text that
// was written, under N-903 and N-904 with their own IDs, and are among the
// rules of the outcome; checks.disable switches one of them off.
func TestConfigCheckBasicRules(t *testing.T) {
	e := newCase(t, ccFiles(t, nil))
	o, err := e.RecheckConfigs(ConfigCheckOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	a01 := checked(t, o, "rt-a01")
	var http *Judged
	for _, f := range ccFindings(a01, "N-904") {
		if f.CaseRule == "B-111" {
			http = &f
		}
	}
	if http == nil || http.Line != 4 || !has(lineOf(a01, 4).Findings, http.Key) {
		t.Fatalf("B-111 = %+v", ccFindings(a01, "N-904"))
	}
	ids := map[string]bool{}
	for _, r := range o.CaseRules {
		ids[r.ID] = true
	}
	if !ids["B-111"] || !o.Tally.Ran("B-111") || !o.Tally.Ran("N-903") {
		t.Errorf("the bundled rules are not among the rules: %v", ids)
	}
	for _, d := range o.Devices {
		if !d.Signals[CatRule].Ran {
			t.Errorf("%s: the rules did not look at it", d.Host)
		}
		for _, m := range d.Missing {
			found := false
			for _, f := range d.Findings {
				found = found || f.Key == m.Key
			}
			if !found {
				t.Errorf("%s: a missing line without its finding: %+v", d.Host, m)
			}
		}
	}
	e.Proj.Config.Checks.Disable = []string{"B-111"}
	if o, err = e.RecheckConfigs(ConfigCheckOptions{}, at); err != nil {
		t.Fatal(err)
	}
	for _, f := range o.Items {
		if f.CaseRule == "B-111" {
			t.Errorf("B-111 was switched off: %s", f.Message)
		}
	}
}

// With the parts of the other steps: the samples (N-906) and the report
// that is written.
func TestConfigCheckSamplesAndReport(t *testing.T) {
	e := newCase(t, ccFiles(t, map[string]string{
		"samples/cisco_ios.txt": "hostname {{*}}\nip ssh version 2\n!\nline vty 0 4\n exec-timeout {{**}}\n",
	}))
	e.Proj.Config.Checks.Disable = []string{"B-*"}
	o, err := e.ConfigCheck(ConfigCheckOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	var b BaseState
	for _, x := range o.Bases {
		if x.Name == BaseSamples {
			b = x
		}
	}
	if !b.Used {
		t.Fatalf("the samples are not used: %+v", b)
	}
	a01, a02 := checked(t, o, "rt-a01"), checked(t, o, "rt-a02")
	if n := ccFindings(a01, "N-906"); len(n) != 1 || !strings.Contains(n[0].Message, "ip ssh version 2") {
		t.Errorf("N-906 = %+v", n)
	}
	if a01.Signals[CatSample].Mark() != "▲1" || a02.Signals[CatSample].Mark() != "●" {
		t.Errorf("samples = %s, %s", a01.Signals[CatSample].Mark(), a02.Signals[CatSample].Mark())
	}
	found := false
	for _, m := range a01.Missing {
		found = found || strings.HasPrefix(m.From, "見本")
	}
	if !found {
		t.Errorf("the missing lines = %+v", a01.Missing)
	}
	// The NEC devices have no sample.
	if s := checked(t, o, "ix-a01").Signals[CatSample]; s.Ran || s.Why == "" {
		t.Errorf("ix-a01 sample = %+v", s)
	}
	if o.Report.XLSX == "" || !exists(e, o.Report.XLSX) || !exists(e, o.Report.HTML) {
		t.Errorf("the report = %+v", o.Report)
	}
	html := read(t, e, o.Report.HTML)
	for _, want := range []string{"rt-a01", "不合格"} {
		if !strings.Contains(html, want) {
			t.Errorf("the HTML lacks %q", want)
		}
	}
}
