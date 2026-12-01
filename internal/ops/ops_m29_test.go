package ops

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/model"
)

// The fixes of the review of 2026-12-01 to the changes, the templates and
// the files a person adds (spec 14.30.1, 14.30.2, 14.30.4).

func useFile(t *testing.T, e *Env, source, device, file string) {
	t.Helper()
	chosen, err := e.Proj.Sources()
	if err != nil {
		t.Fatal(err)
	}
	chosen.SetUse(source, device, file)
	if err := e.Proj.SaveSources(chosen); err != nil {
		t.Fatal(err)
	}
}

// B15: of two files with the same host name, the change is made against
// the one a person chose at the import, not against the first by name;
// until one is chosen, none is taken.
func TestFillUsesTheFileChosen(t *testing.T) {
	e := fillCase(t)
	put(t, e, "fill/change.txt", strings.ReplaceAll(fillTemplate, "hostname {{devices.hostname}}\n", ""))
	// An older copy of the same device, first by name.
	put(t, e, "input/old/a-older.txt", strings.Replace(fillNow, "ip route 0.0.0.0", "ip route 198.51.100.200 255.255.255.255 192.0.2.2\nip route 0.0.0.0", 1))

	o, err := e.Fill(FillOptions{Template: "change", Diff: "old", Devices: []string{"rt-a01"}}, at)
	if err != nil {
		t.Fatal(err)
	}
	if d := o.Devices[0]; d.Made || !strings.Contains(d.Why, "この機器のファイルがありません") {
		t.Errorf("not chosen yet: made %v, %s", d.Made, d.Why)
	}
	if notes := strings.Join(o.Notes, "\n"); strings.Count(notes, "どれを使うか選んでください") != 2 {
		t.Errorf("both files are told: %s", notes)
	}

	useFile(t, e, "old", "rt-a01", "input/old/rt-a01.txt")
	if o, err = e.Fill(FillOptions{Template: "change", Diff: "old", Devices: []string{"rt-a01"}}, at); err != nil {
		t.Fatal(err)
	}
	d := o.Devices[0]
	if !d.Made || !strings.Contains(d.Text, "no ip route 0.0.0.0 0.0.0.0 192.0.2.2\n") || strings.Contains(d.Text, "198.51.100.200") {
		t.Errorf("the file chosen is the configuration now: made %v, %s\n%s", d.Made, d.Why, d.Text)
	}
	if notes := strings.Join(o.Notes, "\n"); !strings.Contains(notes, "input/old/a-older.txt: ホスト名 rt-a01 は、取り込みで選んだ input/old/rt-a01.txt を使います") {
		t.Errorf("the file left out is told: %s", notes)
	}
	files, failed, _, err := e.treeSide("old", at, nil)
	if err != nil || len(failed) != 0 || len(files) != 1 || files[0].Path != "input/old/rt-a01.txt" {
		t.Errorf("the side: %v, failed %v, %v", files, failed, err)
	}
}

// D10: two devices whose files would have the same name: the second is not
// made, and says why.
func TestFillNamesThatCollide(t *testing.T) {
	e := fillCase(t)
	put(t, e, "input/customer/sites.csv", "ホスト名,ホスト名 予備,拠点,WAN IP,WAN IP 予備,LAN,状態\n"+
		"rt-x.1,,site-a,192.0.2.1/30,,198.51.100.1/24,\n"+
		"rt-x_1,,site-b,192.0.2.5/30,,198.51.100.65/26,\n")
	o, err := e.Fill(FillOptions{Template: "plain"}, at)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Devices) != 2 || !o.Devices[0].Made || o.Devices[1].Made || !strings.Contains(o.Devices[1].Why, "rt-x_1.txt が、機器 rt-x.1 と重なります") {
		t.Fatalf("%+v / %+v", o.Devices[0], o.Devices[1])
	}
	if got := read(t, e, o.Devices[0].File); !strings.Contains(got, "192.0.2.1") {
		t.Errorf("the file of the first device is its own: %s", got)
	}
	if o.NotMade() != 1 {
		t.Errorf("not made = %d", o.NotMade())
	}
}

