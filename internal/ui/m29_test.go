package ui

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/project"
)

// The fixes of the review of 2026-12-01 to what the screens are given (spec
// 14.30).

// filesUnder lists the files under dir, as paths from it written with "/".
func filesUnder(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// B14: in a case that is only read, the import shows the proposals and
// writes nothing but its report: no book, no state.
func TestImportOfACaseOnlyRead(t *testing.T) {
	s, dir := newSession(t, map[string]string{"input/old/rt-a01.txt": sample(t, "cisco_ios")})
	writeTestFile(filepath.Join(dir, project.ToolFile), []byte("version: 9.0.0\n"), 0o644)
	if _, err := s.Open(dir); err != nil {
		t.Fatal(err)
	}
	before := filesUnder(t, dir)
	v, err := s.Import("old")
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Files) != 1 || !v.Files[0].Imported {
		t.Errorf("the file is read: %+v", v.Files)
	}
	if len(v.Messages) != 1 || !strings.Contains(v.Messages[0], "読むだけの案件なので、パラメータブックには書いていません") {
		t.Errorf("messages = %q", v.Messages)
	}
	for _, f := range filesUnder(t, dir) {
		known := strings.HasPrefix(f, "out/")
		for _, b := range before {
			known = known || b == f
		}
		if !known {
			t.Errorf("a case only read got the file %s", f)
		}
	}
	if exists(filepath.Join(dir, "parameters.xlsx")) {
		t.Error("the book is not made")
	}
	if !exists(filepath.Join(dir, filepath.FromSlash(v.Report.XLSX))) {
		t.Error("the report is written under out/")
	}
	// The page that opens a folder does not make it either.
	if _, err := s.Path("templates"); err == nil || exists(filepath.Join(dir, "templates")) {
		t.Errorf("a folder is not made in a case only read: %v", err)
	}
	// The same case, written by this version: the book is made.
	writeTestFile(filepath.Join(dir, project.ToolFile), []byte("version: 1.2.3\n"), 0o644)
	if _, err := s.Open(dir); err != nil {
		t.Fatal(err)
	}
	if v, err = s.Import("old"); err != nil || !exists(filepath.Join(dir, "parameters.xlsx")) || strings.Contains(strings.Join(v.Messages, ""), "読むだけ") {
		t.Errorf("a case that may be written gets its book: %v %q", err, v.Messages)
	}
}

