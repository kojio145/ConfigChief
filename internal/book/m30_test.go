package book

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/kojio145/configchief/internal/model"
)

// The rest of the review of 2026-12-01 (spec 14.31.7).

// The copies of a {{#rows}} row are hidden as the row is, have its outline
// level, the links of its cells and the formats of the parts of a text. A
// comment below the row moves down with its cell; a comment on the row
// stays on the first row alone.
func TestRowsCopyHiddenLinksAndParts(t *testing.T) {
	tpl := sheetsTemplate(t, func(f *excelize.File) {
		must(t, f.SetCellRichText("一覧", "C4", []excelize.RichTextRun{{Text: "太字", Font: &excelize.Font{Bold: true}}, {Text: " と並"}}))
		must(t, f.SetCellStr("一覧", "D4", "目次へ"))
		must(t, f.SetCellHyperLink("一覧", "D4", "一覧!A1", "Location"))
		must(t, f.SetCellStr("一覧", "E4", "手順"))
		must(t, f.SetCellHyperLink("一覧", "E4", "https://www.example.com/guide", "External"))
		must(t, f.SetRowVisible("一覧", 4, false))
		must(t, f.SetRowOutlineLevel("一覧", 4, 1))
		must(t, f.AddComment("一覧", excelize.Comment{Cell: "A4", Author: "sample", Text: "行のコメント"}))
		must(t, f.AddComment("一覧", excelize.Comment{Cell: "A5", Author: "sample", Text: "下のコメント"}))
		must(t, f.AddComment("一覧", excelize.Comment{Cell: "A1", Author: "sample", Text: "上のコメント"}))
		// On the sheet of each device: a comment below a row that is taken
		// out when the device has no route (rt-a01), and one on that row.
		const dev = "{{ device.hostname }}"
		must(t, f.AddComment(dev, excelize.Comment{Cell: "A6", Author: "sample", Text: "経路の行"}))
		must(t, f.AddComment(dev, excelize.Comment{Cell: "A7", Author: "sample", Text: "末尾のコメント"}))
	})
	out, problems := Deliver("sheets.xlsx", tpl, defs(t), sheetsData(), DeliverOptions{Project: "sample"})
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	f, err := excelize.OpenReader(bytes.NewReader(out[0].Data))
	must(t, err)
	defer f.Close()
	for row := 4; row <= 6; row++ { // three interfaces
		at := func(col string) string { return fmt.Sprintf("%s%d", col, row) }
		if v, err := f.GetRowVisible("一覧", row); err != nil || v {
			t.Errorf("row %d is shown (%v)", row, err)
		}
		if l, _ := f.GetRowOutlineLevel("一覧", row); l != 1 {
			t.Errorf("row %d has the outline level %d", row, l)
		}
		runs, err := f.GetCellRichText("一覧", at("C"))
		if err != nil || len(runs) != 2 || runs[0].Text != "太字" || runs[0].Font == nil || !runs[0].Font.Bold || runs[1].Text != " と並" {
			t.Errorf("%s has the parts %+v (%v)", at("C"), runs, err)
		}
		if ok, to, _ := f.GetCellHyperLink("一覧", at("D")); !ok || to != "一覧!A1" {
			t.Errorf("%s links to %q", at("D"), to)
		}
		if ok, to, _ := f.GetCellHyperLink("一覧", at("E")); !ok || to != "https://www.example.com/guide" {
			t.Errorf("%s links to %q", at("E"), to)
		}
	}
	if v, _ := f.GetRowVisible("一覧", 7); !v {
		t.Error("the row below is hidden")
	}
	comments := func(sheet string) string {
		list, err := f.GetComments(sheet)
		must(t, err)
		got := map[string]string{}
		for _, c := range list {
			got[c.Cell] = c.Text
		}
		return fmt.Sprint(got)
	}
	if got, want := comments("一覧"), fmt.Sprint(map[string]string{"A1": "上のコメント", "A4": "行のコメント", "A7": "下のコメント"}); got != want {
		t.Errorf("the comments of the list: %s, want %s", got, want)
	}
	// The sheets copied for each device keep their comments in one part of
	// the file: they are left where they were on every copy.
	for _, dev := range []string{"rt-a01", "rt-a02"} {
		if got, want := comments(dev), fmt.Sprint(map[string]string{"A6": "経路の行", "A7": "末尾のコメント"}); got != want {
			t.Errorf("the comments of %s: %s, want %s", dev, got, want)
		}
	}

	// A file for each device: the sheet of the device is no copy, and its
	// comments move. rt-a01 has two interfaces (one row more) and no route
	// (that row is taken out, with its comment).
	files, problems := Deliver("{{ device.hostname }}.xlsx", tpl, defs(t), sheetsData(), DeliverOptions{Project: "sample"})
	if len(problems) > 0 || len(files) != 2 {
		t.Fatal(problems)
	}
	f, err = excelize.OpenReader(bytes.NewReader(files[0].Data))
	must(t, err)
	defer f.Close()
	if got, want := comments("rt-a01"), fmt.Sprint(map[string]string{"A7": "末尾のコメント"}); got != want {
		t.Errorf("the comments of the file of rt-a01: %s, want %s", got, want)
	}
	if v, _ := f.GetCellValue("rt-a01", "A7"); v != "末尾" {
		t.Errorf("rt-a01!A7 = %q", v)
	}
}

