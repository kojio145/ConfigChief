package sheet

import (
	"reflect"
	"testing"
)

// An .xls file laid out the way Excel saves one (spec 14.31.7), made here by
// hand: the records Excel puts around the cells (who wrote it, the fonts, the
// styles, the index of the rows, the view of the window) are passed over,
// and the cells read as Excel shows them. The texts are in the table of the
// strings (SST); one typed with the Japanese input has its reading after it.
func excelXLS() []byte {
	// The reading of a text (ExtRst): the reader passes over it by its size.
	reading := cat(u16(1), u16(10), make([]byte, 10))
	jp := []rune("本社の機器")
	strs := [][]byte{
		xlStr("hostname", 2), xlStr("address", 2), xlStr("note", 2),
		xlStr("rt-a01", 2), xlStr("192.0.2.1", 2),
		cat(u16(len(jp)), []byte{0x05}, u32(uint32(len(reading))), utf16le(string(jp)), reading),
		xlStr("rt-a02", 2), xlStr("192.0.2.2", 2),
	}
	sst := cat(u32(uint32(len(strs)+1)), u32(uint32(len(strs))))
	for _, s := range strs {
		sst = cat(sst, s)
	}
	row := func(r, last int) []byte {
		return rec(0x0208, u16(r), u16(0), u16(last), u16(0x00FF), u16(0), u16(0), u16(0x0100), u16(0x000F))
	}
	sheet := cat(
		bof(0x0600, 0x0010),
		rec(0x020B, u32(0), u32(0), u32(3), u32(0)),         // INDEX
		rec(0x000D, u16(1)),                                 // CALCMODE
		rec(0x0055, u16(8)),                                 // DEFCOLWIDTH
		rec(0x0200, u32(0), u32(3), u16(0), u16(4), u16(0)), // DIMENSIONS
		row(0, 3), row(1, 4), row(2, 4),
		rec(0x00FD, cellHdr(0, 0, 15), u32(0)),
		rec(0x00FD, cellHdr(0, 1, 15), u32(1)),
		rec(0x00FD, cellHdr(0, 2, 15), u32(2)),
		rec(0x00FD, cellHdr(1, 0, 15), u32(3)),
		rec(0x00FD, cellHdr(1, 1, 15), u32(4)),
		rec(0x00FD, cellHdr(1, 2, 15), u32(5)),
		rec(0x027E, cellHdr(1, 3, 15), u32(rkInt(1500, false))),
		rec(0x00FD, cellHdr(2, 0, 15), u32(6)),
		rec(0x00FD, cellHdr(2, 1, 15), u32(7)),
		rec(0x00BE, u16(2), u16(2), u16(15), u16(15), u16(3)),                                // MULBLANK: two cells with a format and no value
		rec(0x00D7, u32(0), u16(0), u16(0), u16(0)),                                          // DBCELL
		rec(0x023E, u16(0x06B6), u16(0), u16(0), u16(64), make([]byte, 10)),                  // WINDOW2
		rec(0x001D, []byte{3}, u16(0), u16(0), u16(0), u16(1), u16(0), u16(0), []byte{0, 0}), // SELECTION
		rec(0x00EF, u16(0), u16(0), u16(0)),                                                  // PHONETIC
		rec(0x000A),
	)
	globals := func(off uint32) []byte {
		g := cat(
			bof(0x0600, 0x0005),
			rec(0x00E1, u16(1200)), // INTERFACEHDR
			rec(0x005C, xlStr("sample-user", 2), make([]byte, 98)), // WRITEACCESS
			rec(0x0042, u16(1200)),                                 // CODEPAGE
			rec(0x0161, u16(0)),                                    // DSF
			rec(0x013D, u16(1)),                                    // TABID
			rec(0x003D, u16(0), u16(0), u16(20000), u16(12000), u16(0x38), u16(0), u16(0), u16(1), u16(600)), // WINDOW1
			rec(0x0022, u16(0)), // DATEMODE
		)
		for i := 0; i < 4; i++ {
			g = cat(g, rec(0x0031, u16(220), u16(0), u16(0x7FFF), u16(400), u16(0), []byte{0, 0, 128, 0}, xlStr("Yu Gothic", 1))) // FONT
		}
		for i := 0; i < 16; i++ {
			g = cat(g, xfRec(0)) // the 15 styles Excel begins with, and the cells
		}
		g = cat(g,
			rec(0x0293, u16(0x8000), []byte{0, 0xFF}), // STYLE
			rec(0x0085, u32(off), []byte{0, 0}, xlStr("機器一覧", 1)),
			rec(0x008C, u16(81), u16(81)), // COUNTRY
			rec(0x00FC, sst),
			rec(0x00FF, u16(8), u32(0), u16(0), u16(0)), // EXTSST
			rec(0x000A),
		)
		return g
	}
	return cat(globals(uint32(len(globals(0)))), sheet)
}

func TestXLSAsExcelWritesIt(t *testing.T) {
	for _, shift := range []uint{9, 12} {
		b := mustRead(t, buildCFB(shift, cfbStream{"Workbook", excelXLS()}, cfbStream{"\x05SummaryInformation", []byte("x")}, cfbStream{"\x05DocumentSummaryInformation", []byte("y")}), "xls")
		if len(b.Warnings) != 0 {
			t.Errorf("warnings: %q", b.Warnings)
		}
		if got := sheetNames(b); !reflect.DeepEqual(got, []string{"機器一覧"}) {
			t.Fatalf("sheets = %q", got)
		}
		checkRows(t, b.Sheets[0], [][]string{
			{"hostname", "address", "note"},
			{"rt-a01", "192.0.2.1", "本社の機器", "1500"},
			{"rt-a02", "192.0.2.2"},
		})
	}
}
