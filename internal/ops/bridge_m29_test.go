package ops

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/casefile"
)

// The fixes of the review of 2026-12-01 that the screens and the steps
// share (spec 14.30.2, 14.30.4).

// outFolders lists the folders right under out/.
func outFolders(t *testing.T, e *Env) []string {
	t.Helper()
	entries, err := os.ReadDir(e.Proj.Path("out"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var out []string
	for _, ent := range entries {
		out = append(out, ent.Name())
	}
	return out
}

// B14: a case that is only read gets nothing from an import but its report
// under out/: the book is not made, and nothing goes into state/.
func TestRunImportOfACaseOnlyRead(t *testing.T) {
	e := newCase(t, map[string]string{"input/old/rt-a01.txt": sample(t, "cisco_ios")})
	e.Proj.ReadOnly = true
	o, err := e.RunImport("old", "", at)
	if err != nil {
		t.Fatal(err)
	}
	if !o.NotWritten || o.Book != nil || o.Backup != "" {
		t.Errorf("not written: %v, book %+v, backup %q", o.NotWritten, o.Book, o.Backup)
	}
	if o.Applied == nil || len(o.Source.Files) != 1 || o.Source.Files[0].Result == nil {
		t.Errorf("the proposals are still made for the screen: %+v", o.Source.Files)
	}
	if exists(e, e.Proj.Config.Book) || exists(e, "state") {
		t.Error("the book or state/ was written in a case only read")
	}
	if !exists(e, o.Report.XLSX) {
		t.Error("the report is written under out/")
	}
	// The same case when it may be written.
	e.Proj.ReadOnly = false
	if o, err = e.RunImport("old", "", at.Add(time.Minute)); err != nil || o.NotWritten || o.Book == nil || !exists(e, e.Proj.Config.Book) || !exists(e, "state/log.txt") {
		t.Errorf("a case that may be written: %+v %v", o, err)
	}
}

// A delivery set that is refused leaves no folder under out/, and a step
// that fails after it asked for its folder takes the empty folder away.
func TestNoEmptyOutputFolder(t *testing.T) {
	e := migrated(t)
	later()
	if _, err := e.Generate(GenOptions{}, at); err != nil {
		t.Fatal(err)
	}
	if _, err := e.MakeDelivery(DeliveryOptions{AllowUnverified: true, Version: "1.0"}, at.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	before := outFolders(t, e)
	// The same version again: refused, and nothing is made for it.
	_, err := e.MakeDelivery(DeliveryOptions{AllowUnverified: true, Version: "1.0"}, at.Add(2*time.Minute))
	if err == nil || !strings.Contains(err.Error(), "もう改版履歴にあります") {
		t.Fatalf("err = %v", err)
	}
	if now := outFolders(t, e); !reflect.DeepEqual(now, before) {
		t.Errorf("a set that was refused left a folder: %v → %v", before, now)
	}
	// A change for a device the book does not have: the step fails after
	// its folder was made.
	if _, err := e.Delta(DeltaOptions{Side: "old", Devices: []string{"rt-z99"}}, at.Add(3*time.Minute)); err == nil {
		t.Fatal("a device that is not there")
	}
	if now := outFolders(t, e); !reflect.DeepEqual(now, before) {
		t.Errorf("a step that failed left a folder: %v → %v", before, now)
	}
	// A folder that holds a file of the run is never taken away.
	run := e.outDir(at.Add(4 * time.Minute))
	if !e.outDirFresh(run) {
		t.Fatal("a folder just made is fresh")
	}
	put(t, e, run+"/reports/x.txt", "x")
	if e.dropEmptyOut(run); !exists(e, run+"/reports/x.txt") || e.outDirFresh(run) {
		t.Error("a folder with a file was taken away")
	}
	// Nor a folder this run did not make.
	put(t, e, "out/2020-01-01_000000/.keep", "")
	os.Remove(e.Proj.Path("out/2020-01-01_000000/.keep"))
	if e.dropEmptyOut("out/2020-01-01_000000"); !exists(e, "out/2020-01-01_000000") {
		t.Error("a folder of another run was taken away")
	}
}

// The set tells what was left in the words of the plan, and the file of
// its contents the devices of the generation.
func TestDeliveryTellsWhatIsLeft(t *testing.T) {
	e := migrated(t)
	later()
	if _, err := e.Generate(GenOptions{}, at); err != nil {
		t.Fatal(err)
	}
	p, err := e.PlanDelivery()
	if err != nil || !p.Ready {
		t.Fatalf("%+v %v", p, err)
	}
	if p.Left == "" {
		t.Skip("the sample leaves nothing to look at")
	}
	_, err = e.MakeDelivery(DeliveryOptions{}, at.Add(time.Minute))
	if err == nil || !strings.HasPrefix(err.Error(), p.Left+"が残っています。") {
		t.Errorf("refused with what is left (%s): %v", p.Left, err)
	}
	o, err := e.MakeDelivery(DeliveryOptions{AllowUnverified: true}, at.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if o.Left != p.Left+"が残っています" {
		t.Errorf("left = %q", o.Left)
	}
	text := read(t, e, o.Dir+"/"+deliveryWords["ja"].done)
	if !strings.Contains(text, "残っているもの: "+p.Left) || !strings.Contains(text, "機器: 1 台中、コンフィグ 1 台") {
		t.Errorf("the contents:\n%s", text)
	}
}

// The rows a step could not write are told by the name of their sheet, in
// one order.
func TestUnwrittenText(t *testing.T) {
	if got := UnwrittenText(nil); got != nil {
		t.Errorf("nil: %q", got)
	}
	if got := UnwrittenText(&book.Summary{}); got != nil {
		t.Errorf("nothing left: %q", got)
	}
	got := UnwrittenText(&book.Summary{Unwritten: map[string]int{"ユーザ": 2, "インタフェース": 10}})
	want := []string{"シート「インタフェース」には書いていません（10 行）", "シート「ユーザ」には書いていません（2 行）"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q", got)
	}
	p := &IfProposal{Added: 1, Unwritten: got[:1]}
	if said := p.Said(); !strings.HasSuffix(said, "。"+want[0]) || strings.Contains(said, "state/") {
		t.Errorf("said = %q", said)
	}
}

// A template and a variable rule written over are kept first.
func TestSaveTemplateKeepsACopy(t *testing.T) {
	e := fillCase(t)
	put(t, e, "fill/users.txt", "username admin\n")
	rel, _, err := e.SaveTemplate("fill/users.txt", "", "username oper\n")
	if err != nil || rel != "fill/users.txt" {
		t.Fatalf("%q %v", rel, err)
	}
	copies, _ := filepath.Glob(e.Proj.Path("state/backup/fill_users_*.txt"))
	if len(copies) != 1 {
		t.Fatalf("copies = %v", copies)
	}
	if data, _ := os.ReadFile(copies[0]); string(data) != "username admin\n" {
		t.Errorf("the copy holds what was there: %q", data)
	}
	if read(t, e, rel) != "username oper\n" {
		t.Error("the new text is written")
	}
	// The same text again, and a new template: nothing to keep.
	if _, _, err := e.SaveTemplate(rel, "", "username oper\n"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.SaveTemplate("", "other", "x\n"); err != nil {
		t.Fatal(err)
	}
	if again, _ := filepath.Glob(e.Proj.Path("state/backup/fill_*")); len(again) != 1 {
		t.Errorf("copies = %v", again)
	}
	// A variable rule.
	files, err := e.VarFiles()
	if err != nil || len(files) == 0 || files[0].Rule == nil {
		t.Fatalf("%+v %v", files, err)
	}
	was := read(t, e, files[0].Path)
	if _, err := e.SaveVarRule(files[0].Path, "", files[0].Rule); err != nil {
		t.Fatal(err)
	}
	copies, _ = filepath.Glob(e.Proj.Path("state/backup/vars_*.yaml"))
	if now := read(t, e, files[0].Path); now != was && len(copies) != 1 {
		t.Errorf("the rule changed and no copy was kept: %v", copies)
	}
	for _, c := range copies {
		if data, _ := os.ReadFile(c); string(data) != was {
			t.Errorf("the copy holds what was there:\n%s", data)
		}
	}
}

// D5 (what is left of it): a folder a spreading left behind is taken away
// by the next one; one of right now (another window) stays.
func TestImportCaseClearsWhatWasLeftBehind(t *testing.T) {
	data, err := casefile.Pack(casefile.Manifest{Name: "sample"}, []casefile.File{
		{Path: "project.yaml", Data: []byte("version: 1\nname: sample\n")},
	}, "", at)
	if err != nil {
		t.Fatal(err)
	}
	parent := t.TempDir()
	old := filepath.Join(parent, halfDone+"old")
	fresh := filepath.Join(parent, halfDone+"now")
	other := filepath.Join(parent, "a case")
	for _, d := range []string{old, fresh, other} {
		if err := writeTestFile(filepath.Join(d, "x.txt"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	past := time.Now().Add(-2 * halfDoneAge)
	if err := os.Chtimes(old, past, past); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportCase(data, "", parent); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); err == nil {
		t.Error("the folder left behind is taken away")
	}
	for _, d := range []string{fresh, other, filepath.Join(parent, "sample")} {
		if _, err := os.Stat(d); err != nil {
			t.Errorf("%s stays: %v", filepath.Base(d), err)
		}
	}
}

// What adding files did is told in the words of the screen: no folder of
// the case.
func TestAddedSaid(t *testing.T) {
	a := newAdded("input/old")
	a.Copied = []string{"rt-a01.txt", "rt-a02.txt"}
	a.Backups = []string{"state/backup/input_old_rt-a01_x.txt"}
	a.Same = []string{"rt-a03.txt"}
	said := a.Said()
	for _, want := range []string{"旧コンフィグに 2 ファイルを写しました（rt-a01.txt、rt-a02.txt）", "上書きした 1 ファイルの元は、控えを残しました", "同じ中身のファイルがあるので写していません（1 ファイル: rt-a03.txt）"} {
		if !strings.Contains(said, want) {
			t.Errorf("no %q in:\n%s", want, said)
		}
	}
	if strings.Contains(said, "state/") || strings.Contains(said, "input/") {
		t.Errorf("a folder of the case in:\n%s", said)
	}
}

// A screen hides the secrets of a change of a template whatever the case
// says of its reports.
func TestScreenFillHidesSecrets(t *testing.T) {
	e := fillCase(t)
	put(t, e, "input/customer/sites.csv", "ホスト名,ホスト名 予備,拠点,WAN IP,WAN IP 予備,LAN,状態,管理者の鍵\n"+
		"rt-a01,,site-a,192.0.2.1/30,,198.51.100.1/24,,dummy-new-secret-7\n")
	put(t, e, "vars/sites.yaml", strings.Replace(fillSitesRule, "  - {name: lan, column: LAN}\n", "  - {name: lan, column: LAN}\n  - {name: admin_secret, column: 管理者の鍵}\n", 1))
	put(t, e, "fill/users.txt", "{{#sync username}}\nusername admin privilege 15 secret 0 {{admin_secret}}\n{{/sync}}\n")
	put(t, e, "input/old/rt-a01.txt", strings.Replace(fillNow, "hostname rt-a01\n", "hostname rt-a01\nusername admin privilege 15 secret 0 dummy-old-secret-7\n", 1))
	e.Proj.Config.Secrets.MaskInReports = false
	o, err := e.Fill(FillOptions{Template: "users", Diff: "old"}, at)
	if err != nil {
		t.Fatal(err)
	}
	d := o.Devices[0]
	if !d.Made || !strings.Contains(d.Text, "dummy-new-secret-7") {
		t.Fatalf("the file holds the value: %+v", d)
	}
	if got := e.ScreenFill(d, d.Text); strings.Contains(got, "dummy-new-secret-7") || !strings.Contains(got, masked) {
		t.Errorf("the text on a screen: %q", got)
	}
	if got := e.ShownFill(d, d.Text); !strings.Contains(got, "dummy-new-secret-7") {
		t.Errorf("the report of a case that does not mask: %q", got)
	}
	if len(d.Removed) == 0 {
		t.Fatal("the line of now is taken out")
	}
	if got := e.ScreenFill(d, d.Removed[0].Text); strings.Contains(got, "dummy-old-secret-7") {
		t.Errorf("a line of now on a screen: %q", got)
	}
}

// The packs are named to the checks in one order.
func TestPackIDsInOneOrder(t *testing.T) {
	e := newCase(t, nil)
	e.PackIDs = []string{"nec_qx", "cisco_ios", "nec_ix"}
	if got := e.packIDs(); !reflect.DeepEqual(got, []string{"cisco_ios", "nec_ix", "nec_qx"}) {
		t.Errorf("got %v", got)
	}
	if e.PackIDs[0] != "nec_qx" {
		t.Error("the list of the case is not sorted in place")
	}
}
