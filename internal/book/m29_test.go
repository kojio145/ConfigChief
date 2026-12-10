package book

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/kojio145/configchief/internal/model"
)

// The fixes of the review of 2026-12-01 (spec 14.30).

// zipHas tells the parts of a zip file that hold a text.
func zipHas(t *testing.T, data []byte, text string) []string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	must(t, err)
	var out []string
	for _, f := range zr.File {
		rc, err := f.Open()
		must(t, err)
		b, err := io.ReadAll(rc)
		rc.Close()
		must(t, err)
		if bytes.Contains(b, []byte(text)) {
			out = append(out, f.Name)
		}
	}
	return out
}

// rezip gives the zip file with a part changed.
func rezip(t *testing.T, data []byte, part string, change func(string) string) []byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	must(t, err)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	done := false
	for _, f := range zr.File {
		rc, err := f.Open()
		must(t, err)
		b, err := io.ReadAll(rc)
		rc.Close()
		must(t, err)
		if f.Name == part {
			b = []byte(change(string(b)))
			done = true
		}
		w, err := zw.Create(f.Name)
		must(t, err)
		_, err = w.Write(b)
		must(t, err)
	}
	must(t, zw.Close())
	if !done {
		t.Fatalf("the file has no part %s", part)
	}
	return buf.Bytes()
}

// setSecret saves a new password for the user of editBook the way the table
// of the screen does.
func setSecret(t *testing.T, data []byte, value string) []byte {
	t.Helper()
	es := editSheet(t, data, "users")
	ci := es.index("secret")
	row := es.Rows[0]
	d := &Draft{Version: 1, Sheets: []DraftSheet{{Sheet: "users", Changed: []DraftRow{{Row: row.Row, Key: es.keyOf(row.Cells),
		Old: map[string]string{"secret": row.Cells[ci]}, New: map[string]string{"secret": value}}}}}}
	next, sum, conflicts, err := Apply(data, editFile, defs(t), "ja", d, nil)
	must(t, err)
	if len(conflicts) > 0 || sum.Cells != 1 {
		t.Fatalf("the password was not saved: %+v %v", sum, conflicts)
	}
	return next
}

// A1: a book the tool saved keeps the old text of a cell among the texts of
// the file. None of the secrets, the old ones too, is in any part of the
// file after the masking.
func TestMaskLeavesNoSecretInAnyPart(t *testing.T) {
	d := sampleData()
	put(d, "devices", kv("hostname", "rt-a02"), "vendor", "cisco_ios", "enable_secret", "Zx9-enable-Q1")
	put(d, "users", kv("device", "rt-a01", "name", "sample-admin"), "secret", "Us3r-first-K7")
	data, _, err := Update(nil, editFile, defs(t), "ja", Change{Data: d})
	must(t, err)
	// Saved twice from the table of the screen: the second password of the
	// three is used by no cell any more, and is still in the file.
	data = setSecret(t, data, "Us3r-second-M2")
	data = setSecret(t, data, "Us3r-third-P5")
	if len(zipHas(t, data, "Us3r-second-M2")) == 0 {
		t.Fatal("the test does not make what it is about: the old password is not in the file")
	}

	out, taken, err := MaskSecrets(data, editFile, defs(t), "ja")
	must(t, err)
	if strings.Join(taken, " ") != "Zx9-enable-Q1 Us3r-third-P5" {
		t.Errorf("taken %q", taken)
	}
	for _, secret := range []string{"Zx9-enable-Q1", "Us3r-first-K7", "Us3r-second-M2", "Us3r-third-P5"} {
		if parts := zipHas(t, out, secret); len(parts) > 0 {
			t.Errorf("%s is still in %v", secret, parts)
		}
	}
	// The book reads as before, with the mask for the secrets.
	es := editSheet(t, out, "users")
	if got := es.Rows[0].Cells[es.index("secret")]; got != SecretMask {
		t.Errorf("the password reads %q", got)
	}
	bk := mustRead(t, out, defs(t))
	if got := bk.Data.Tables["interfaces"].Rows[0].Get("description"); got != "to sample-wan" {
		t.Errorf("the description reads %q", got)
	}
	// The same book gives the same bytes.
	again, _, err := MaskSecrets(data, editFile, defs(t), "ja")
	must(t, err)
	if !bytes.Equal(out, again) {
		t.Error("the same book gives other bytes the second time")
	}
	// A book without a secret and without a text left over is given as it is.
	plain, _, err := Update(nil, editFile, defs(t), "ja", Change{Data: sampleData()})
	must(t, err)
	same, taken, err := MaskSecrets(plain, editFile, defs(t), "ja")
	must(t, err)
	if !bytes.Equal(plain, same) || len(taken) != 0 {
		t.Error("a book without secrets was changed")
	}
}

