package sheet

import (
	"reflect"
	"strings"
	"testing"
)

// The fixes of the review of 2026-12-01 (spec 14.30).

// D8: "_xHHHH_" is the character of that number, "_x005F_" a plain "_".
func TestUnescape(t *testing.T) {
	for in, want := range map[string]string{
		"plain":                     "plain",
		"port_x005F_xe01f_up":       "port_xe01f_up",
		"_x005F_x000D_":             "_x000D_",
		"a_x005F_x005F_b":           "a_x005F_b",
		"line_x000D_":               "line\r",
		"bell_x0007_":               "bell\a",
		"x_x00E9_":                  "xé",
		"_xD83D__xDE00_":            "😀",
		"_xZZZZ_ _x12_ port_x_up _": "_xZZZZ_ _x12_ port_x_up _",
		"_x005F_":                   "_",
		"__x0041__":                 "_A_",
	} {
		if got := Unescape(in); got != want {
			t.Errorf("Unescape(%q) = %q, want %q", in, got, want)
		}
	}
}

// D8, D9: the reader gives the texts of an xlsx file as Excel shows them: an
// escaped character, and the error of a formula (not an empty cell).
func TestXLSXEscapesAndErrors(t *testing.T) {
	data := buildZip(
		[2]string{"[Content_Types].xml", `<?xml version="1.0"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`},
		[2]string{"_rels/.rels", `<?xml version="1.0"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		[2]string{"xl/workbook.xml", `<?xml version="1.0"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="一覧" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		[2]string{"xl/_rels/workbook.xml.rels", `<?xml version="1.0"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/sharedStrings" Target="sharedStrings.xml"/></Relationships>`},
		[2]string{"xl/sharedStrings.xml", `<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><si><t>port_x005F_xe01f_up</t></si><si><r><t>two_x000A_</t></r><r><t>lines</t></r></si></sst>`},
		[2]string{"xl/worksheets/sheet1.xml", `<?xml version="1.0"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>` +
			`<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="C1" t="inlineStr"><is><t>_x005F_x0041_</t></is></c></row>` +
			`<row r="2"><c r="A2" t="e"><f>1/0</f><v>#DIV/0!</v></c><c r="B2" t="str"><f>"a"</f><v>bell_x0007_</v></c><c r="C2" t="e"><v>#REF!</v></c></row>` +
			`</sheetData></worksheet>`},
	)
	b, err := Read(data)
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"port_xe01f_up", "two\nlines", "_x0041_"}, {"#DIV/0!", "bell\a", "#REF!"}}
	if !reflect.DeepEqual(b.Sheets[0].Rows, want) {
		t.Errorf("rows %q, want %q", b.Sheets[0].Rows, want)
	}
	if got := XLSXSheets(data); !reflect.DeepEqual(got, map[string]string{"一覧": "xl/worksheets/sheet1.xml"}) {
		t.Errorf("the parts of the sheets: %v", got)
	}
	if XLSXSheets([]byte("a,b\n")) != nil {
		t.Error("a text has parts")
	}
}

// U-11: an empty line of a CSV file is a row: the numbers of the rows are
// the numbers of the lines.
func TestCSVKeepsEmptyLines(t *testing.T) {
	for _, text := range []string{
		"host,ip\n\nrt-a01,192.0.2.1\n\n\nrt-a02,\"192.0.2.2\"\n",
		"host,ip\r\n\r\nrt-a01,192.0.2.1\r\n\r\n\r\nrt-a02,\"192.0.2.2\"\r\n\r\n",
	} {
		b, err := Read([]byte(text))
		if err != nil {
			t.Fatal(err)
		}
		want := [][]string{{"host", "ip"}, {}, {"rt-a01", "192.0.2.1"}, {}, {}, {"rt-a02", "192.0.2.2"}}
		if !reflect.DeepEqual(b.Sheets[0].Rows, want) {
			t.Errorf("%q: rows %q, want %q", text, b.Sheets[0].Rows, want)
		}
	}
	// A field over several lines is one row, as Excel shows it.
	b, err := Read([]byte("a,\"two\nlines\"\n\nb,c\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := [][]string{{"a", "two\nlines"}, {}, {"b", "c"}}; !reflect.DeepEqual(b.Sheets[0].Rows, want) {
		t.Errorf("rows %q, want %q", b.Sheets[0].Rows, want)
	}
}

// U-12: the one function that parts the values of a cell.
func TestItems(t *testing.T) {
	if got := strings.Join(Items(" a, b、c，d\ne\r\n , f "), "|"); got != "a|b|c|d|e|f" {
		t.Errorf("%q", got)
	}
	if len(Items("")) != 0 || len(Items(" , 、")) != 0 {
		t.Error("an empty cell has an item")
	}
}