func TestLinkKind(t *testing.T) {
	for target, want := range map[string]string{
		"https://www.example.com/": "External", "mailto:admin@example.com": "External", "file:///c:/sample/a.xlsx": "External",
		"Sheet1!A1": "Location", "'my sheet'!$B$2:C3": "Location", "一覧!A1": "Location", "A1": "Location",
		"other.xlsx": "", "sample_name": "", "": "",
	} {
		if got := linkKind(target); got != want {
			t.Errorf("linkKind(%q) = %q, want %q", target, got, want)
		}
	}
}

// A column under a heading of a version before is read as its column of
// now, and gets the heading of now when the tool writes the book (appendix A
// 1.3). With both headings in the sheet, the one of now is used and the
// other column is told.
func TestHeadingsOfBefore(t *testing.T) {
	sc := defs(t)
	col := sc.Table("interfaces").Column("description")
	now := col.Title.JA
	col.Was = []string{"回線の説明（旧）", "Line note"}
	defer func() { col.Was = nil }()

	d := sampleData()
	plain, _ := mustUpdate(t, nil, sc, "ja", Change{Data: d})
	es := editSheet(t, plain, "interfaces")
	head := addr(es.Columns[es.index("description")].Col, 0)
	// The book of the version before: the same column under its old heading.
	old := inExcel(t, plain, func(f *excelize.File) {
		must(t, f.SetCellStr("インタフェース", head, "回線の説明（旧）"))
	})
	bk := mustRead(t, old, sc)
	for _, p := range bk.Problems {
		t.Errorf("problem: %s", p)
	}
	if got := bk.Data.Tables["interfaces"].Rows[0].Get("description"); got != "to sample-wan" {
		t.Fatalf("under the old heading the description reads %q", got)
	}
	if info := bk.Sheets["interfaces"]; info.Was["description"] != "回線の説明（旧）" || len(info.Free) != 0 {
		t.Errorf("the sheet: was %v, free %v", info.Was, info.Free)
	}
	// The heading in the other language of before, folded as headings are.
	en := inExcel(t, plain, func(f *excelize.File) { must(t, f.SetCellStr("インタフェース", head, " line  NOTE ")) })
	if got := mustRead(t, en, sc).Data.Tables["interfaces"].Rows[0].Get("description"); got != "to sample-wan" {
		t.Errorf("under the old English heading the description reads %q", got)
	}

	// An update writes the heading of now, and the values stay.
	more := model.NewDataset("old")
	put(more, "devices", kv("hostname", "rt-a09"), "vendor", "cisco_ios")
	put(more, "interfaces", kv("device", "rt-a09", "name", "GigabitEthernet0/0"), "enabled", "true", "description", "to sample-lan")
	next, _ := mustUpdate(t, old, sc, "ja", Change{Data: more})
	if got := all(t, next)["インタフェース!"+head]; got != now {
		t.Errorf("after an update the heading reads %q, want %q", got, now)
	}
	bk = mustRead(t, next, sc)
	if len(bk.Sheets["interfaces"].Was) != 0 {
		t.Errorf("the heading of before is still there: %v", bk.Sheets["interfaces"].Was)
	}
	got := map[string]string{}
	for _, r := range bk.Data.Tables["interfaces"].Rows {
		if v := r.Get("description"); v != "" {
			got[r.Get("device")] = v
		}
	}
	if fmt.Sprint(got) != "map[rt-a01:to sample-wan rt-a09:to sample-lan]" {
		t.Errorf("the descriptions after the update: %v", got)
	}

	// A save of the table of the screen does the same for its sheet.
	es = editSheet(t, old, "interfaces")
	row, was := cellOf(t, es, "GigabitEthernet0/0", "description")
	if was != "to sample-wan" {
		t.Fatalf("the table reads %q under the old heading", was)
	}
	dr := &Draft{Version: 1, Sheets: []DraftSheet{{Sheet: "interfaces", Changed: []DraftRow{{Row: row.Row, Key: es.keyOf(row.Cells),
		Old: map[string]string{"description": was}, New: map[string]string{"description": "to sample-core"}}}}}}
	saved, sum, conflicts, err := Apply(old, editFile, sc, "ja", dr, nil)
	must(t, err)
	if len(conflicts) > 0 || sum.Cells != 1 {
		t.Fatalf("the save: %+v %v", sum, conflicts)
	}
	cells := all(t, saved)
	if cells["インタフェース!"+head] != now {
		t.Errorf("after a save the heading reads %q, want %q", cells["インタフェース!"+head], now)
	}
	if got := mustRead(t, saved, sc).Data.Tables["interfaces"].Rows[0].Get("description"); got != "to sample-core" {
		t.Errorf("after a save the description reads %q", got)
	}

	// Both headings: the column of now is used, the other is told and is no
	// free column.
	both := inExcel(t, old, func(f *excelize.File) {
		must(t, f.SetCellStr("インタフェース", "AY1", now))
		must(t, f.SetCellStr("インタフェース", "AY2", "of now"))
	})
	bk = mustRead(t, both, sc)
	if got := bk.Data.Tables["interfaces"].Rows[0].Get("description"); got != "of now" {
		t.Errorf("with both headings the description reads %q", got)
	}
	if len(bk.Problems) != 1 || !strings.Contains(bk.Problems[0].Text, "見出し「回線の説明（旧）」は、列「"+now+"」の前の見出しです") {
		t.Errorf("problems: %+v", bk.Problems)
	}
	if info := bk.Sheets["interfaces"]; len(info.Free) != 0 || len(info.Was) != 0 {
		t.Errorf("the sheet: was %v, free %v", info.Was, info.Free)
	}
}
