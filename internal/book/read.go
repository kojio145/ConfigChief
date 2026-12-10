package book

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"

	"github.com/kojio145/configchief/internal/model"
	"github.com/kojio145/configchief/internal/schema"
	"github.com/kojio145/configchief/internal/sheet"
)

// Problem is something in the book a person has to look at.
type Problem struct {
	Sheet string
	Addr  string // "C5"; "" = the whole sheet
	Text  string
	// Kind is the check a problem belongs to ("V-105", ...); "" for the ones
	// that are told as they are.
	Kind string
	// Device is what the "device" cell of the row says (a host name, "*" or
	// "@group"); "" if the problem is not about a row of a device.
	Device string
}

func (p Problem) String() string {
	if p.Addr == "" {
		return fmt.Sprintf("シート「%s」: %s", p.Sheet, p.Text)
	}
	return fmt.Sprintf("シート「%s」の %s: %s", p.Sheet, p.Addr, p.Text)
}

// SheetInfo tells where the columns of a sheet are, for adding rows to it.
type SheetInfo struct {
	Name string         // the name of the sheet in the file
	Cols map[string]int // internal name of a column → its place, from 0
	// Was: the columns that were found by a heading of a version before
	// (internal name → the heading as written). The tool gives them the
	// heading of now when it writes the book (appendix A 1.3).
	Was   map[string]string
	Free  []string // the headings the definition does not have, as written
	Width int      // the cells of the header row, up to the last filled one
	Last  int      // the last row with a value, from 1 (the header is row 1)
	// Right is the number of cells of the widest row with a value: right of
	// the headings a person may have written notes in columns without one,
	// and a column the tool adds goes right of those (spec 14.30.4).
	Right int
	// Unread: the first row lacks the heading of a key column (the headings
	// are in another row, or it is a sheet of another kind with the name of
	// a table). The sheet is not read and nothing is written to it (spec
	// 14.30).
	Unread bool
}

// next gives the place of a column the tool adds: right of the headings and
// of every cell with a value.
func (info *SheetInfo) next() int { return max(info.Width, info.Right) }

// Book is a parameter book that was read.
type Book struct {
	File    string
	Data    *model.Dataset
	Devices []DeviceMap
	Ifs     []IfMap
	Common  []Common
	// Sheets is keyed by the internal name of the table; the sheets that are
	// not tables are "@devices", "@ifs" and "@common".
	Sheets   map[string]*SheetInfo
	Memo     []string // the sheets the tool does not know (left alone)
	Problems []Problem

	// layout: only the places of the sheets and of their columns are read,
	// not the rows (the table of a screen reads the rows by itself).
	layout bool
}

func (b *Book) problemf(sheet, addr, format string, a ...any) {
	b.Problems = append(b.Problems, Problem{Sheet: sheet, Addr: addr, Text: fmt.Sprintf(format, a...)})
}

func addr(col, row int) string {
	s, _ := excelize.CoordinatesToCellName(col+1, row+1)
	return s
}

// Read reads a parameter book (spec 6). file is the name that goes into the
// origin of the values. A value that does not fit its column is kept as
// written and listed in Problems.
func Read(data []byte, file string, sc *schema.Set) (*Book, error) {
	src, err := sheet.Read(data)
	if err != nil {
		return nil, fmt.Errorf("%s を読めません: %v", file, err)
	}
	return fromSheets(src, file, sc, false), nil
}