// A1: an old secret is emptied even when the book has no secret now.
func TestMaskEmptiesOldTextsWithoutASecretNow(t *testing.T) {
	data := setSecret(t, editBook(t), "Us3r-second-M2")
	data = setSecret(t, data, SecretMask)
	if len(zipHas(t, data, "Us3r-second-M2")) == 0 {
		t.Fatal("the test does not make what it is about")
	}
	out, taken, err := MaskSecrets(data, editFile, defs(t), "ja")
	must(t, err)
	if len(taken) != 0 {
		t.Errorf("taken %q", taken)
	}
	if parts := zipHas(t, out, "Us3r-second-M2"); len(parts) > 0 {
		t.Errorf("the old password is still in %v", parts)
	}
}

// A1: a formula in a secret column cannot be masked. It is told, and the
// result the file kept for it is taken out.
func TestMaskTellsFormulasAndWhatIsLeft(t *testing.T) {
	data := editBook(t)
	es := editSheet(t, data, "users")
	cell := addr(es.Columns[es.index("secret")].Col, es.Rows[0].Row-1)
	part := ""
	for _, p := range zipHas(t, data, "sample-pass-1") {
		part = p
	}
	withFormula := rezip(t, data, part, func(s string) string {
		from := strings.Index(s, `<c r="`+cell+`"`)
		to := from + strings.Index(s[from:], "</c>") + len("</c>")
		if from < 0 || to < from {
			t.Fatalf("the cell %s is not in %s", cell, part)
		}
		return s[:from] + `<c r="` + cell + `" t="str"><f>Z98&amp;Z99</f><v>F0rmula-result-9</v></c>` + s[to:]
	})
	if got := editSheet(t, withFormula, "users").Rows[0]; got.Cells[es.index("secret")] != "F0rmula-result-9" || len(got.Formula) != 1 {
		t.Fatalf("the test does not make what it is about: %+v", got)
	}
	out, rep, err := MaskSecretsReport(withFormula, editFile, defs(t), "ja")
	must(t, err)
	if len(rep.Formulas) != 1 || rep.Formulas[0] != (MaskPlace{Sheet: "ユーザ", Addr: cell}) {
		t.Errorf("formulas %+v", rep.Formulas)
	}
	if strings.Join(rep.Taken, " ") != "F0rmula-result-9" || rep.LeftCount != 0 {
		t.Errorf("taken %q, left %d %v", rep.Taken, rep.LeftCount, rep.Left)
	}
	if parts := zipHas(t, out, "F0rmula-result-9"); len(parts) > 0 {
		t.Errorf("the result of the formula is still in %v", parts)
	}
	if len(zipHas(t, out, "Z98&amp;Z99")) != 1 {
		t.Error("the formula is gone")
	}
	// The old shape of the call gives the book too: a formula alone does not stop it.
	if _, _, err := MaskSecrets(withFormula, editFile, defs(t), "ja"); err != nil {
		t.Errorf("a formula stops the masking: %v", err)
	}

	// A secret written somewhere else (a sheet of notes, another cell) is
	// not masked: the report names the places, and the old shape of the
	// call stops.
	noted := inExcel(t, data, func(f *excelize.File) {
		must(t, f.SetCellStr("メモ", "B3", "login: sample-admin / sample-pass-1"))
		must(t, f.SetCellStr("インタフェース", "C2", "pw sample-pass-1"))
	})
	out, rep, err = MaskSecretsReport(noted, editFile, defs(t), "ja")
	must(t, err)
	want := []MaskPlace{{Sheet: "インタフェース", Addr: "C2"}, {Sheet: "メモ", Addr: "B3"}}
	if rep.LeftCount != 2 || len(rep.Left) != 2 || !(rep.Left[0] == want[0] && rep.Left[1] == want[1] || rep.Left[0] == want[1] && rep.Left[1] == want[0]) {
		t.Errorf("left %d %+v", rep.LeftCount, rep.Left)
	}
	if got := editSheet(t, out, "users").Rows[0].Cells[es.index("secret")]; got != SecretMask {
		t.Errorf("the password reads %q", got)
	}
	_, _, err = MaskSecrets(noted, editFile, defs(t), "ja")
	if err == nil || !strings.Contains(err.Error(), "秘密の値と同じ文字が残っています") || strings.Contains(err.Error(), "sample-pass-1") {
		t.Errorf("a secret that is left does not stop the old shape of the call (or the error shows it): %v", err)
	}

	// A word that only looks like a part of the format is not taken for a
	// secret that is left: the names of the elements are not looked at.
	d := sampleData()
	put(d, "users", kv("device", "rt-a01", "name", "sample-admin"), "secret", "sheetData")
	odd, _, err := Update(nil, editFile, defs(t), "ja", Change{Data: d})
	must(t, err)
	if _, _, err := MaskSecrets(odd, editFile, defs(t), "ja"); err != nil {
		t.Errorf("the name of an element is taken for a secret: %v", err)
	}
}