// D10: host names that differ only in case are one device; the tool does
// not pick one of the two configurations now.
func TestFillTwoConfigurationsNow(t *testing.T) {
	e := fillCase(t)
	put(t, e, "fill/change.txt", strings.ReplaceAll(fillTemplate, "hostname {{devices.hostname}}\n", ""))
	put(t, e, "input/old/upper.txt", strings.Replace(fillNow, "hostname rt-a01", "hostname RT-A01", 1))
	o, err := e.Fill(FillOptions{Template: "change", Diff: "old", Devices: []string{"rt-a01"}}, at)
	if err != nil {
		t.Fatal(err)
	}
	if d := o.Devices[0]; d.Made || !strings.Contains(d.Why, "今のコンフィグが 2 つあります") || !strings.Contains(d.Why, "input/old/upper.txt") {
		t.Errorf("made %v: %s", d.Made, d.Why)
	}
}

// A6: the sheet of the differences of the report hides the secrets as the
// sheet of the values does: those of the template and those of the
// configuration now.
func TestFillReportHidesSecrets(t *testing.T) {
	e := fillCase(t)
	put(t, e, "input/customer/sites.csv", "ホスト名,ホスト名 予備,拠点,WAN IP,WAN IP 予備,LAN,状態,管理者の鍵\n"+
		"rt-a01,,site-a,192.0.2.1/30,,198.51.100.1/24,,dummy-new-secret-7\n")
	put(t, e, "vars/sites.yaml", strings.Replace(fillSitesRule, "  - {name: lan, column: LAN}\n", "  - {name: lan, column: LAN}\n  - {name: admin_secret, column: 管理者の鍵}\n", 1))
	put(t, e, "fill/users.txt", "{{#sync username}}\nusername admin privilege 15 secret 0 {{admin_secret}}\n{{/sync}}\n")
	put(t, e, "input/old/rt-a01.txt", strings.Replace(fillNow, "hostname rt-a01\n", "hostname rt-a01\nusername admin privilege 15 secret 0 dummy-old-secret-7\nusername oper privilege 1 secret 0 dummy-oper-secret-7\n", 1))
	o, err := e.Fill(FillOptions{Template: "users", Diff: "old"}, at)
	if err != nil {
		t.Fatal(err)
	}
	if !o.Devices[0].Made || !strings.Contains(o.Devices[0].Text, "dummy-new-secret-7") {
		t.Fatalf("the file holds the value: %+v", o.Devices[0])
	}
	cells := func() string {
		var sb strings.Builder
		for _, s := range e.fillDoc(o, at).Sheets {
			if s.Name != "差" {
				continue
			}
			for _, r := range s.Rows {
				sb.WriteString(strings.Join(r, "\t") + "\n")
			}
		}
		return sb.String()
	}
	shown := cells()
	if shown == "" || !strings.Contains(shown, masked) {
		t.Fatalf("the differences: %q", shown)
	}
	for _, secret := range []string{"dummy-new-secret-7", "dummy-old-secret-7", "dummy-oper-secret-7"} {
		if strings.Contains(shown, secret) {
			t.Errorf("%s is shown:\n%s", secret, shown)
		}
	}
	// The files of the report too.
	for _, f := range []string{o.Report.XLSX, o.Report.HTML} {
		if f == "" {
			continue
		}
		data, err := os.ReadFile(e.Proj.Path(f))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "dummy-new-secret-7") || strings.Contains(string(data), "dummy-old-secret-7") {
			t.Errorf("%s holds a secret", f)
		}
	}
	// Without masking they are shown: the test looks at the right cells.
	e.Proj.Config.Secrets.MaskInReports = false
	if plain := cells(); !strings.Contains(plain, "dummy-new-secret-7") {
		t.Errorf("without masking: %q", plain)
	}
}