// fromSheets makes the book of the sheets of a file. With layout, the rows
// are left out: the book tells which sheet is which table and where its
// columns are, and nothing else.
func fromSheets(src *sheet.Book, file string, sc *schema.Set, layout bool) *Book {
	b := &Book{File: file, Data: model.NewDataset("book"), Sheets: map[string]*SheetInfo{}, layout: layout}

	tables := map[string]*schema.Table{}
	for _, t := range sc.Tables {
		for _, n := range []string{t.Title.JA, t.Title.EN, t.Name} {
			if n != "" {
				tables[foldName(n)] = t
			}
		}
	}
	others := map[string]*mgmt{}
	for _, m := range mgmtSheets {
		others[foldName(m.title.JA)] = m
		others[foldName(m.title.EN)] = m
		for _, o := range m.old {
			others[foldName(o)] = m
		}
	}

	for i := range src.Sheets {
		s := &src.Sheets[i]
		name := foldName(s.Name)
		switch {
		case others[name] != nil:
			m := others[name]
			if b.Sheets[m.id] != nil {
				b.problemf(s.Name, "", "シート「%s」と同じ内容のシートなので、読みません（前の版の名前と今の名前の両方があるなど）。要る行を「%s」に移して、このシートを消してください", b.Sheets[m.id].Name, b.Sheets[m.id].Name)
				continue
			}
			b.readMgmt(s, m)
		case tables[name] != nil:
			t := tables[name]
			if b.Sheets[t.Name] != nil {
				b.problemf(s.Name, "", "シート「%s」と同じ表のシートです。このシートは読みません", b.Sheets[t.Name].Name)
				continue
			}
			b.readTable(s, t)
		default:
			b.Memo = append(b.Memo, s.Name)
		}
	}
	return b
}

// header finds the columns of a sheet by the text of the header row. names
// gives the internal name for a folded heading, was the internal name for a
// folded heading of a version before (nil = none). A column under a heading
// of before is read as its column of now; when the sheet has the heading of
// now too, that one is used, and the column under the old heading is not
// read (it is said so).
func (b *Book) header(s *sheet.Sheet, names, was map[string]string) (info *SheetInfo, free map[int]string) {
	info = &SheetInfo{Name: s.Name, Cols: map[string]int{}}
	free = map[int]string{}
	if len(s.Rows) == 0 {
		return info, free
	}
	now := map[string]string{} // the columns the sheet has under a heading of now, with that heading
	for _, h := range s.Rows[0] {
		if name, ok := names[foldName(strings.TrimSpace(h))]; ok && strings.TrimSpace(h) != "" {
			if _, dup := now[name]; !dup {
				now[name] = strings.TrimSpace(h)
			}
		}
	}
	for c, h := range s.Rows[0] {
		h = strings.TrimSpace(h)
		if h == "" {
			continue
		}
		info.Width = c + 1
		name, ok := names[foldName(h)]
		if old, before := was[foldName(h)]; !ok && before {
			if cur, both := now[old]; both {
				b.problemf(s.Name, addr(c, 0), "見出し「%s」は、列「%s」の前の見出しです。「%s」の列があるので、この列は読みません（値を「%s」の列に移して、この列を消してください）", h, cur, cur, cur)
				continue
			}
			if _, dup := info.Cols[old]; !dup {
				if info.Was == nil {
					info.Was = map[string]string{}
				}
				info.Was[old] = h
			}
			name, ok = old, true
		}
		if !ok {
			// Two columns of one heading cannot be told apart: the second is
			// not read, and it is said so (it was dropped without a word).
			if first, dup := info.Cols[freeCol(h)]; dup {
				b.problemf(s.Name, addr(c, 0), "見出し「%s」が 2 つあります。%s の列を使います", h, addr(first, 0))
				continue
			}
			free[c] = h
			info.Cols[freeCol(h)] = c
			info.Free = append(info.Free, h)
			continue
		}
		if first, dup := info.Cols[name]; dup {
			b.problemf(s.Name, addr(c, 0), "見出し「%s」が 2 つあります。%s の列を使います", h, addr(first, 0))
			continue
		}
		info.Cols[name] = c
	}
	info.Last = 1
	for r := 1; r < len(s.Rows); r++ {
		if !blank(s.Rows[r]) {
			info.Last = r + 1
		}
	}
	for _, row := range s.Rows {
		for c := len(row); c > info.Right; c-- {
			if strings.TrimSpace(row[c-1]) != "" {
				info.Right = c
				break
			}
		}
	}
	return info, free
}

