package ops

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/kojio145/configchief/internal/casefile"
)

// The fixes of the review of 2026-12-01 to the case written out (spec
// 14.30.1, 14.30.4).

func basicsConfig(t *testing.T) string {
	t.Helper()
	cfg, err := os.ReadFile("testdata/basics/rt-g01.txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(cfg)
}

func leftHas(left []string, file, word string) bool {
	for _, l := range left {
		if strings.HasPrefix(l, file+"（") && strings.Contains(l, word) {
			return true
		}
	}
	return false
}

// A2: a file that was not imported (its vendor not told, a host name two
// files have, a book that is not the book of the case) is told as what the
// tool could not mask, wherever it is.
func TestExportCaseTellsWhatWasNotRead(t *testing.T) {
	cfg := basicsConfig(t)
	e := newCase(t, map[string]string{
		"input/old/rt-g01.txt": cfg,
		"input/old/memo.txt":   "the enable password of the old device is dummy-memo-secret-9\n",
		"input/new/a.txt":      strings.ReplaceAll(cfg, "rt-g01", "rt-n01"),
		"input/new/b.txt":      strings.ReplaceAll(cfg, "rt-g01", "rt-n01"),
		"input/logs/note.txt":  "nothing of a device here: dummy-log-secret-9\n",
		"copy_of_book.xlsx":    "not really a book",
		"notes/list.xlsx":      "not really a book",
	})
	x, err := e.ExportCase(true, "", at)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"input/old/memo.txt", "input/new/a.txt", "input/new/b.txt", "input/logs/note.txt"} {
		if !leftHas(x.Left, f, "取り込めなかった") {
			t.Errorf("%s is told as not imported: %q", f, x.Left)
		}
	}
	for _, f := range []string{"copy_of_book.xlsx", "notes/list.xlsx"} {
		if !leftHas(x.Left, f, "Excel") {
			t.Errorf("%s is told as an Excel file: %q", f, x.Left)
		}
	}
	if leftHas(x.Left, "input/old/rt-g01.txt", "取り込めなかった") {
		t.Errorf("a file that was imported is not told: %q", x.Left)
	}
	// The value of the file that was imported is masked in the other files
	// too; the value only the unread file has is still there (and told).
	files := filesOf(t, x.Data, "")
	if bytes.Contains(files["input/new/a.txt"], []byte("dummy-admin-secret-1")) {
		t.Error("a known value is masked in a file that was not imported")
	}
	if !bytes.Contains(files["input/old/memo.txt"], []byte("dummy-memo-secret-9")) {
		t.Error("the test wants a value the tool cannot know")
	}
}