// D10: a change that cannot be written in the encoding of the output is not
// made (never written in another one), and two configurations now for one
// device are not picked from.
func TestDeltaNotMade(t *testing.T) {
	e, texts := deltaCase(t)
	for _, h := range []string{"rt-g01", "ix-g01", "sw-q11"} {
		nowFile(t, e, "input/logs/"+h+".txt", texts[h])
	}
	// The same device twice, the names differing in case only.
	nowFile(t, e, "input/logs/ix-upper.txt", texts["ix-g01"], [2]string{"hostname ix-g01", "hostname IX-G01"})
	// A character Shift_JIS does not have, in a description of the book.
	sc := e.Schema.Table("interfaces")
	setCell(t, e, sc.Title.JA, "IF 名", "GigabitEthernet0/1", sc.Column("description").Title.JA, "sample \U00020BB7 lan")
	e2, err := Open(e.Proj.Dir)
	if err != nil {
		t.Fatal(err)
	}
	e2.Proj.Config.Output.Encoding = "shift_jis"
	o, err := e2.Delta(DeltaOptions{Side: "logs"}, at)
	if err != nil {
		t.Fatal(err)
	}
	rt := deltaOf(t, o, "rt-g01")
	if rt.Made || rt.File != "" || !strings.Contains(rt.Why, "Shift_JIS で書けません") {
		t.Errorf("rt-g01: made %v, file %q, %s", rt.Made, rt.File, rt.Why)
	}
	if o.Dir != "" {
		if _, err := os.Stat(e.Proj.Path(o.Dir + "/rt-g01.txt")); err == nil {
			t.Error("the change of rt-g01 was written in another encoding")
		}
	}
	ix := deltaOf(t, o, "ix-g01")
	if ix.Made || !strings.Contains(ix.Why, "今のコンフィグが 2 つあります") {
		t.Errorf("ix-g01: made %v, %s", ix.Made, ix.Why)
	}
	if o.NotMade() != 2 {
		t.Errorf("not made = %d", o.NotMade())
	}
}

// D11: a header that would make a file input/ does not read, or a name
// Windows keeps, gets "_" in front.
func TestExcelColumnNamesThatAreRead(t *testing.T) {
	cols := []ExcelColumn{{Header: ".hidden", Letter: "A"}, {Header: "~$draft", Letter: "B"}, {Header: "CON", Letter: "C"}, {Header: "nul.old", Letter: "D"}, {Header: "rt-a01", Letter: "E"}, {Header: "console", Letter: "F"}}
	names("設定", cols)
	want := []string{"_.hidden.txt", "_~$draft.txt", "_CON.txt", "_nul.old.txt", "rt-a01.txt", "console.txt"}
	for i, c := range cols {
		if c.Name != want[i] {
			t.Errorf("%q: %q, want %q", c.Header, c.Name, want[i])
		}
	}
}