// D6, D7: a column the tool adds goes right of the notes a person wrote in
// columns without a heading, and has the text format.
func TestAddedColumnKeepsNotesAndIsText(t *testing.T) {
	sc := defs(t)
	data, _ := mustUpdate(t, nil, sc, "ja", Change{Data: sampleData()})
	width := mustRead(t, data, sc).Sheets["ntp_servers"].Width
	note, _ := excelize.CoordinatesToCellName(width+1, 2) // the first column without a heading
	data = inExcel(t, data, func(f *excelize.File) {
		must(t, f.SetCellStr("NTP サーバ", note, "memo by hand"))
	})
	more := model.NewDataset("old")
	r := put(more, "ntp_servers", kv("device", "rt-a01", "server", "192.0.2.124"))
	r.Extra = []model.KV{{Name: "管理番号", Value: "0010"}}
	next, sum := mustUpdate(t, data, sc, "ja", Change{Data: more})
	if sum.Added["ntp_servers"] != 1 {
		t.Fatalf("added %v", sum.Added)
	}
	f, err := excelize.OpenReader(bytes.NewReader(next))
	must(t, err)
	defer f.Close()
	if v, _ := f.GetCellValue("NTP サーバ", note); v != "memo by hand" {
		t.Errorf("the note reads %q", v)
	}
	head, _ := excelize.CoordinatesToCellName(width+1, 1)
	if v, _ := f.GetCellValue("NTP サーバ", head); v != "" {
		t.Errorf("the note has got the heading %q", v)
	}
	bk := mustRead(t, next, sc)
	info := bk.Sheets["ntp_servers"]
	ci, ok := info.Cols[freeCol("管理番号")]
	if !ok || ci != width+1 {
		t.Fatalf("the new column is at %d (%v), want %d", ci, ok, width+1)
	}
	for _, row := range bk.Data.Tables["ntp_servers"].Rows {
		for _, kv := range row.Extra {
			if kv.Value == "memo by hand" {
				t.Errorf("the note is read as the value of %q", kv.Name)
			}
		}
	}
	// The whole column has the text format, so "0010" typed in Excel stays.
	letter, _ := excelize.ColumnNumberToName(ci + 1)
	id, err := f.GetColStyle("NTP サーバ", letter)
	must(t, err)
	st, err := f.GetStyle(id)
	must(t, err)
	if st == nil || st.NumFmt != 49 {
		t.Errorf("the new column has the format %+v, want text (49)", st)
	}
}

