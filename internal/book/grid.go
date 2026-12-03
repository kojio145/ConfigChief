package book

import (
	"fmt"
	"io"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Grid is one sheet to write: a header row and the value rows, all as text.
type Grid struct {
	Name    string
	Header  []string
	Rows    [][]string
	Notes   map[int]string   // column index → comment on the header cell
	Choices map[int][]string // column index → values of the drop-down list
	// Paint, if set, colours the cells of the value rows: Paint[r][c] is
	// for Rows[r][c] (the zero Paint = none). It may be shorter than Rows
	// and a row of it shorter than the row.
	Paint [][]Paint
}

// Paint is how a cell is coloured: the fill and the colour of the text as
// "RRGGBB" ("" = as the sheet has it), and bold text.
type Paint struct {
	Fill, Ink string
	Bold      bool
}

// fixedTime goes into the document properties so that the same grids always
// give the same bytes (the tool's rule: same input, same output).
const fixedTime = "2000-01-01T00:00:00Z"

// maxChoiceLen is Excel's limit for the comma-joined values of an inline
// drop-down list.
const maxChoiceLen = 255

// WriteGrids writes the grids as one xlsx file.
//
// Every cell is written as a string with the text format, so that Excel shows
// "0010", "1/2" or "1e5" as typed and does not turn what the user types later
// into a number or a date. The header row is frozen and gets a filter.
func WriteGrids(w io.Writer, grids []Grid) error {
	if len(grids) == 0 {
		return fmt.Errorf("書き出すシートがありません")
	}
	f := excelize.NewFile()
	defer f.Close()

	st, err := newStyles(f)
	if err != nil {
		return err
	}
	// The styles of painted cells come after the others: a report without
	// colours is the file it was.
	paints, err := paintStyles(f, grids)
	if err != nil {
		return err
	}
	for gi, g := range grids {
		if gi == 0 {
			err = f.SetSheetName("Sheet1", g.Name)
		} else {
			_, err = f.NewSheet(g.Name)
		}
		if err != nil {
			return fmt.Errorf("シート「%s」を作れませんでした（%v）", g.Name, err)
		}
		if err = putFrame(f, g, st); err != nil {
			return err
		}
	}
	if err = f.SetDocProps(&excelize.DocProperties{Creator: "ConfigChief", Created: fixedTime, Modified: fixedTime}); err != nil {
		return err
	}
	// The rows go in as text of their own (rows.go): handing some hundred
	// thousand cells to the library one by one takes seconds (spec 16).
	frame, err := f.WriteToBuffer()
	if err != nil {
		return err
	}
	return fillRows(w, frame.Bytes(), grids, st.text, paints)
}

// paintStyles makes a style for each Paint the grids use, in the order they
// are first used, so that the same grids give the same file.
func paintStyles(f *excelize.File, grids []Grid) (map[Paint]int, error) {
	out := map[Paint]int{}
	for _, g := range grids {
		for _, row := range g.Paint {
			for _, p := range row {
				if _, ok := out[p]; ok || p == (Paint{}) {
					continue
				}
				st := &excelize.Style{NumFmt: 49}
				if p.Fill != "" {
					st.Fill = excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{p.Fill}}
				}
				if p.Ink != "" || p.Bold {
					st.Font = &excelize.Font{Color: p.Ink, Bold: p.Bold}
				}
				id, err := f.NewStyle(st)
				if err != nil {
					return nil, err
				}
				out[p] = id
			}
		}
	}
	return out, nil
}

// styles are the cell styles of a sheet the tool writes.
type styles struct {
	text int // the text format
	head int // the header row
}

// str writes a text into a cell of a file the library holds, as the rows of
// a new book are written (rows.go): the library puts the text into the file
// as it is, so a text like "_x000D_" would read as the character of that
// number, and a control character would become another one without a word
// (spec 14.30: D8, D9). guard writes both so that they read back the same.
func (st styles) str(f *excelize.File, sheet, cell, v string) error {
	return f.SetCellStr(sheet, cell, guard(v))
}

// xmlChar tells whether XML 1.0 can hold the character.
func xmlChar(r rune) bool {
	return r == '\t' || r == '\n' || r == '\r' || r >= 0x20 && r <= 0xD7FF || r >= 0xE000 && r <= 0xFFFD || r >= 0x10000 && r <= 0x10FFFF
}

// hasControl tells whether a text has a character XML 1.0 cannot hold.
func hasControl(s string) bool {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c < 0x20 && c != '\t' && c != '\n' && c != '\r' {
			return true
		}
	}
	// U+FFFE and U+FFFF, the two others, begin with EF BF.
	return strings.Contains(s, "\uFFFE") || strings.Contains(s, "\uFFFF")
}

func newStyles(f *excelize.File) (styles, error) {
	text, err := f.NewStyle(&excelize.Style{NumFmt: 49})
	if err != nil {
		return styles{}, err
	}
	head, err := f.NewStyle(&excelize.Style{
		NumFmt: 49,
		Font:   &excelize.Font{Bold: true},
		Fill:   excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"D9E1F2"}},
	})
	return styles{text, head}, err
}

// putGrid fills an empty sheet of the name of the grid.
func putGrid(f *excelize.File, g Grid, st styles) (err error) {
	if err = putFrame(f, g, st); err != nil || len(g.Header) == 0 {
		return err
	}
	for r, row := range g.Rows {
		for c, v := range row {
			if v == "" {
				continue
			}
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			if err = st.str(f, g.Name, cell, v); err != nil {
				return err
			}
		}
	}
	return nil
}

// putFrame gives an empty sheet of the name of the grid everything but its
// rows: the headings, the formats, the filter over the rows to come, the
// comments and the lists to choose from.
func putFrame(f *excelize.File, g Grid, st styles) (err error) {
	if len(g.Header) == 0 {
		return nil
	}
	lastCol, _ := excelize.ColumnNumberToName(len(g.Header))
	// The text format on whole columns covers the rows the user adds.
	if err = f.SetColStyle(g.Name, "A:"+lastCol, st.text); err != nil {
		return err
	}
	for c, v := range g.Header {
		cell, _ := excelize.CoordinatesToCellName(c+1, 1)
		if err = f.SetCellStr(g.Name, cell, v); err != nil {
			return err
		}
	}
	if err = f.SetCellStyle(g.Name, "A1", lastCol+"1", st.head); err != nil {
		return err
	}
	if err = f.SetPanes(g.Name, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); err != nil {
		return err
	}
	if err = f.AutoFilter(g.Name, fmt.Sprintf("A1:%s%d", lastCol, len(g.Rows)+1), nil); err != nil {
		return err
	}
	for c := 0; c < len(g.Header); c++ {
		col, _ := excelize.ColumnNumberToName(c + 1)
		if note := g.Notes[c]; note != "" {
			if err = f.AddComment(g.Name, excelize.Comment{Cell: col + "1", Author: "ConfigChief", Text: note}); err != nil {
				return err
			}
		}
		if list := g.Choices[c]; len(list) > 0 {
			n := len(list) - 1
			for _, s := range list {
				n += len(s)
			}
			if n > maxChoiceLen {
				return fmt.Errorf("シート「%s」の %s 列: 選択肢が長すぎます（Excel の上限 %d 文字）", g.Name, col, maxChoiceLen)
			}
			dv := excelize.NewDataValidation(true)
			dv.SetSqref(fmt.Sprintf("%s2:%s1048576", col, col))
			if err = dv.SetDropList(list); err != nil {
				return err
			}
			if err = f.AddDataValidation(g.Name, dv); err != nil {
				return err
			}
		}
	}
	return nil
}
