package ops

import (
	"os"
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/project"
)

// The old side needs no book (spec 14.36.3): an old device and a new one of
// the same host name are a pair, and no M-407 is told for the old devices
// that are no pair; they are told in a note.
func TestConfigCheckOldWithoutBook(t *testing.T) {
	files := map[string]string{}
	for k, v := range ccFiles(t, nil) {
		if strings.Contains(k, "/rt-") {
			files[k] = v
		}
	}
	files["input/old/rt-a01.txt"] = strings.Replace(files["input/new/rt-a01.txt"], " description to rt-a02", " description to rt-a02 before", 1)
	files["input/old/rt-z09.txt"] = strings.Replace(files["input/new/rt-a02.txt"], "hostname rt-a02", "hostname rt-z09", 1)
	e := newCase(t, files)
	e.Proj.Config.Checks.Disable = []string{"B-*"}
	for _, b := range e.ConfigCheckBases() {
		if b.Name == BaseOld && !b.Usable {
			t.Fatalf("the old base needs a book: %+v", b)
		}
	}
	o, err := e.RecheckConfigs(ConfigCheckOptions{Bases: []string{"old"}, BasesGiven: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.OldPairs) != 1 || o.OldPairs[0] != (OldPair{New: "rt-a01", Old: "rt-a01", How: PairSame}) {
		t.Errorf("pairs = %+v", o.OldPairs)
	}
	if strings.Join(o.NewAlone, ",") != "rt-a02" || strings.Join(o.OldAlone, ",") != "rt-z09" {
		t.Errorf("alone: new %v old %v", o.NewAlone, o.OldAlone)
	}
	d1 := checked(t, o, "rt-a01")
	if f := ccFindings(d1, "M-405"); len(f) != 1 || f[0].Line != 13 {
		t.Errorf("M-405 = %+v", f)
	}
	for _, f := range o.Items {
		if f.RuleID == "M-407" || f.RuleID == "M-406" {
			t.Errorf("a finding of the mapping: %+v", f)
		}
	}
	if !strings.Contains(strings.Join(o.Notes, "\n"), "組にならなかった旧機器（rt-z09）") {
		t.Errorf("notes = %v", o.Notes)
	}

	// A pair chosen on the screen sets the old device of another name.
	if err := e.Proj.SaveCcPairs([]project.CcPair{{New: "rt-a02", Old: "rt-z09"}}); err != nil {
		t.Fatal(err)
	}
	o, err = e.RecheckConfigs(ConfigCheckOptions{Bases: []string{"old"}, BasesGiven: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.OldPairs) != 2 || o.OldPairs[1] != (OldPair{New: "rt-a02", Old: "rt-z09", How: PairPicked}) || len(o.NewAlone) != 0 || len(o.OldAlone) != 0 {
		t.Errorf("pairs = %+v alone %v %v", o.OldPairs, o.NewAlone, o.OldAlone)
	}
	d2 := checked(t, o, "rt-a02")
	if s := d2.Signals[CatOld]; !s.Ran {
		t.Errorf("rt-a02 old = %+v", s)
	}
	// The host name differs and nothing else: the device row differs at
	// most; the interfaces are set beside those of the same name.
	for _, f := range ccFindings(d2, "M-403") {
		t.Errorf("rt-a02 M-403 = %+v", f)
	}
}

// 新旧対照表 wins over the same host name: an old device it sends elsewhere
// is no pair of the new device of its name.
func TestConfigCheckOldMapping(t *testing.T) {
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
	// The import wrote the new host names it found in input/new; a pair
	// chosen on the screen does not undo what 新旧対照表 says.
	if err := e.Proj.SaveCcPairs([]project.CcPair{{New: "rt-a01", Old: "rt-a02"}}); err != nil {
		t.Fatal(err)
	}
	o, err := e.RecheckConfigs(ConfigCheckOptions{Bases: []string{"old"}, BasesGiven: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	want := []OldPair{{New: "rt-a01", Old: "rt-a01", How: PairMapping}, {New: "rt-a02", Old: "rt-a02", How: PairMapping}}
	if len(o.OldPairs) != 2 || o.OldPairs[0] != want[0] || o.OldPairs[1] != want[1] {
		t.Errorf("pairs with the mapping = %+v", o.OldPairs)
	}
}

// An Excel file in input/new is told, not a file that could not be read
// (spec 14.36.2).
func TestConfigCheckExcelInNew(t *testing.T) {
	e := newCase(t, ccFiles(t, map[string]string{"input/new/configs.xlsx": "PK not really"}))
	e.Proj.Config.Checks.Disable = []string{"B-*"}
	o, err := e.RecheckConfigs(ConfigCheckOptions{BasesGiven: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	if n := countN902(o.Whole); n != 0 {
		t.Errorf("N-902 = %d", n)
	}
	if !strings.Contains(strings.Join(o.Notes, "\n"), "Excel のファイル（configs.xlsx）は、チェックでは読みません") {
		t.Errorf("notes = %v", o.Notes)
	}
}

// An Excel file of input/new whose columns were read is told as read while
// it is as it was: no "Excel のファイルです" for the import, no note for the
// check (spec 14.36.2). Changed, it is told again.
func TestExcelReadInNew(t *testing.T) {
	e := newCase(t, map[string]string{})
	if err := os.MkdirAll(e.Proj.Path("input/new"), 0o755); err != nil {
		t.Fatal(err)
	}
	xl := excelOf(t, e.Proj.Path("input/new"), "sites.xlsx", map[string][][]string{"設定": siteRows}, []string{"設定"})
	src, err := e.Import("new", "")
	if err != nil {
		t.Fatal(err)
	}
	if f := fileOf(src, "input/new/sites.xlsx"); f == nil || f.Err == "" || f.Left != "" {
		t.Fatalf("before = %+v", f)
	}
	if _, err := e.AddExcelColumns("new", xl, "設定", 2, []int{2}, false, at); err != nil {
		t.Fatal(err)
	}
	if _, err := e.AddExcelColumns("new", xl, "設定", 2, []int{3}, false, at); err != nil {
		t.Fatal(err)
	}
	if cols, ok := e.ExcelDone("input/new/sites.xlsx", nil); !ok || cols != "B,C" {
		t.Errorf("done = %q %v", cols, ok)
	}
	src, err = e.Import("new", "")
	if err != nil {
		t.Fatal(err)
	}
	if f := fileOf(src, "input/new/sites.xlsx"); f == nil || f.Err != "" || !strings.Contains(f.Left, "B,C 列") {
		t.Errorf("after = %+v", f)
	}
	o, err := e.RecheckConfigs(ConfigCheckOptions{BasesGiven: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(o.Notes, "\n"), "sites.xlsx") {
		t.Errorf("notes = %v", o.Notes)
	}
	for _, f := range o.Whole {
		if f.RuleID == "N-902" && strings.Contains(f.At, "sites.xlsx") {
			t.Errorf("N-902 for the Excel file: %+v", f)
		}
	}
	// The Excel file is written again: it is told again.
	excelOf(t, e.Proj.Path("input/new"), "sites.xlsx", map[string][][]string{"設定": append(siteRows, []string{"", "!"})}, []string{"設定"})
	if _, ok := e.ExcelDone("input/new/sites.xlsx", nil); ok {
		t.Error("a changed file is still told as read")
	}
	// An Excel file outside the case is not kept.
	out := excelOf(t, t.TempDir(), "other.xlsx", map[string][][]string{"設定": siteRows}, []string{"設定"})
	if _, err := e.AddExcelColumns("new", out, "設定", 2, []int{2}, true, at); err != nil {
		t.Fatal(err)
	}
	list, _ := e.Proj.ExcelReads()
	for _, x := range list {
		if strings.Contains(x.File, "other") {
			t.Errorf("kept %+v", x)
		}
	}
}

func fileOf(src *Source, path string) *File {
	for _, f := range src.Files {
		if f.Path == path {
			return f
		}
	}
	return nil
}

// The table of the pairs is told before a check (spec 14.40.3): no pair
// first with the old devices of a like name offered, and a new device set
// beside none is no pair of the old device of its name either.
func TestConfigCheckPairTable(t *testing.T) {
	files := map[string]string{}
	for k, v := range ccFiles(t, nil) {
		if strings.Contains(k, "/rt-") {
			files[k] = v
		}
	}
	files["input/old/rt-a01.txt"] = files["input/new/rt-a01.txt"]
	files["input/old/rt-a92.txt"] = strings.Replace(files["input/new/rt-a02.txt"], "hostname rt-a02", "hostname rt-a92", 1)
	files["input/old/sw-q77.txt"] = strings.Replace(files["input/new/rt-a02.txt"], "hostname rt-a02", "hostname sw-q77", 1)
	e := newCase(t, files)
	pt, err := e.ConfigCheckPairs()
	if err != nil || pt == nil {
		t.Fatal(pt, err)
	}
	if len(pt.Rows) != 2 || pt.Rows[0].New != "rt-a02" || pt.Rows[0].How != "" || strings.Join(pt.Rows[0].Hints, ",") != "rt-a92" ||
		pt.Rows[1].New != "rt-a01" || pt.Rows[1].How != PairSame || pt.Rows[1].Old != "rt-a01" {
		t.Fatalf("rows = %+v", pt.Rows)
	}
	if strings.Join(pt.Old, ",") != "rt-a01,rt-a92,sw-q77" || strings.Join(pt.OldAlone, ",") != "rt-a92,sw-q77" {
		t.Errorf("old %v alone %v", pt.Old, pt.OldAlone)
	}
	if err := e.Proj.SaveCcPairs([]project.CcPair{{New: "rt-a01", Old: PairNone}, {New: "rt-a02", Old: "rt-a92"}}); err != nil {
		t.Fatal(err)
	}
	pt, err = e.ConfigCheckPairs()
	if err != nil {
		t.Fatal(err)
	}
	if pt.Rows[0].New != "rt-a01" || pt.Rows[0].How != "" || !pt.Rows[0].Refused || len(pt.Rows[0].Hints) != 0 ||
		pt.Rows[1].How != PairPicked || pt.Rows[1].Old != "rt-a92" {
		t.Fatalf("rows = %+v", pt.Rows)
	}
	o, err := e.RecheckConfigs(ConfigCheckOptions{Bases: []string{"old"}, BasesGiven: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.OldPairs) != 1 || o.OldPairs[0].New != "rt-a02" || strings.Join(o.NewAlone, ",") != "rt-a01" {
		t.Errorf("check: pairs %+v alone %v", o.OldPairs, o.NewAlone)
	}
	if got := LikeNames("rt-a02", []string{"sw-q77", "rt-a92", "RT-A02x", "rt-b03"}, 3); strings.Join(got, ",") != "RT-A02x,rt-a92,rt-b03" {
		t.Errorf("like names = %v", got)
	}
}