// A3: a secret that is a common word is replaced in what a person put in
// (input/, extra/, fill/) only. The settings stay as they are and are told,
// and the case written out reads back.
func TestExportCaseKeepsTheSettings(t *testing.T) {
	cfg := strings.ReplaceAll(basicsConfig(t), "dummy-admin-secret-1", "version")
	cfg = strings.ReplaceAll(cfg, "dummy-ppp-password", "admin")
	e := newCase(t, map[string]string{
		"input/old/rt-g01.txt": cfg,
		"extra/rt-g01.txt":     "! the version of the note\n",
		"fill/plain.txt":       "! made by admin\n",
		"vars/list.yaml":       "# kept by admin\n",
	})
	before, err := os.ReadFile(e.Proj.Path("project.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(before, []byte("version: 1")) {
		t.Fatalf("project.yaml: %s", before)
	}
	x, err := e.ExportCase(true, "", at)
	if err != nil {
		t.Fatal(err)
	}
	files := filesOf(t, x.Data, "")
	if !bytes.Equal(files["project.yaml"], before) {
		t.Errorf("project.yaml is not touched:\n%s", files["project.yaml"])
	}
	if string(files["vars/list.yaml"]) != "# kept by admin\n" {
		t.Errorf("vars/ is not touched: %s", files["vars/list.yaml"])
	}
	if !leftHas(x.Left, "project.yaml", "伏せていません") || !leftHas(x.Left, "vars/list.yaml", "伏せていません") {
		t.Errorf("the settings that hold the words are told: %q", x.Left)
	}
	for rel, want := range map[string]string{
		"input/old/rt-g01.txt": "secret 0 ****",
		"extra/rt-g01.txt":     "! the **** of the note",
		"fill/plain.txt":       "! made by ****",
	} {
		if !bytes.Contains(files[rel], []byte(want)) {
			t.Errorf("%s is masked: %s", rel, files[rel])
		}
	}
	got, err := ImportCase(x.Data, "", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open(got.Dir); err != nil {
		t.Errorf("the case written out opens: %v", err)
	}
}

// exportMasked writes the case out without its secrets and looks through
// what was written: neither secret of the case of the tests stands in any
// file, nor in any part of a file that is a zip (the book). Nothing stops
// the export of a book whose secrets could be masked (review A1).
func exportMasked(t *testing.T, e *Env, password string) *CaseExport {
	t.Helper()
	x, err := e.ExportCase(true, password, at)
	if err != nil {
		t.Fatal(err)
	}
	for rel, data := range filesOf(t, x.Data, password) {
		for part, text := range partsOf(rel, data) {
			for _, secret := range []string{"dummy-admin-secret-1", "dummy-ppp-password"} {
				if bytes.Contains(text, []byte(secret)) {
					t.Errorf("%s still holds %s", part, secret)
				}
			}
		}
	}
	return x
}

// partsOf gives the bytes of a file to look through: the file itself, and
// the parts of it when it is a zip.
func partsOf(rel string, data []byte) map[string][]byte {
	out := map[string][]byte{rel: data}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return out
	}
	for _, f := range zr.File {
		r, err := f.Open()
		if err != nil {
			continue
		}
		var buf bytes.Buffer
		buf.ReadFrom(r)
		r.Close()
		out[rel+" の "+f.Name] = buf.Bytes()
	}
	return out
}

// A1 (the side of the caller): what of the book cannot be masked does not
// stop the export and is told with its place: the same letters in a cell
// that is no secret, a formula in a secret column, a second sheet of a
// table.
func TestExportCaseTellsWhatOfTheBookIsNotMasked(t *testing.T) {
	e := caseWithSecrets(t)
	f, err := excelize.OpenFile(e.Proj.BookPath())
	if err != nil {
		t.Fatal(err)
	}
	// The sheet and the cell of a secret.
	sheetName, cell := "", ""
	for _, sh := range f.GetSheetList() {
		rows, _ := f.GetRows(sh)
		for r, row := range rows {
			for c, v := range row {
				if v == "dummy-admin-secret-1" && cell == "" {
					sheetName = sh
					cell, _ = excelize.CoordinatesToCellName(c+1, r+1)
				}
			}
		}
	}
	if cell == "" {
		t.Fatal("the book of the test holds the secret")
	}
	internal := ""
	for _, tb := range e.Schema.Tables {
		if tb.Title.JA == sheetName {
			internal = tb.Name
		}
	}
	if internal == "" {
		t.Fatalf("the sheet %s is a table", sheetName)
	}
	// A second sheet of the same table, under the internal name of the
	// table, with a secret of its own.
	if _, err := f.NewSheet(internal); err != nil {
		t.Fatal(err)
	}
	rows, _ := f.GetRows(sheetName)
	for r, row := range rows {
		for c, v := range row {
			at, _ := excelize.CoordinatesToCellName(c+1, r+1)
			if v == "dummy-admin-secret-1" {
				v = "dummy-second-sheet-9"
			}
			f.SetCellStr(internal, at, v)
		}
	}
	// A note of a person that repeats the secret, and a formula in the
	// secret cell.
	if _, err := f.NewSheet("memo"); err != nil {
		t.Fatal(err)
	}
	f.SetCellStr("memo", "B2", "the password is dummy-ppp-password")
	if err := f.SetCellFormula(sheetName, cell, `"dummy-"&"formula"`); err != nil {
		t.Fatal(err)
	}
	if err := f.Save(); err != nil {
		t.Fatal(err)
	}
	f.Close()

	x, err := e.ExportCase(true, "", at)
	if err != nil {
		t.Fatalf("what cannot be masked does not stop the export: %v", err)
	}
	for _, want := range []string{
		"数式のセルが 1 個",
		"シート「" + sheetName + "」の " + cell,
		"シート「" + internal + "」は、同じ表のシートがほかにある",
		"秘密の値と同じ文字が",
		"シート「memo」の B2",
	} {
		if !leftHas(x.Left, "parameters.xlsx", want) {
			t.Errorf("told: %s: %q", want, x.Left)
		}
	}
	if x.Values == 0 || x.Masked == 0 {
		t.Errorf("the rest is masked: %+v", x)
	}
}

// A case with nothing that cannot be masked tells nothing of the book.
func TestExportCaseBookAllMasked(t *testing.T) {
	x := exportMasked(t, caseWithSecrets(t), "")
	for _, l := range x.Left {
		if strings.HasPrefix(l, "parameters.xlsx") {
			t.Errorf("nothing of the book is left: %s", l)
		}
	}
}

// A4: the name of the book in project.yaml and the name of the file may
// differ in case; the book is masked all the same.
func TestExportCaseBookNameInAnotherCase(t *testing.T) {
	e := caseWithSecrets(t)
	e.Proj.Config.Book = "Parameters.XLSX"
	if _, err := os.Stat(e.Proj.BookPath()); err != nil {
		t.Skip("the file system tells the case of names apart")
	}
	x := exportMasked(t, e, "")
	files := filesOf(t, x.Data, "")
	for rel, data := range files {
		if !strings.EqualFold(rel, "parameters.xlsx") {
			continue
		}
		if left, used, err := bookLeft(data, []string{"dummy-admin-secret-1", "dummy-ppp-password"}); err != nil || len(left) > 0 || used > 0 {
			t.Errorf("the book is masked: %v, used by %d cells, %v", left, used, err)
		}
		if leftHas(x.Left, rel, "Excel") {
			t.Errorf("the book is not told as a file that cannot be masked: %q", x.Left)
		}
	}
}

func xlsxParts(t *testing.T, parts map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, text := range parts {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(text))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// A1 (the side of the caller): a string no cell uses any more that holds a
// value taken out is found; a string a cell uses is counted, not found.
func TestBookLeft(t *testing.T) {
	const head = `<?xml version="1.0" encoding="UTF-8"?>`
	sst := head + `<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
		`<si><t>hostname</t></si>` +
		`<si><t>dummy-enable-secret</t></si>` +
		`<si><r><t>note: dummy-</t></r><r><t>enable-secret</t></r></si>` +
		`<si><t>****</t></si>` +
		`<si><t>ab</t></si>` +
		`<si><t>cab</t></si></sst>`
	sheet := func(cells string) string {
		return head + `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1">` + cells + `</row></sheetData></worksheet>`
	}
	values := []string{"dummy-enable-secret", "ab"}

	// Cells: "hostname", "****", and a number 1 that is not a string.
	data := xlsxParts(t, map[string]string{
		"xl/sharedStrings.xml":     sst,
		"xl/worksheets/sheet1.xml": sheet(`<c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>3</v></c><c r="C1"><v>1</v></c>`),
	})
	left, used, err := bookLeft(data, values)
	if err != nil || len(left) != 1 || !strings.Contains(left[0], "xl/sharedStrings.xml") || !strings.Contains(left[0], "3 個") || used != 0 {
		t.Errorf("strings no cell uses: %q used %d, %v", left, used, err)
	}
	// The same strings, each used by a cell (a column that is not secret).
	data = xlsxParts(t, map[string]string{
		"xl/sharedStrings.xml":     sst,
		"xl/worksheets/sheet1.xml": sheet(`<c r="A1" t="s"><v>1</v></c><c r="B1" t="s"><v>2</v></c><c r="C1" t="s"><v>4</v></c>`),
	})
	if left, used, err = bookLeft(data, values); err != nil || len(left) != 0 || used != 3 {
		t.Errorf("strings cells use: %q used %d, %v", left, used, err)
	}
	// Nothing taken out, nothing looked for; not an xlsx is an error.
	if left, _, err = bookLeft([]byte("x"), nil); err != nil || left != nil {
		t.Errorf("no values: %q %v", left, err)
	}
	if _, _, err = bookLeft([]byte("x"), values); err == nil {
		t.Error("not an xlsx")
	}
}

// The watch stops the export and names the file: the error is a
// *SecretLeftError, and nothing is given.
func TestSecretLeftError(t *testing.T) {
	err := error(&SecretLeftError{Files: []string{"parameters.xlsx の xl/sharedStrings.xml（どのセルも使っていない文字列 2 個）"}})
	if !strings.Contains(err.Error(), "書き出していません") || !strings.Contains(err.Error(), "parameters.xlsx") {
		t.Error(err)
	}
}

// D5: a case file that cannot be spread to its end leaves no folder behind,
// and the folder being written is not one the list of the cases shows.
func TestImportCaseLeavesNothingHalfDone(t *testing.T) {
	// "a" is a file and a folder at once: the second cannot be written.
	data, err := casefile.Pack(casefile.Manifest{Name: "broken"}, []casefile.File{
		{Path: "a", Data: []byte("file")},
		{Path: "a/b", Data: []byte("under a file")},
		{Path: "project.yaml", Data: []byte("version: 1\n")},
	}, "", at)
	if err != nil {
		t.Fatal(err)
	}
	parent := t.TempDir()
	if _, err := ImportCase(data, "", parent); err == nil {
		t.Fatal("the case cannot be spread")
	}
	if entries, _ := os.ReadDir(parent); len(entries) != 0 {
		t.Errorf("left behind: %v", entries)
	}
	// One that goes through: only the folder of the case is there.
	e := newCase(t, map[string]string{"input/old/rt-g01.txt": basicsConfig(t)})
	x, err := e.ExportCase(false, "", at)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ImportCase(x.Data, "", parent)
	if err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(parent)
	if len(entries) != 1 || filepath.Join(parent, entries[0].Name()) != got.Dir || strings.HasPrefix(entries[0].Name(), ".") {
		t.Errorf("the place holds %v, the case is %s", entries, got.Dir)
	}
}