// D11: two files written over in the same second each keep their copy.
func TestAddInputsKeepsEveryCopy(t *testing.T) {
	e := newCase(t, nil)
	src := filepath.Join(t.TempDir(), "rt-a01.txt")
	var copies []string
	for _, text := range []string{"first\n", "second\n", "third\n"} {
		if err := writeTestFile(src, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := e.AddInputs("old", []string{src}, true, at)
		if err != nil {
			t.Fatal(err)
		}
		copies = append(copies, got.Backups...)
	}
	if len(copies) != 2 || copies[0] == copies[1] {
		t.Fatalf("copies = %v", copies)
	}
	if read(t, e, copies[0]) != "first\n" || read(t, e, copies[1]) != "second\n" {
		t.Errorf("the copies hold %q and %q", read(t, e, copies[0]), read(t, e, copies[1]))
	}
}

// D11: a mapping written over is kept in state/backup first.
func TestSaveMappingKeepsACopy(t *testing.T) {
	e := listCase(t)
	files, _, err := e.MappingFiles()
	if err != nil || len(files) != 1 || files[0].Rule == nil {
		t.Fatalf("%+v %v", files, err)
	}
	rel, err := e.SaveMapping(files[0].Path, files[0].Rule)
	if err != nil || rel != "mappings/sites.yaml" {
		t.Fatalf("%s %v", rel, err)
	}
	copies, _ := filepath.Glob(e.Proj.Path("state/backup/mappings_sites_*.yaml"))
	if len(copies) != 1 {
		t.Fatalf("copies = %v", copies)
	}
	if data, _ := os.ReadFile(copies[0]); string(data) != sitesMap {
		t.Errorf("the copy holds what was there:\n%s", data)
	}
	// The same content again: nothing to keep.
	if _, err := e.SaveMapping(rel, files[0].Rule); err != nil {
		t.Fatal(err)
	}
	if again, _ := filepath.Glob(e.Proj.Path("state/backup/mappings_sites_*.yaml")); len(again) != 1 {
		t.Errorf("copies after the same content = %v", again)
	}
}

// The file that tells what a delivery set holds is read by the customer:
// no folder of the case, the words of the customer; and findings whose
// number is not known or zero are not told as "0 errors, 0 warnings".
func TestDeliveryContents(t *testing.T) {
	e := migrated(t)
	later()
	if _, err := e.Generate(GenOptions{}, at); err != nil {
		t.Fatal(err)
	}
	p, err := e.PlanDelivery()
	if err != nil || !p.Ready {
		t.Fatalf("%+v %v", p, err)
	}
	o, err := e.MakeDelivery(DeliveryOptions{AllowUnverified: true, Mask: true}, at.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	text := read(t, e, o.Dir+"/"+deliveryWords["ja"].done)
	for _, want := range []string{"作成日時: ", "コンフィグを生成した日時: ", "機器: 1 台中、コンフィグ 1 台", "パスワードなどの値: 表では *** で伏せています。コンフィグには入っています"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in:\n%s", want, text)
		}
	}
	for _, not := range []string{"out/", "もとにした生成", "作った日時", "エラー 0・警告 0"} {
		if strings.Contains(text, not) {
			t.Errorf("%q in:\n%s", not, text)
		}
	}
	// A generation marked as not verified with no numbers to tell.
	if p.Errors+p.Warnings == 0 {
		if err := writeTestFile(e.Proj.Path(p.Generation+"/UNVERIFIED.txt"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_, err = e.MakeDelivery(DeliveryOptions{}, at.Add(2*time.Minute))
	if err == nil || !strings.Contains(err.Error(), "未承認") || strings.Contains(err.Error(), "エラー 0・警告 0") {
		t.Errorf("left: %v", err)
	}
	if p.Errors+p.Warnings > 0 && !strings.Contains(err.Error(), "エラー ") {
		t.Errorf("the numbers that are known are told: %v", err)
	}
}

// Findings approved together: what was left out says which check and which
// device.
func TestApproveFindingsSaysWhich(t *testing.T) {
	e := newCase(t, nil)
	mk := func(rule, sev, dev string) Judged {
		return Judged{Finding: check.New(rule, sev, dev, model.Ref{Table: "interfaces", Key: dev}, "見本")}
	}
	items := []Judged{mk("G-601", check.Error, "rt-a03"), mk("V-202", check.Info, "rt-a04")}
	_, left, err := e.ApproveFindings(items, []string{items[0].Key, items[1].Key}, "", "", at)
	if err != nil || len(left) != 2 {
		t.Fatalf("%v %v", left, err)
	}
	if !strings.HasPrefix(left[0], "G-601（rt-a03）: ") || !strings.HasPrefix(left[1], "V-202（rt-a04）: ") {
		t.Errorf("left = %q", left)
	}
}

// An approval by the ID of a finding that is not found tells the results
// that could not be looked into (the finding may be there).
func TestApproveNotFoundTellsWhatWasNotLookedAt(t *testing.T) {
	e := genCase(t, map[string]string{"input/new/rt-a01.txt": sample(t, "cisco_ios")})
	_, err := e.Approve(ApproveRequest{Finding: "0123456789abcdef"}, at)
	if err == nil || !strings.Contains(err.Error(), "指摘 ID 0123456789abcdef の指摘は、今の結果にありません") {
		t.Fatalf("%v", err)
	}
	// No logs in this case: the checks of the logs could not run.
	if !strings.Contains(err.Error(), "確かめられなかった結果があります") || !strings.Contains(err.Error(), "検証機のログ: ") {
		t.Errorf("what could not be looked at: %v", err)
	}
}

// A fault of an extra configuration is told in the words of the tool first;
// the words of the template engine come after.
func TestSaveExtraFaultInJapaneseFirst(t *testing.T) {
	e := newCase(t, nil)
	_, err := e.SaveExtra("_all.j2", "line one\n{{ device.hostname\n", at)
	if err == nil {
		t.Fatal("a fault")
	}
	msg := err.Error()
	if !strings.HasPrefix(msg, "2 行目の書き方に誤りがあるので、保存していません。") || !strings.Contains(msg, "（原文: ") {
		t.Errorf("%s", msg)
	}
}