// D8, D9: a text that looks like the format's way to write a character by
// its number, and a control character, are the same after writing and
// reading, by both ways of writing (a new book; rows added to a book).
func TestOddTextsReadBackTheSame(t *testing.T) {
	sc := defs(t)
	texts := []string{"port_xe01f_up", "_x000D_", "a_x005F_b", "_x005F_x0041_", "x_x00e9_", "tab\there"}
	data := func(host string) *model.Dataset {
		d := model.NewDataset("old")
		put(d, "devices", kv("hostname", host), "vendor", "cisco_ios")
		for i, v := range texts {
			put(d, "interfaces", kv("device", host, "name", fmt.Sprintf("GigabitEthernet0/%d", i)), "enabled", "true", "description", v)
		}
		return d
	}
	book, _ := mustUpdate(t, nil, sc, "ja", Change{Data: data("rt-a01")})
	book, sum := mustUpdate(t, book, sc, "ja", Change{Data: data("rt-a02")})
	if sum.Added["interfaces"] != len(texts) {
		t.Fatalf("added %v", sum.Added)
	}
	bk := mustRead(t, book, sc)
	for _, p := range bk.Problems {
		t.Errorf("problem: %s", p)
	}
	rows := bk.Data.Tables["interfaces"].Rows
	if len(rows) != 2*len(texts) {
		t.Fatalf("%d rows", len(rows))
	}
	for i, r := range rows {
		if got, want := r.Get("description"), texts[i%len(texts)]; got != want {
			t.Errorf("%s %s reads %q, want %q", r.Get("device"), r.Get("name"), got, want)
		}
	}

	// A control character is kept, in a new book and in a row added to a
	// book (it became another character without a word).
	bell := model.NewDataset("old")
	put(bell, "devices", kv("hostname", "rt-b01"), "vendor", "cisco_ios", "banner", "ring\a\x03 the bell")
	book, _ = mustUpdate(t, nil, sc, "ja", Change{Data: bell})
	if got := mustRead(t, book, sc).Data.Tables["devices"].Rows[0].Get("banner"); got != "ring\a\x03 the bell" {
		t.Errorf("a new book reads %q", got)
	}
	bell2 := model.NewDataset("old")
	put(bell2, "devices", kv("hostname", "rt-b02"), "vendor", "cisco_ios", "banner", "ring\a\x03 the bell")
	book, sum = mustUpdate(t, book, sc, "ja", Change{Data: bell2})
	if sum.Added["devices"] != 1 {
		t.Errorf("added %v", sum.Added)
	}
	if got := mustRead(t, book, sc).Data.Tables["devices"].Rows[1].Get("banner"); got != "ring\a\x03 the bell" {
		t.Errorf("the added row reads %q", got)
	}
}

// D9: two free columns of one heading: the second is not read, and it is
// said so. A cell whose formula gives an error is not read as empty without
// a word.
func TestSecondFreeColumnAndErrorCellsAreTold(t *testing.T) {
	sc := defs(t)
	data := editBook(t) // has the free column 回線メモ at EZ
	data = inExcel(t, data, func(f *excelize.File) {
		must(t, f.SetCellStr("インタフェース", "FA1", "回線メモ"))
		must(t, f.SetCellStr("インタフェース", "FA2", "second note"))
	})
	bk := mustRead(t, data, sc)
	found := 0
	for _, p := range bk.Problems {
		if p.Sheet == "インタフェース" && p.Addr == "FA1" && strings.Contains(p.Text, "見出し「回線メモ」が 2 つあります。EZ1 の列を使います") {
			found++
		}
	}
	if found != 1 {
		t.Errorf("the second column is not told: %v", bk.Problems)
	}
	for _, r := range bk.Data.Tables["interfaces"].Rows {
		for _, kv := range r.Extra {
			if kv.Value == "second note" {
				t.Error("the second column is read")
			}
		}
	}

	// An error of a formula in a cell of a column of the definition.
	es := editSheet(t, data, "interfaces")
	cell := addr(es.Columns[es.index("description")].Col, es.Rows[0].Row-1)
	part := ""
	for _, p := range zipHas(t, data, "to sample-wan") {
		part = p
	}
	broken := rezip(t, data, part, func(s string) string {
		from := strings.Index(s, `<c r="`+cell+`"`)
		to := from + strings.Index(s[from:], "</c>") + len("</c>")
		return s[:from] + `<c r="` + cell + `" t="e"><f>#REF!+1</f><v>#REF!</v></c>` + s[to:]
	})
	bk = mustRead(t, broken, sc)
	found = 0
	for _, p := range bk.Problems {
		if p.Addr == cell && strings.Contains(p.Text, "数式の結果がエラーです（#REF!）") {
			found++
		}
	}
	if found != 1 {
		t.Errorf("the error of the formula is not told: %v", bk.Problems)
	}
	if got := bk.Data.Tables["interfaces"].Rows[0].Get("description"); got != "" {
		t.Errorf("the error is read as the value %q", got)
	}
	if got := editSheet(t, broken, "interfaces").Rows[0].Cells[es.index("description")]; got != "#REF!" {
		t.Errorf("the table of the screen shows %q, want the error", got)
	}
}

