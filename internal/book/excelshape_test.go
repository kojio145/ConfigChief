package book

import (
	"archive/zip"
	"bytes"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/model"
	"github.com/kojio145/configchief/internal/sheet"
)

// A book in the shape Excel saves it in, made here by hand (spec 14.31.7):
// the library the tool writes with gives another shape, and a book a person
// saved in Excel is what the tool reads most. What is like Excel:
//
//   - every text is a shared string (t="s"), with count and uniqueCount;
//   - a text typed with the Japanese input has its reading beside it
//     (<rPh>), and a text of two formats is kept in runs (<r>);
//   - a text with a blank at its end has xml:space="preserve";
//   - a line end typed in a cell is written "_x000D_" + "\n", and a text that
//     looks like such a piece has "_x005F_" before it;
//   - the parts begin with the declaration and a line end, the sheets carry
//     the names of other namespaces (mc:Ignorable, x14ac:dyDescent), the
//     rows have spans.
//
// With a prefix, every element of the main namespace is written with it
// (<x:worksheet xmlns:x="…">), the shape other programs that write xlsx
// give. No theme part is made: nothing here reads one.

const (
	nsMain = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
	nsRel  = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	xmlTop = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\r\n"
)

// shape says what excelShape writes beside the cells.
type shape struct {
	prefix string // "" = the main namespace without a prefix, as Excel
	// raw: "sheet!A1" → what stands between <si> and </si> for the text of
	// that cell, in the place of the plain text (the elements without a
	// prefix; excelShape adds it).
	raw map[string]string
	// unused: strings no cell uses, at the end of the shared strings (what
	// stands between <si> and </si>).
	unused []string
}

// excelText writes a text the way Excel keeps it in a shared string.
func excelText(s string) string {
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case coded(s[i:]):
			sb.WriteString("_x005F_")
		case c == '\r' || c < 0x20 && c != '\n' && c != '\t':
			fmt.Fprintf(&sb, "_x%04X_", c)
		case c == '&':
			sb.WriteString("&amp;")
		case c == '<':
			sb.WriteString("&lt;")
		case c == '>':
			sb.WriteString("&gt;")
		default:
			sb.WriteByte(c)
		}
	}
	return sb.String()
}