// D2: a folder that is no case gets nothing when a person tries to open it,
// with the mark of a case in use turned on.
func TestOpeningNoCaseMakesNothing(t *testing.T) {
	lockCases = true
	defer func() { lockCases = false }()
	s := New("1.2.3", "")
	dir := t.TempDir()
	if _, err := s.Open(dir); err == nil || !strings.Contains(err.Error(), "案件フォルダではありません") {
		t.Fatalf("err = %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("something was made in a folder that is no case: %v", entries)
	}
	// The case that was open stays open and held.
	s2, caseDir := newSession(t, nil)
	if _, err := s2.Open(dir); err == nil {
		t.Fatal("no case")
	}
	if st := s2.State(); st.Case == nil || st.Case.Dir != caseDir {
		t.Errorf("the open case stays: %+v", st.Case)
	}
	s2.Close()
}

// D3: two windows keep their settings in one file. What one of them wrote
// stays when the other writes something else.
func TestSettingsOfTwoWindows(t *testing.T) {
	file := filepath.Join(t.TempDir(), "settings", "settings.json")
	a, b := New("1.2.3", file), New("1.2.3", file)
	place := t.TempDir()
	caseA, caseB := filepath.Join(t.TempDir(), "site-a"), filepath.Join(t.TempDir(), "site-b")

	if _, err := a.SetPlace(place); err != nil {
		t.Fatal(err)
	}
	a.EditPref("devices", GridPref{Hidden: []string{"note"}})
	if _, err := a.Create(caseA, "", "new"); err != nil {
		t.Fatal(err)
	}
	// The other window knows nothing of all that, and writes its own.
	b.EditPref("interfaces", GridPref{Widths: map[string]int{"name": 200}})
	if _, err := b.Create(caseB, "", "new"); err != nil {
		t.Fatal(err)
	}
	b.SetZoom(120)
	b.setName("sample-user")

	var got settingsFile
	data, err := os.ReadFile(file)
	if err != nil || json.Unmarshal(data, &got) != nil {
		t.Fatalf("settings: %s %v", data, err)
	}
	if got.Place != place || got.Name != "sample-user" || got.Zoom != 120 {
		t.Errorf("place %q, name %q, zoom %d", got.Place, got.Name, got.Zoom)
	}
	if len(got.Grid) != 2 || len(got.Grid["devices"].Hidden) != 1 || got.Grid["interfaces"].Widths["name"] != 200 {
		t.Errorf("grid = %+v", got.Grid)
	}
	if len(got.Recent) != 2 || got.Recent[0].Dir != caseB || got.Recent[1].Dir != caseA {
		t.Errorf("recent = %+v", got.Recent)
	}
	// The window that wrote last has what the other one wrote, but its
	// zoom is its own; the first one takes the rest in with its next change.
	if b.place != place || len(b.grid) != 2 {
		t.Errorf("the second window: place %q, grid %+v", b.place, b.grid)
	}
	if a.SetZoom(100); a.name != "sample-user" || len(a.recent) != 2 {
		t.Errorf("the first window after its next change: name %q, recent %+v", a.name, a.recent)
	}
	// Taking a case off the list does not bring back what the file lost.
	b.Forget(caseA)
	if st := a.Forget(caseB); len(st.Recent) != 0 {
		t.Errorf("recent = %+v", st.Recent)
	}
	// Nothing of the writing is left beside the file.
	entries, _ := os.ReadDir(filepath.Dir(file))
	if len(entries) != 1 {
		t.Errorf("files beside the settings: %v", entries)
	}
	a.Close()
	b.Close()
}

// D4: a case whose project.yaml cannot be read is listed with the reason,
// and a case a newer version used says so.
func TestCasesThatCannotBeOpened(t *testing.T) {
	s, place, _ := placeSession(t)
	if _, err := s.NewCase("good", "new"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	const conf = "version: 1\nname: x\nkind: new\nbook: parameters.xlsx\n"
	newer := filepath.Join(place, "newer")
	writeTestFile(filepath.Join(newer, "project.yaml"), []byte(conf+"future_setting: 1\n"), 0o644)
	writeTestFile(filepath.Join(newer, project.ToolFile), []byte("version: 9.0.0\n"), 0o644)
	typo := filepath.Join(place, "typo")
	writeTestFile(filepath.Join(typo, "project.yaml"), []byte(conf+"bok: x.xlsx\n"), 0o644)
	broken := filepath.Join(place, "broken")
	writeTestFile(filepath.Join(broken, "project.yaml"), []byte("version: [1\n"), 0o644)
	writeTestFile(filepath.Join(place, "not a case", "memo.txt"), []byte("x"), 0o644)

	v := s.Place()
	noNull(t, "the place", v)
	by := map[string]Recent{}
	for _, c := range v.Cases {
		by[filepath.Base(c.Dir)] = c
	}
	if len(v.Cases) != 4 || by["good"].Err != "" || by["good"].Name != "good" {
		t.Fatalf("cases = %+v", v.Cases)
	}
	if got := by["newer"].Err; got != "開けません: この案件は新しい版で使われています。最新版にしてください" {
		t.Errorf("a case of a newer version: %q", got)
	}
	if got := by["typo"].Err; !strings.HasPrefix(got, "開けません: project.yaml に、この版の知らない設定 bok があります") {
		t.Errorf("a setting that is not known, in a case of this version: %q", got)
	}
	if got := by["broken"].Err; !strings.HasPrefix(got, "開けません: project.yaml の書き方に誤りがあります") || strings.Contains(got, place) || strings.Contains(got, "\n") {
		t.Errorf("a file that cannot be read: %q", got)
	}
	// Opening them says the same.
	if _, err := s.Open(newer); err == nil || err.Error() != newerCase {
		t.Errorf("open: %v", err)
	}
	var unknown *project.UnknownSettingError
	if _, err := s.Open(typo); !errors.As(err, &unknown) {
		t.Errorf("open: %v", err)
	}
	// A case outside the place, in the list of the recent ones.
	out := filepath.Join(t.TempDir(), "outside")
	if _, err := s.Create(out, "", "new"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	writeTestFile(filepath.Join(out, "project.yaml"), []byte("version: [1\n"), 0o644)
	st := s.State()
	if len(st.Recent) != 1 || st.Recent[0].Missing || !strings.HasPrefix(st.Recent[0].Err, "開けません: ") {
		t.Errorf("recent = %+v", st.Recent)
	}
}

// U-9: a recent case on the network is not looked at when the list is made,
// and a place on the network is listed aside with a time limit.
func TestCasesOnTheNetwork(t *testing.T) {
	was, wait := networkPlace, placeWait
	defer func() { networkPlace, placeWait = was, wait }()
	s, place, _ := placeSession(t)
	if _, err := s.NewCase("A", "new"); err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(t.TempDir(), "gone")
	s.remember(gone, "gone")
	if st := s.State(); len(st.Recent) != 1 || !st.Recent[0].Missing {
		t.Fatalf("a folder of this PC that is gone: %+v", st.Recent)
	}
	networkPlace = func(dir string) bool { return true }
	if st := s.State(); len(st.Recent) != 1 || st.Recent[0].Missing || st.Recent[0].Err != "" {
		t.Errorf("a folder on the network is not looked at: %+v", st.Recent)
	}
	placeWait = 5 * time.Second
	if v := s.Place(); len(v.Cases) != 1 || v.Err != "" || v.Dir != place {
		t.Errorf("a place on the network that answers: %+v", v)
	}
}

// E19: taking an approval back while a check over the draft is shown gives
// the result of the saved book, and the session knows it: the next approval
// is not refused as one on a draft.
func TestUnapproveAfterADraftCheck(t *testing.T) {
	s, _ := newSession(t, map[string]string{
		"input/new/rt-c01.txt": rendered(t, "cisco_ios"),
		"input/new/ix-c01.txt": rendered(t, "nec_ix"),
	})
	if _, err := s.MakeBook("new", false); err != nil {
		t.Fatal(err)
	}
	v, err := s.Generate()
	if err != nil {
		t.Fatal(err)
	}
	var open *FindingView
	for i := range v.Findings {
		if v.Findings[i].State == "open" {
			open = &v.Findings[i]
			break
		}
	}
	if open == nil {
		t.Fatal("the sample has a finding to approve")
	}
	if _, err := s.Approve(open.Key, "", "sample reason", "sample-user"); err != nil {
		t.Fatal(err)
	}
	// A draft, and a check over it.
	sheet, err := s.EditSheet("devices")
	if err != nil || len(sheet.Rows) == 0 {
		t.Fatalf("devices: %v", err)
	}
	if _, err := s.EditDraft(book.DraftSheet{Sheet: "devices", Added: []book.DraftAdd{{Cells: map[string]string{"hostname": "rt-c09", "vendor": "cisco_ios"}}}}); err != nil {
		t.Fatal(err)
	}
	d, err := s.DraftCheck()
	if err != nil || !d.Draft || d.Dir != "" {
		t.Fatalf("draft check: %+v %v", d, err)
	}
	if _, err := s.Approve(open.Key, "", "", ""); err != errDraftResult {
		t.Errorf("nothing is approved on a draft: %v", err)
	}
	// The approval taken back: the result is of the saved book again, with
	// the files of the last generation.
	u, err := s.Unapprove("a-0001")
	if err != nil {
		t.Fatal(err)
	}
	if u.Draft || u.Dir != v.Dir || !u.Configs || deviceOf(u, "rt-c01").File == "" || !strings.Contains(u.Notice, "変更の前のまま") {
		t.Errorf("after taking back: draft %v, dir %q (was %q), configs %v, notice %q", u.Draft, u.Dir, v.Dir, u.Configs, u.Notice)
	}
	for _, dev := range u.Devices {
		if dev.Host == "rt-c09" {
			t.Error("the device of the draft is not in the result of the saved book")
		}
	}
	if _, err := s.Approve(open.Key, "", "sample reason", "sample-user"); err != nil {
		t.Errorf("the result that is shown can be approved: %v", err)
	}
}

// A7: the HTML of a comparison names a file of the case from the case
// folder and any other by its name alone; two files that are the same say
// so.
func TestDiffHTMLNamesNoFolderOfThePC(t *testing.T) {
	s, dir := newSession(t, map[string]string{"input/old/rt-a01.txt": "hostname rt-a01\n"})
	in := filepath.Join(dir, "input", "old", "rt-a01.txt")
	outside := filepath.Join(t.TempDir(), "elsewhere", "rt-a01_new.txt")
	writeTestFile(outside, []byte("hostname rt-a09\n"), 0o644)
	v, err := s.Diff(in, outside)
	if err != nil {
		t.Fatal(err)
	}
	page, err := s.DiffHTML(v)
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	if !strings.Contains(html, "<p>A: input/old/rt-a01.txt</p><p>B: rt-a01_new.txt</p>") {
		t.Errorf("the names: %s", html)
	}
	for _, not := range []string{dir, filepath.Dir(outside), filepath.ToSlash(dir), "elsewhere"} {
		if strings.Contains(html, not) {
			t.Errorf("the page holds a folder of this PC: %s", not)
		}
	}
	if strings.Contains(html, "同じです") {
		t.Error("the files differ")
	}
	same, err := s.Diff(in, in)
	if err != nil || !same.Equal {
		t.Fatalf("%+v %v", same, err)
	}
	if page, err = s.DiffHTML(same); err != nil || !strings.Contains(string(page), "2 つのファイルは同じです") || strings.Contains(string(page), "<table>") {
		t.Errorf("the same file twice: %s %v", page, err)
	}
	// Without a case every file goes by its name.
	s.Close()
	if page, _ = s.DiffHTML(v); !strings.Contains(string(page), "<p>A: rt-a01.txt</p>") {
		t.Errorf("no case: %s", page)
	}
}

// The file of a case written out is offered under a name before the case
// is read (the dialog comes first).
func TestCaseExportName(t *testing.T) {
	s, _ := newSession(t, nil)
	name, err := s.CaseExportName()
	if err != nil || name != "sample_2026-01-02_030405.ccase" {
		t.Errorf("%q %v", name, err)
	}
	s.Close()
	if _, err := s.CaseExportName(); err != errNoCase {
		t.Errorf("no case: %v", err)
	}
}

// A long name of a case is refused when the case is made or renamed: the
// files of its delivery set would not fit in a path of Windows.
func TestCaseNameTooLongForThePlace(t *testing.T) {
	s, _, _ := placeSession(t)
	long := strings.Repeat("長", 95)
	if _, err := s.NewCase(long, "new"); err == nil || !strings.Contains(err.Error(), "長すぎます") {
		t.Errorf("a new case: %v", err)
	}
	if _, err := s.NewCase("short", "new"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenameCase(long); err == nil || !strings.Contains(err.Error(), "長すぎます") {
		t.Errorf("a new name: %v", err)
	}
	if st := s.State(); st.Case == nil || st.Case.Name != "short" {
		t.Errorf("the case stays as it was: %+v", st.Case)
	}
	s.Close()
}