// U-6: a sheet whose headings are not in the first row gets one problem, not
// one for every row, and is neither read nor written.
func TestSheetWithoutKeyHeadingIsLeftAlone(t *testing.T) {
	sc := defs(t)
	d := sampleData()
	for i := 2; i < 12; i++ {
		put(d, "interfaces", kv("device", "rt-a01", "name", fmt.Sprintf("GigabitEthernet0/%d", i)), "enabled", "true")
	}
	data, _ := mustUpdate(t, nil, sc, "ja", Change{Data: d})
	data = inExcel(t, data, func(f *excelize.File) {
		must(t, f.InsertRows("インタフェース", 1, 1))
		must(t, f.SetCellStr("インタフェース", "A1", "インタフェースの一覧"))
	})
	bk := mustRead(t, data, sc)
	var told []Problem
	for _, p := range bk.Problems {
		if p.Sheet == "インタフェース" {
			told = append(told, p)
		}
	}
	if len(told) != 1 || told[0].String() != "シート「インタフェース」: 1 行目に、行を見分ける列「機器」「IF 名」の見出しがありません（見出しは 1 行目に置きます）。このシートは読みません" {
		t.Errorf("problems of the sheet: %v", told)
	}
	if tab := bk.Data.Tables["interfaces"]; tab != nil && len(tab.Rows) != 0 {
		t.Errorf("%d rows were read", len(tab.Rows))
	}
	if !bk.Sheets["interfaces"].Unread {
		t.Error("the sheet is not marked")
	}
	// Nothing is written to it; the other sheets get their rows.
	more := model.NewDataset("old")
	put(more, "interfaces", kv("device", "rt-a01", "name", "GigabitEthernet0/20"), "enabled", "true")
	put(more, "ntp_servers", kv("device", "rt-a01", "server", "192.0.2.124"))
	next, sum := mustUpdate(t, data, sc, "ja", Change{Data: more})
	if sum.Added["interfaces"] != 0 || sum.Added["ntp_servers"] != 1 || sum.Unwritten["インタフェース"] != 1 {
		t.Errorf("added %v, unwritten %v", sum.Added, sum.Unwritten)
	}
	rows := func(b []byte) [][]string {
		f, err := excelize.OpenReader(bytes.NewReader(b))
		must(t, err)
		defer f.Close()
		out, err := f.GetRows("インタフェース")
		must(t, err)
		return out
	}
	if a, b := rows(data), rows(next); fmt.Sprint(a) != fmt.Sprint(b) {
		t.Errorf("the sheet was written: %d rows, were %d", len(b), len(a))
	}
	// The table of the screen does not offer it, and the masking names it.
	sheets, err := ReadSheets(data, editFile, sc, "ja")
	must(t, err)
	for _, es := range sheets {
		if es.ID == "interfaces" {
			t.Error("the table of the screen offers the sheet")
		}
	}
	_, rep, err := MaskSecretsReport(data, editFile, sc, "ja")
	must(t, err)
	if len(rep.Unread) != 1 || rep.Unread[0] != "インタフェース" {
		t.Errorf("unread %v", rep.Unread)
	}
	// Made again, the sheet is read as before.
	again, _ := mustUpdate(t, data, sc, "ja", Change{Data: d, Replace: true})
	if n := len(mustRead(t, again, sc).Data.Tables["interfaces"].Rows); n != 12 {
		t.Errorf("%d rows after the sheet was made again", n)
	}
	// A sheet with its headings alone is read and written as before.
	empty, _ := mustUpdate(t, nil, sc, "ja", Change{})
	empty = inExcel(t, empty, func(f *excelize.File) {
		must(t, f.SetCellStr("インタフェース", "A1", ""))
	})
	_, sum = mustUpdate(t, empty, sc, "ja", Change{Data: more})
	if sum.Added["interfaces"] != 1 {
		t.Errorf("a sheet without rows is not written: %v %v", sum.Added, sum.Unwritten)
	}
}