// unread tells whether a sheet lacks the heading of a key column in its
// first row while it has rows: its rows cannot be told apart, so it is not
// read and not written (one problem instead of one for every row).
func (b *Book) unread(s *sheet.Sheet, info *SheetInfo, keys, titles []string) bool {
	var miss []string
	for i, k := range keys {
		if _, ok := info.Cols[k]; !ok {
			miss = append(miss, titles[i])
		}
	}
	if len(miss) == 0 || info.Last < 2 {
		return false
	}
	info.Unread = true
	b.problemf(s.Name, "", "1 行目に、行を見分ける列「%s」の見出しがありません（見出しは 1 行目に置きます）。このシートは読みません", strings.Join(miss, "」「"))
	return true
}

// errorValue tells whether a cell holds the error of a formula as Excel
// shows it ("#REF!").
func errorValue(v string) bool {
	switch strings.TrimSpace(v) {
	case "#NULL!", "#DIV/0!", "#VALUE!", "#REF!", "#NAME?", "#NUM!", "#N/A", "#SPILL!", "#CALC!", "#GETTING_DATA":
		return true
	}
	return false
}

// failed notes a cell whose formula gives an error. Its value is not used:
// "#REF!" is no value of the design, and an empty cell without a word would
// hide that the formula failed.
func (b *Book) failed(s *sheet.Sheet, c, r int, v string) {
	b.problemf(s.Name, addr(c, r), "数式の結果がエラーです（%s）。このセルは空として読みます。数式を直すか、値を書いてください", strings.TrimSpace(v))
}

// freeCol is the name in SheetInfo.Cols of a column the definition does not
// have, by its heading.
func freeCol(heading string) string { return "free:" + foldName(heading) }

func blank(row []string) bool {
	for _, v := range row {
		if strings.TrimSpace(v) != "" {
			return false
		}
	}
	return true
}

func at(row []string, c int) string {
	if c < 0 || c >= len(row) {
		return ""
	}
	return row[c]
}

func (b *Book) readTable(s *sheet.Sheet, t *schema.Table) {
	names, was := map[string]string{}, map[string]string{}
	for _, c := range t.Columns {
		for _, n := range []string{c.Title.JA, c.Title.EN, c.Name} {
			if n != "" {
				names[foldName(n)] = c.Name
			}
		}
		for _, n := range c.Was {
			was[foldName(n)] = c.Name
		}
	}
	info, free := b.header(s, names, was)
	b.Sheets[t.Name] = info
	titles := make([]string, len(t.Key))
	for i, k := range t.Key {
		titles[i] = k
		if c := t.Column(k); c != nil {
			titles[i] = c.Title.JA
		}
	}
	if b.unread(s, info, t.Key, titles) || b.layout {
		return
	}

	for r := 1; r < len(s.Rows); r++ {
		line := s.Rows[r]
		if blank(line) {
			continue
		}
		row := &model.Row{Table: t.Name, Cells: map[string]*model.Cell{}}
		row.Origins = []model.Origin{{Kind: "book", File: b.File, Sheet: s.Name, Addr: addr(0, r)}}
		for _, c := range t.Columns {
			ci, ok := info.Cols[c.Name]
			if !ok {
				continue
			}
			raw := at(line, ci)
			if strings.TrimSpace(raw) == "" {
				continue
			}
			if errorValue(raw) {
				b.failed(s, ci, r, raw)
				continue
			}
			cell := &model.Cell{List: c.List}
			cell.Origins = []model.Origin{{Kind: "book", File: b.File, Sheet: s.Name, Addr: addr(ci, r)}}
			for _, item := range split(c, raw) {
				v, err := c.Normalize(item)
				if err != nil {
					// The checks of the values tell about it again, by device (V-102 to V-104).
					b.Problems = append(b.Problems, Problem{Sheet: s.Name, Addr: addr(ci, r), Kind: "V-102", Text: err.Error()})
					v = strings.TrimSpace(item)
				}
				if v != "" {
					cell.Values = append(cell.Values, v)
				}
			}
			if len(cell.Values) > 0 {
				row.Cells[c.Name] = cell
			}
		}
		for _, k := range t.Key {
			row.Key = append(row.Key, model.KV{Name: k, Value: row.Get(k)})
		}
		for c := 0; c < len(line); c++ {
			if h, ok := free[c]; ok && strings.TrimSpace(line[c]) != "" {
				row.Extra = append(row.Extra, model.KV{Name: h, Value: strings.TrimSpace(line[c])})
			}
		}
		if !b.Data.Adopt(row) {
			first := b.Data.Tables[t.Name].Find(row.Key)
			b.Problems = append(b.Problems, Problem{Sheet: s.Name, Addr: addr(0, r), Kind: "V-105", Device: row.Get(t.DeviceColumn()),
				Text: fmt.Sprintf("%s の行と、行を見分ける列の値が同じです（%s）。この行は読みません", first.Origins[0].Addr, keyShown(t, row))})
		}
	}
}