func excelAttr(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

// prefixed puts the prefix before every element name of a piece of XML
// written without one.
func prefixed(xmlText, prefix string) string {
	if prefix == "" {
		return xmlText
	}
	var sb strings.Builder
	for i := 0; i < len(xmlText); i++ {
		sb.WriteByte(xmlText[i])
		if xmlText[i] != '<' || i+1 >= len(xmlText) {
			continue
		}
		switch next := xmlText[i+1]; {
		case next == '/':
			sb.WriteString("/" + prefix + ":")
			i++
		case next != '?' && next != '!':
			sb.WriteString(prefix + ":")
		}
	}
	return sb.String()
}

// excelShape gives the cells of a book (as the tool reads them) in a file of
// the shape Excel saves. The first row of each sheet is the heading row.
func excelShape(t *testing.T, data []byte, sh shape) []byte {
	t.Helper()
	src, err := sheet.Read(data)
	must(t, err)
	root := func(name, attrs string) string {
		if sh.prefix == "" {
			return fmt.Sprintf(`<%s xmlns="%s"%s>`, name, nsMain, attrs)
		}
		return fmt.Sprintf(`<%s:%s xmlns:%s="%s"%s>`, sh.prefix, name, sh.prefix, nsMain, attrs)
	}
	end := func(name string) string {
		if sh.prefix == "" {
			return "</" + name + ">"
		}
		return "</" + sh.prefix + ":" + name + ">"
	}

	var strs []string // what stands between <si> and </si>
	index := map[string]int{}
	count := 0
	str := func(inner string) int {
		count++
		if i, ok := index[inner]; ok {
			return i
		}
		index[inner] = len(strs)
		strs = append(strs, inner)
		return len(strs) - 1
	}
	parts := [][2]string{}
	var wbSheets, wbRels, types strings.Builder
	for si, s := range src.Sheets {
		var body strings.Builder
		width := 0
		for _, row := range s.Rows {
			width = max(width, len(row))
		}
		for r, row := range s.Rows {
			if len(row) == 0 {
				continue
			}
			fmt.Fprintf(&body, `<row r="%d" spans="1:%d" x14ac:dyDescent="0.4">`, r+1, width)
			for c, v := range row {
				if v == "" {
					continue
				}
				ref := addr(c, r)
				inner, ok := sh.raw[s.Name+"!"+ref]
				if !ok {
					space := ""
					if strings.TrimSpace(v) != v {
						space = ` xml:space="preserve"`
					}
					inner = "<t" + space + ">" + excelText(v) + `</t><phoneticPr fontId="1"/>`
				}
				style := 1 // text
				if r == 0 {
					style = 2
				}
				fmt.Fprintf(&body, `<c r="%s" s="%d" t="s"><v>%d</v></c>`, ref, style, str(inner))
			}
			body.WriteString("</row>")
		}
		ws := xmlTop + root("worksheet", ` xmlns:r="`+nsRel+`" xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006" mc:Ignorable="x14ac" xmlns:x14ac="http://schemas.microsoft.com/office/spreadsheetml/2009/9/ac"`) +
			prefixed(fmt.Sprintf(`<dimension ref="A1:%s"/><sheetViews><sheetView workbookViewId="0"/></sheetViews><sheetFormatPr defaultRowHeight="18.75" x14ac:dyDescent="0.4"/><sheetData>%s</sheetData><phoneticPr fontId="1"/><pageMargins left="0.7" right="0.7" top="0.75" bottom="0.75" header="0.3" footer="0.3"/>`,
				addr(max(width-1, 0), max(len(s.Rows)-1, 0)), body.String()), sh.prefix) + end("worksheet")
		parts = append(parts, [2]string{fmt.Sprintf("xl/worksheets/sheet%d.xml", si+1), ws})
		fmt.Fprintf(&wbSheets, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, excelAttr(s.Name), si+1, si+1)
		fmt.Fprintf(&wbRels, `<Relationship Id="rId%d" Type="%s/worksheet" Target="worksheets/sheet%d.xml"/>`, si+1, nsRel, si+1)
		fmt.Fprintf(&types, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, si+1)
	}
	strs = append(strs, sh.unused...)
	var sst strings.Builder
	sst.WriteString(xmlTop + root("sst", fmt.Sprintf(` count="%d" uniqueCount="%d"`, count, len(strs))))
	for _, inner := range strs {
		sst.WriteString(prefixed("<si>"+inner+"</si>", sh.prefix))
	}
	sst.WriteString(end("sst"))
	n := len(src.Sheets)
	styles := xmlTop + root("styleSheet", "") + prefixed(
		`<fonts count="2"><font><sz val="11"/><name val="Yu Gothic"/><family val="2"/><charset val="128"/><scheme val="minor"/></font><font><sz val="6"/><name val="Yu Gothic"/><family val="2"/><charset val="128"/><scheme val="minor"/></font></fonts>`+
			`<fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills>`+
			`<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>`+
			`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"><alignment vertical="center"/></xf></cellStyleXfs>`+
			`<cellXfs count="3"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"><alignment vertical="center"/></xf>`+
			`<xf numFmtId="49" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"><alignment vertical="center"/></xf>`+
			`<xf numFmtId="49" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"><alignment vertical="center" wrapText="1"/></xf></cellXfs>`+
			`<cellStyles count="1"><cellStyle name="標準" xfId="0" builtinId="0"/></cellStyles><dxfs count="0"/>`, sh.prefix) + end("styleSheet")
	workbook := xmlTop + root("workbook", ` xmlns:r="`+nsRel+`"`) + prefixed(
		`<fileVersion appName="xl" lastEdited="7" lowestEdited="7" rupBuild="10000"/><workbookPr defaultThemeVersion="166925"/><bookViews><workbookView xWindow="0" yWindow="0" windowWidth="20000" windowHeight="12000"/></bookViews><sheets>`+
			wbSheets.String()+`</sheets><calcPr calcId="191029"/>`, sh.prefix) + end("workbook")
	parts = append([][2]string{
		{"[Content_Types].xml", xmlTop + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` + types.String() +
			`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` +
			`<Override PartName="/xl/sharedStrings.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sharedStrings+xml"/>` +
			`<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>` +
			`<Override PartName="/docProps/app.xml" ContentType="application/vnd.openxmlformats-officedocument.extended-properties+xml"/></Types>`},
		{"_rels/.rels", xmlTop + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId3" Type="` + nsRel + `/extended-properties" Target="docProps/app.xml"/>` +
			`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/>` +
			`<Relationship Id="rId1" Type="` + nsRel + `/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", workbook},
		{"xl/_rels/workbook.xml.rels", xmlTop + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + wbRels.String() +
			fmt.Sprintf(`<Relationship Id="rId%d" Type="%s/styles" Target="styles.xml"/><Relationship Id="rId%d" Type="%s/sharedStrings" Target="sharedStrings.xml"/></Relationships>`, n+1, nsRel, n+2, nsRel)},
	}, parts...)
	parts = append(parts,
		[2]string{"xl/styles.xml", styles},
		[2]string{"xl/sharedStrings.xml", sst.String()},
		[2]string{"docProps/core.xml", xmlTop + `<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"><dc:creator>sample-user</dc:creator><cp:lastModifiedBy>sample-user</cp:lastModifiedBy><dcterms:created xsi:type="dcterms:W3CDTF">2000-01-01T00:00:00Z</dcterms:created><dcterms:modified xsi:type="dcterms:W3CDTF">2000-01-01T00:00:00Z</dcterms:modified></cp:coreProperties>`},
		[2]string{"docProps/app.xml", xmlTop + `<Properties xmlns="http://schemas.openxmlformats.org/officeDocument/2006/extended-properties"><Application>Microsoft Excel</Application><DocSecurity>0</DocSecurity><AppVersion>16.0300</AppVersion></Properties>`},
	)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, p := range parts {
		w, err := zw.Create(p[0])
		must(t, err)
		_, err = w.Write([]byte(p[1]))
		must(t, err)
	}
	must(t, zw.Close())
	return buf.Bytes()
}

// oddData is a device with interfaces that have the descriptions given (name
// → description).
func oddData(host string, texts map[string]string) *model.Dataset {
	d := model.NewDataset("old")
	put(d, "devices", kv("hostname", host), "vendor", "cisco_ios")
	var names []string
	for name := range texts {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		put(d, "interfaces", kv("device", host, "name", name), "enabled", "true", "mtu", "1500", "description", texts[name])
	}
	return d
}

// excelShapes are the two shapes every test of this file goes through.
var excelShapes = []struct{ name, prefix string }{{"excel", ""}, {"prefixed", "x"}}

// A book in the shape of Excel reads as the book it was made from.
func TestExcelShapedBookReads(t *testing.T) {
	sc := defs(t)
	d := sampleData()
	put(d, "users", kv("device", "rt-a01", "name", "sample-admin"), "secret", "sample-pass-1")
	plain, _ := mustUpdate(t, nil, sc, "ja", Change{Data: d})
	want := flat(mustRead(t, plain, sc).Data)
	for _, s := range excelShapes {
		t.Run(s.name, func(t *testing.T) {
			data := excelShape(t, plain, shape{prefix: s.prefix})
			bk := mustRead(t, data, sc)
			for _, p := range bk.Problems {
				t.Errorf("problem: %s", p)
			}
			got := flat(bk.Data)
			if fmt.Sprint(got) != fmt.Sprint(want) {
				t.Errorf("the book reads\n%v\nwant\n%v", got, want)
			}
			// The table of the screen reads the same cells.
			es := editSheet(t, data, "interfaces")
			if _, v := cellOf(t, es, "GigabitEthernet0/0", "description"); v != "to sample-wan" {
				t.Errorf("the description reads %q", v)
			}
		})
	}
}

// The secrets of a book in the shape of Excel are taken out of every part:
// the text of the cell, its reading (<rPh>), a text kept in runs, and a
// string no cell uses.
func TestExcelShapedBookIsMasked(t *testing.T) {
	sc := defs(t)
	d := sampleData()
	put(d, "devices", kv("hostname", "rt-a02"), "vendor", "cisco_ios", "enable_secret", "Zx9-enable-Q1")
	put(d, "users", kv("device", "rt-a01", "name", "sample-admin"), "secret", "Us3r-first-K7")
	put(d, "users", kv("device", "rt-a01", "name", "sample-oper"), "secret", "Us3r-runs-W4")
	plain, _ := mustUpdate(t, nil, sc, "ja", Change{Data: d})
	users := editSheet(t, plain, "users")
	ci := users.Columns[users.index("secret")].Col
	first, _ := cellOf(t, users, "sample-admin", "secret")
	runs, _ := cellOf(t, users, "sample-oper", "secret")
	for _, s := range excelShapes {
		t.Run(s.name, func(t *testing.T) {
			data := excelShape(t, plain, shape{prefix: s.prefix,
				raw: map[string]string{
					// Typed with the Japanese input: the reading is kept.
					users.Name + "!" + addr(ci, first.Row-1): `<t>Us3r-first-K7</t><rPh sb="0" eb="4"><t>Us3r-first-K7</t></rPh><phoneticPr fontId="1"/>`,
					// A part of the text in another format: two runs.
					users.Name + "!" + addr(ci, runs.Row-1): `<r><t>Us3r-</t></r><r><rPr><b/><sz val="11"/></rPr><t>runs-W4</t></r><phoneticPr fontId="1"/>`,
				},
				unused: []string{`<t>Us3r-old-J8</t><phoneticPr fontId="1"/>`},
			})
			es := editSheet(t, data, "users")
			if _, v := cellOf(t, es, "sample-oper", "secret"); v != "Us3r-runs-W4" {
				t.Fatalf("the text in runs reads %q", v)
			}
			out, taken, err := MaskSecrets(data, editFile, sc, "ja")
			must(t, err)
			if strings.Join(taken, " ") != "Zx9-enable-Q1 Us3r-first-K7 Us3r-runs-W4" {
				t.Errorf("taken %q", taken)
			}
			for _, secret := range []string{"Zx9-enable-Q1", "Us3r-first-K7", "Us3r-old-J8", "runs-W4"} {
				if parts := zipHas(t, out, secret); len(parts) > 0 {
					t.Errorf("%s is still in %v", secret, parts)
				}
			}
			es = editSheet(t, out, "users")
			for _, name := range []string{"sample-admin", "sample-oper"} {
				if _, v := cellOf(t, es, name, "secret"); v != SecretMask {
					t.Errorf("the password of %s reads %q", name, v)
				}
			}
			bk := mustRead(t, out, sc)
			for _, p := range bk.Problems {
				t.Errorf("problem: %s", p)
			}
			if got := bk.Data.Tables["interfaces"].Rows[0].Get("description"); got != "to sample-wan" {
				t.Errorf("the description reads %q", got)
			}
			if got := bk.Data.Tables["devices"].Rows[0].Get("banner"); got != "sample line 1\nsample line 2" {
				t.Errorf("the banner reads %q", got)
			}
			again, _, err := MaskSecrets(data, editFile, sc, "ja")
			must(t, err)
			if !bytes.Equal(out, again) {
				t.Error("the same book gives other bytes the second time")
			}
		})
	}
}

// The texts Excel writes with "_xHHHH_" read as Excel shows them, and are
// the same after the tool wrote the book: by a save of the table of the
// screen (another cell, and the cell itself) and by an update that adds rows.
func TestExcelShapedOddTextsGoRound(t *testing.T) {
	sc := defs(t)
	texts := map[string]string{
		"GigabitEthernet0/0": "line 1\r\nline 2", // Alt+Enter in a book that came from another program
		"GigabitEthernet0/1": "_x000D_",          // typed as it is
		"GigabitEthernet0/2": "port_xe01f_up",
		"GigabitEthernet0/3": "a_x005F_b",
		"GigabitEthernet0/4": "ring\a",
		"GigabitEthernet0/5": " blank at both ends ",
		"GigabitEthernet0/6": "a < b & c > d",
	}
	d := oddData("rt-a01", texts)
	plain, _ := mustUpdate(t, nil, sc, "ja", Change{Data: d})
	check := func(t *testing.T, what string, data []byte) {
		t.Helper()
		bk := mustRead(t, data, sc)
		for _, p := range bk.Problems {
			t.Errorf("%s: problem: %s", what, p)
		}
		n := 0
		for _, r := range bk.Data.Tables["interfaces"].Rows {
			want, ok := texts[r.Get("name")]
			if !ok || r.Get("device") != "rt-a01" {
				continue
			}
			n++
			if got := r.Get("description"); got != strings.TrimSpace(want) && got != want {
				t.Errorf("%s: %s reads %q, want %q", what, r.Get("name"), got, want)
			}
		}
		if n != len(texts) {
			t.Errorf("%s: %d rows of rt-a01, want %d", what, n, len(texts))
		}
	}
	for _, s := range excelShapes {
		t.Run(s.name, func(t *testing.T) {
			data := excelShape(t, plain, shape{prefix: s.prefix})
			if s.prefix == "" && len(zipHas(t, data, "line 1_x000D_\nline 2")) == 0 || len(zipHas(t, data, "_x005F_x000D_")) == 0 {
				t.Fatal("the test does not make what it is about: the texts are not written the way Excel writes them")
			}
			check(t, "as saved in Excel", data)

			// A save of the table: another cell of a row, then an odd cell.
			es := editSheet(t, data, "interfaces")
			row, old := cellOf(t, es, "GigabitEthernet0/2", "mtu")
			dr := &Draft{Version: 1, Sheets: []DraftSheet{{Sheet: "interfaces", Changed: []DraftRow{{Row: row.Row, Key: es.keyOf(row.Cells),
				Old: map[string]string{"mtu": old}, New: map[string]string{"mtu": "1400"}}}}}}
			next, sum, conflicts, err := Apply(data, editFile, sc, "ja", dr, nil)
			must(t, err)
			if len(conflicts) > 0 || sum.Cells != 1 {
				t.Fatalf("the save: %+v %v", sum, conflicts)
			}
			check(t, "after a save of another cell", next)
			es = editSheet(t, next, "interfaces")
			row, old = cellOf(t, es, "GigabitEthernet0/1", "description")
			if old != "_x000D_" {
				t.Fatalf("the cell to change reads %q", old)
			}
			dr = &Draft{Version: 1, Sheets: []DraftSheet{{Sheet: "interfaces", Changed: []DraftRow{{Row: row.Row, Key: es.keyOf(row.Cells),
				Old: map[string]string{"description": old}, New: map[string]string{"description": "_x000A_ and _x000D_"}}}}}}
			next, sum, conflicts, err = Apply(next, editFile, sc, "ja", dr, nil)
			must(t, err)
			if len(conflicts) > 0 || sum.Cells != 1 {
				t.Fatalf("the save of the odd cell: %+v %v", sum, conflicts)
			}
			es = editSheet(t, next, "interfaces")
			if _, v := cellOf(t, es, "GigabitEthernet0/1", "description"); v != "_x000A_ and _x000D_" {
				t.Errorf("the changed cell reads %q", v)
			}

			// An update that adds the rows of another device.
			more := oddData("rt-a02", map[string]string{"GigabitEthernet0/0": "_x0041_"})
			added, asum := mustUpdate(t, data, sc, "ja", Change{Data: more})
			if asum.Added["interfaces"] != 1 {
				t.Fatalf("added %v", asum.Added)
			}
			check(t, "after an update", added)
		})
	}
}