// U-12: the values of a list cell are parted the same way everywhere.
func TestItems(t *testing.T) {
	got := Items(" 10, 20、30，40\n50 ,, \r\n60 ")
	if strings.Join(got, "|") != "10|20|30|40|50|60" {
		t.Errorf("%q", got)
	}
	if len(Items("  ")) != 0 {
		t.Error("an empty cell has an item")
	}
	sc := defs(t)
	d := model.NewDataset("old")
	put(d, "devices", kv("hostname", "rt-a01"), "vendor", "cisco_ios", "name_servers", "192.0.2.53|198.51.100.53")
	data, _ := mustUpdate(t, nil, sc, "ja", Change{Data: d})
	data = inExcel(t, data, func(f *excelize.File) {
		rows, err := f.GetRows("機器")
		must(t, err)
		for c, v := range rows[1] {
			if strings.Contains(v, "192.0.2.53") {
				cell, _ := excelize.CoordinatesToCellName(c+1, 2)
				must(t, f.SetCellStr("機器", cell, "192.0.2.53、198.51.100.53，203.0.113.53"))
			}
		}
	})
	bk := mustRead(t, data, sc)
	for _, p := range bk.Problems {
		t.Errorf("problem: %s", p)
	}
	if got := bk.Data.Tables["devices"].Rows[0].Cells["name_servers"].Values; strings.Join(got, "|") != "192.0.2.53|198.51.100.53|203.0.113.53" {
		t.Errorf("name servers %q", got)
	}
}

// 3-A 9: {{#rows}} puts its rows in at once. 300 devices with 48 interfaces
// each took more than a minute; the time now grows with the rows.
func TestRowsOfManyDevicesAreFast(t *testing.T) {
	if testing.Short() {
		t.Skip("some seconds")
	}
	d := model.NewDataset("book")
	for i := 0; i < 300; i++ {
		host := fmt.Sprintf("rt-%03d", i)
		put(d, "devices", kv("hostname", host), "vendor", "cisco_ios")
		for p := 0; p < 48; p++ {
			put(d, "interfaces", kv("device", host, "name", fmt.Sprintf("GigabitEthernet0/%d", p)), "enabled", "true",
				"ipv4", fmt.Sprintf("198.18.%d.%d/30", i%250, p*4+1), "description", "sample")
		}
	}
	f := excelize.NewFile()
	defer f.Close()
	must(t, f.SetSheetName("Sheet1", "一覧"))
	must(t, f.SetCellStr("一覧", "A1", "機器"))
	must(t, f.SetCellStr("一覧", "A2", "{{#rows interfaces}}{{ row.device }}"))
	must(t, f.SetCellStr("一覧", "B2", "{{ row.name }}"))
	must(t, f.SetCellStr("一覧", "C2", "{{ row.ipv4 }}"))
	must(t, f.SetCellStr("一覧", "D2", "{{ row.description }}"))
	must(t, f.SetCellStr("一覧", "A3", "以上"))
	border, err := f.NewStyle(&excelize.Style{Border: []excelize.Border{{Type: "bottom", Style: 1, Color: "000000"}}})
	must(t, err)
	must(t, f.SetCellStyle("一覧", "A2", "E2", border))
	buf, err := f.WriteToBuffer()
	must(t, err)

	start := time.Now()
	out, problems := Deliver("list.xlsx", buf.Bytes(), defs(t), d, DeliverOptions{Project: "sample"})
	took := time.Since(start)
	if len(problems) > 0 || len(out) != 1 {
		t.Fatalf("problems %v", problems)
	}
	// Seconds on a slow machine; it was more than a minute.
	if took > 40*time.Second {
		t.Errorf("14,400 rows took %s", took)
	}
	t.Logf("14,400 rows took %s", took)
	g, err := excelize.OpenReader(bytes.NewReader(out[0].Data))
	must(t, err)
	defer g.Close()
	for cell, want := range map[string]string{"A2": "rt-000", "B49": "GigabitEthernet0/47", "A14401": "rt-299", "B14401": "GigabitEthernet0/47", "A14402": "以上"} {
		if v, _ := g.GetCellValue("一覧", cell); v != want {
			t.Errorf("%s = %q, want %q", cell, v, want)
		}
	}
	if id, _ := g.GetCellStyle("一覧", "E14401"); id == 0 {
		t.Error("the last copy has no format")
	}
}