// split gives the items of a cell: one for a plain column, the parts between
// the separators for a list column (Items).
func split(c *schema.Column, raw string) []string {
	if !c.List {
		return []string{raw}
	}
	return Items(raw)
}

// Items gives the values of a cell that holds several (a list column, the
// column 足すポート, the devices of an approval): the parts between commas
// (",", "，"), "、" and line breaks, trimmed, without the empty ones. It is
// the one function for that (sheet.Items).
func Items(raw string) []string { return sheet.Items(raw) }

func keyShown(t *schema.Table, r *model.Row) string {
	parts := make([]string, len(r.Key))
	for i, k := range r.Key {
		parts[i] = k.Value
	}
	return strings.Join(parts, " / ")
}

func (b *Book) readMgmt(s *sheet.Sheet, m *mgmt) {
	names := map[string]string{}
	for _, c := range m.cols {
		names[foldName(c.title.JA)] = c.name
		names[foldName(c.title.EN)] = c.name
	}
	for _, h := range goneCols[m] {
		names[foldName(h)] = "gone:" + foldName(h)
	}
	info, _ := b.header(s, names, nil)
	b.Sheets[m.id] = info
	keys := mgmtKeys[m.id]
	titles := make([]string, len(keys))
	for i, k := range keys {
		titles[i] = m.cols[m.col(k)].title.JA
	}
	if b.unread(s, info, keys, titles) || b.layout {
		return
	}
	row := 0
	get := func(line []string, name string) string {
		ci, ok := info.Cols[name]
		if !ok {
			return ""
		}
		v := strings.TrimSpace(at(line, ci))
		// The columns the tool writes for people to read are not looked at.
		if errorValue(v) {
			if name != "now" && name != "basis" {
				b.failed(s, ci, row, v)
			}
			return ""
		}
		return v
	}
	for r := 1; r < len(s.Rows); r++ {
		line := s.Rows[r]
		if blank(line) {
			continue
		}
		row = r
		switch m {
		case deviceSheet:
			d := DeviceMap{get(line, "old_host"), get(line, "old_vendor"), get(line, "new_host"), get(line, "new_vendor"),
				get(line, "new_model"), get(line, "note"), r + 1, false}
			if d.NewHost == "-" {
				d.NewHost, d.Out = "", true
			}
			if d.OldHost == "" {
				b.problemf(s.Name, addr(0, r), "旧ホスト名が空です。この行は使いません")
				continue
			}
			b.Devices = append(b.Devices, d)
		case ifSheet:
			f := IfMap{NewHost: get(line, "new_host"), OldIf: get(line, "old_if"), NewIf: get(line, "new_if"), Basis: get(line, "basis"), Row: r + 1,
				OldHost: get(line, "old_host"), Now: get(line, "now"), AddPorts: get(line, "add_ports")}
			if f.NewHost == "" || f.OldIf == "" {
				b.problemf(s.Name, addr(0, r), "新ホスト名か旧 IF 名が空です。この行は使いません")
				continue
			}
			b.Ifs = append(b.Ifs, f)
		case commonSheet:
			b.Common = append(b.Common, Common{get(line, "scope"), get(line, "table"), get(line, "column"), get(line, "value"), r + 1})
		}
	}
}