// 3-A 9: a copy of the row of {{#rows}} takes what the row has.
func TestRowsCopyTheRow(t *testing.T) {
	tpl := sheetsTemplate(t, func(f *excelize.File) {
		// On the list: a format on a cell without a value, a merged cell, a
		// text and a number without an expression, a formula, a height.
		border, err := f.NewStyle(&excelize.Style{Border: []excelize.Border{{Type: "bottom", Style: 1, Color: "000000"}}})
		must(t, err)
		must(t, f.SetCellStyle("一覧", "A4", "H4", border))
		must(t, f.SetCellStr("一覧", "C4", "固定"))
		must(t, f.SetCellInt("一覧", "D4", 7))
		must(t, f.SetCellFormula("一覧", "E4", `A4&"/"&$B4&"/"&B$4&"A4"`))
		must(t, f.MergeCell("一覧", "F4", "G4"))
		must(t, f.SetRowHeight("一覧", 4, 30))
		must(t, f.SetCellStr("一覧", "H5", "x"))
	})
	out, problems := Deliver("sheets.xlsx", tpl, defs(t), sheetsData(), DeliverOptions{Project: "sample"})
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	f, err := excelize.OpenReader(bytes.NewReader(out[0].Data))
	must(t, err)
	defer f.Close()
	first, _ := f.GetCellStyle("一覧", "H4")
	for row := 4; row <= 6; row++ { // three interfaces
		at := func(col string) string { return fmt.Sprintf("%s%d", col, row) }
		if v, _ := f.GetCellValue("一覧", at("C")); v != "固定" {
			t.Errorf("%s = %q", at("C"), v)
		}
		if v, _ := f.GetCellValue("一覧", at("D")); v != "7" {
			t.Errorf("%s = %q", at("D"), v)
		}
		if typ, _ := f.GetCellType("一覧", at("D")); typ != excelize.CellTypeUnset && typ != excelize.CellTypeNumber {
			t.Errorf("%s is no number (%v)", at("D"), typ)
		}
		want := fmt.Sprintf(`A%d&"/"&$B%d&"/"&B$4&"A4"`, row, row)
		if v, _ := f.GetCellFormula("一覧", at("E")); v != want {
			t.Errorf("%s = %q, want %q", at("E"), v, want)
		}
		if id, _ := f.GetCellStyle("一覧", at("H")); id != first || id == 0 {
			t.Errorf("%s has the format %d, want %d", at("H"), id, first)
		}
		if h, _ := f.GetRowHeight("一覧", row); h != 30 {
			t.Errorf("row %d is %v high", row, h)
		}
	}
	merges, err := f.GetMergeCells("一覧")
	must(t, err)
	got := map[string]bool{}
	for _, m := range merges {
		got[m.GetStartAxis()+":"+m.GetEndAxis()] = true
	}
	if len(got) != 3 || !got["F4:G4"] || !got["F5:G5"] || !got["F6:G6"] {
		t.Errorf("merged cells %v", got)
	}
	if v, _ := f.GetCellValue("一覧", "A7"); v != "以上" {
		t.Errorf("A7 = %q", v)
	}
}
