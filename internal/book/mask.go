package book

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/kojio145/configchief/internal/schema"
	"github.com/kojio145/configchief/internal/sheet"
)

// SecretMask is what a secret value of a book written out without its
// secrets reads (spec 14.9.1): four of one character, so the check V-218
// (a placeholder left in a secret) finds it in the case that reads it.
const SecretMask = "****"

// maxMaskLeft is the number of places MaskReport.Left names at most.
const maxMaskLeft = 50

// MaskPlace is a place in a book: a cell of a sheet, a sheet, or a part of
// the file that is no sheet.
type MaskPlace struct {
	Sheet string `json:"sheet"` // the name of the sheet; "" = not in a sheet
	Addr  string `json:"addr"`  // "C5"; "" = not in a cell
	Part  string `json:"part"`  // the part of the file ("xl/comments1.xml"), when Sheet is ""
}

func (p MaskPlace) String() string {
	switch {
	case p.Sheet != "" && p.Addr != "":
		return fmt.Sprintf("シート「%s」の %s", p.Sheet, p.Addr)
	case p.Sheet != "":
		return fmt.Sprintf("シート「%s」", p.Sheet)
	}
	return "ブックの中の " + p.Part
}

// MaskReport tells what MaskSecretsReport did and what it could not do.
type MaskReport struct {
	// Taken are the values that were taken out (without repeats), for the
	// texts of the case to be masked the same way.
	Taken []string
	// Formulas are the cells of secret columns that hold a formula. A
	// formula cannot be masked: it stays, and the result the file kept for it
	// is taken out (Excel works it out again). What the formula refers to is
	// not looked at.
	Formulas []MaskPlace
	// Unread are the sheets with the name of a table that are not read
	// (SheetInfo.Unread): their secrets are not masked.
	Unread []string
	// Left are the places where a value of Taken still stands after the
	// masking, as a part of a text: another cell with the same characters, a
	// sheet the tool does not know, a comment. At most maxMaskLeft are
	// named; LeftCount is the number of all of them.
	Left      []MaskPlace
	LeftCount int
}

// MaskSecrets gives the book with every value of a secret column put as
// SecretMask: the secret columns of the tables, and the values of the sheet
// 共通値 whose column is secret. It also gives the values it took out
// (without repeats), for the texts of the case to be masked the same way.
// The rest of the book (formats, free columns, other sheets) stays as it is.
//
// No value that was taken out is left in the file (spec 14.30.1): the texts
// no cell uses any more are emptied, and if a value still stands somewhere
// (MaskReport.Left), nothing is given and the error tells where.
// MaskSecretsReport gives those places instead of the error, and the cells
// that hold a formula.
func MaskSecrets(data []byte, file string, sc *schema.Set, lang string) ([]byte, []string, error) {
	out, rep, err := MaskSecretsReport(data, file, sc, lang)
	if err != nil {
		return nil, nil, err
	}
	if rep.LeftCount > 0 {
		more := ""
		if rep.LeftCount > 1 {
			more = fmt.Sprintf("。ほか %d か所", rep.LeftCount-1)
		}
		return nil, nil, fmt.Errorf("%s の秘密の値を外せませんでした（%s に、秘密の値と同じ文字が残っています%s）。そこを書き直してから、もう一度書き出してください", file, rep.Left[0], more)
	}
	return out, rep.Taken, nil
}

// MaskSecretsReport is MaskSecrets with a report: the cells of secret
// columns that hold a formula, the sheets that are not read, and the places
// where a value that was taken out still stands (it does not stop for
// those; the caller decides).
//
// In the bytes it gives, the texts of the file that no cell uses are empty:
// the library keeps the old text of a cell it wrote anew, and a secret that
// was changed in the table of the screen before would stay readable in the
// file.
func MaskSecretsReport(data []byte, file string, sc *schema.Set, lang string) ([]byte, *MaskReport, error) {
	sheets, unread, err := readSheets(data, file, sc, lang)
	if err != nil {
		return nil, nil, err
	}
	rep := &MaskReport{Unread: unread}
	seen := map[string]bool{}
	take := func(v string) {
		for _, p := range Items(v) {
			if !seen[p] {
				seen[p] = true
				rep.Taken = append(rep.Taken, p)
			}
		}
		if !seen[v] {
			seen[v] = true
			rep.Taken = append(rep.Taken, v)
		}
	}
	d := &Draft{Version: 1}
	for _, es := range sheets {
		if es.Missing {
			continue
		}
		part := DraftSheet{Sheet: es.ID}
		for _, r := range es.Rows {
			var cols []int
			if es.ID == "@common" {
				if ci := es.index("value"); ci >= 0 && commonSecret(sc, maskCell(r.Cells, es.index("table")), maskCell(r.Cells, es.index("column"))) {
					cols = []int{ci}
				}
			} else {
				for ci, c := range es.Columns {
					if c.Secret {
						cols = append(cols, ci)
					}
				}
			}
			formula := map[int]bool{}
			for _, ci := range r.Formula {
				formula[ci] = true
			}
			ch := DraftRow{Row: r.Row, Key: es.keyOf(r.Cells), Old: map[string]string{}, New: map[string]string{}}
			for _, ci := range cols {
				v := maskCell(r.Cells, ci)
				if formula[ci] && es.Columns[ci].Col >= 0 {
					rep.Formulas = append(rep.Formulas, MaskPlace{Sheet: es.Name, Addr: addr(es.Columns[ci].Col, r.Row-1)})
					if strings.TrimSpace(v) != "" && v != SecretMask {
						take(v)
					}
					continue
				}
				if strings.TrimSpace(v) == "" || v == SecretMask {
					continue
				}
				ch.Old[es.Columns[ci].Key] = v
				ch.New[es.Columns[ci].Key] = SecretMask
				take(v)
			}
			if len(ch.New) > 0 {
				part.Changed = append(part.Changed, ch)
			}
		}
		if len(part.Changed) > 0 {
			d.Sheets = append(d.Sheets, part)
		}
	}
	out := data
	if len(d.Sheets) > 0 {
		if out, _, _, err = Apply(data, file, sc, lang, d, nil); err != nil {
			return nil, nil, err
		}
	}
	if !bytes.HasPrefix(out, []byte("PK\x03\x04")) {
		return out, rep, nil // no xlsx file: nothing was written, and there are no parts to look through
	}
	if out, err = scrub(out, rep.Formulas); err != nil {
		return nil, nil, fmt.Errorf("%s の秘密の値を外せませんでした（ファイルの中を確かめられません: %v）", file, err)
	}
	if err = left(out, rep); err != nil {
		return nil, nil, fmt.Errorf("%s の秘密の値を外せませんでした（ファイルの中を確かめられません: %v）", file, err)
	}
	return out, rep, nil
}

func maskCell(cells []string, i int) string {
	if i < 0 || i >= len(cells) {
		return ""
	}
	return cells[i]
}

// commonSecret tells whether the column a row of 共通値 names is secret (the
// table and the column by their internal names or headings, as the book
// reads them).
func commonSecret(sc *schema.Set, table, column string) bool {
	for _, t := range sc.Tables {
		if foldName(table) != foldName(t.Name) && foldName(table) != foldName(t.Title.JA) && foldName(table) != foldName(t.Title.EN) {
			continue
		}
		for _, c := range t.Columns {
			if foldName(column) == foldName(c.Name) || foldName(column) == foldName(c.Title.JA) || foldName(column) == foldName(c.Title.EN) {
				return c.Secret
			}
		}
	}
	return false
}

// xmlTokens goes through the tokens of a part of an xlsx file. from and to
// are the bytes of the token in data.
func xmlTokens(data []byte, each func(tok xml.Token, from, to int) error) error {
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = false
	d.Entity = xml.HTMLEntity
	d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
	for {
		from := int(d.InputOffset())
		tok, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if err := each(tok, from, int(d.InputOffset())); err != nil {
			return err
		}
	}
}

// xmlRoot gives the name of the first element of a part ("" = none).
func xmlRoot(data []byte) string {
	name := ""
	stop := fmt.Errorf("stop")
	_ = xmlTokens(data, func(tok xml.Token, _, _ int) error {
		if se, ok := tok.(xml.StartElement); ok {
			name = se.Name.Local
			return stop
		}
		return nil
	})
	return name
}

func xmlAttr(se xml.StartElement, local string) string {
	for _, a := range se.Attr {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

// xmlPart tells whether a part of the file is XML, by its name.
func xmlPart(name string) bool {
	l := strings.ToLower(name)
	return strings.HasSuffix(l, ".xml") || strings.HasSuffix(l, ".rels") || strings.HasSuffix(l, ".vml")
}

// cut is a piece of a part to put another text for.
type cut struct {
	from, to int
	with     string
}

func applyCuts(data []byte, cuts []cut) []byte {
	if len(cuts) == 0 {
		return data
	}
	var buf bytes.Buffer
	at := 0
	for _, c := range cuts { // in the order of the file
		buf.Write(data[at:c.from])
		buf.WriteString(c.with)
		at = c.to
	}
	buf.Write(data[at:])
	return buf.Bytes()
}

// usedStrings notes the shared strings the cells of a sheet use: the number
// of the string → the first cell that uses it.
func usedStrings(data []byte, name string, used map[int]MaskPlace) error {
	var ref, typ string
	var v strings.Builder
	inV := false
	return xmlTokens(data, func(tok xml.Token, _, _ int) error {
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "c":
				ref, typ = xmlAttr(t, "r"), xmlAttr(t, "t")
				v.Reset()
			case "v":
				inV = true
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "v":
				inV = false
			case "c":
				if typ == "s" {
					if i, err := strconv.Atoi(strings.TrimSpace(v.String())); err == nil {
						if _, ok := used[i]; !ok {
							used[i] = MaskPlace{Sheet: name, Addr: ref}
						}
					}
				}
				typ = ""
			}
		case xml.CharData:
			if inV {
				v.Write(t)
			}
		}
		return nil
	})
}

// rawName gives the name of the element that begins at data[from], as it is
// written (with its prefix).
func rawName(data []byte, from int) string {
	if from >= len(data) || data[from] != '<' {
		return ""
	}
	end := from + 1
	for end < len(data) && !strings.ContainsRune(" \t\r\n/>", rune(data[end])) {
		end++
	}
	return string(data[from+1 : end])
}

// emptyUnused gives the part of the shared strings with every string no cell
// uses emptied. The strings keep their numbers.
func emptyUnused(data []byte, used map[int]MaskPlace) ([]byte, error) {
	var cuts []cut
	depth, n := 0, 0
	start, text := -1, false
	err := xmlTokens(data, func(tok xml.Token, from, to int) error {
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth == 2 && t.Name.Local == "si" {
				start, text = from, false
			}
		case xml.EndElement:
			if depth == 2 && t.Name.Local == "si" && start >= 0 {
				if _, ok := used[n]; !ok && text {
					raw := rawName(data, start)
					if raw == "" {
						return fmt.Errorf("the shared strings cannot be taken apart")
					}
					prefix := ""
					if i := strings.Index(raw, ":"); i >= 0 {
						prefix = raw[:i+1]
					}
					cuts = append(cuts, cut{start, to, "<" + raw + "><" + prefix + "t/></" + raw + ">"})
				}
				n++
				start = -1
			}
			depth--
		case xml.CharData:
			if start >= 0 && len(bytes.TrimSpace(t)) > 0 {
				text = true
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return applyCuts(data, cuts), nil
}

// dropResults takes the results the file keeps for the formulas of the
// cells out of a sheet (the <v> of the cell; the formula stays).
func dropResults(data []byte, cells map[string]bool) ([]byte, error) {
	var cuts []cut
	in, vFrom := false, -1
	err := xmlTokens(data, func(tok xml.Token, from, to int) error {
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "c":
				in = cells[strings.ReplaceAll(xmlAttr(t, "r"), "$", "")]
			case "v":
				if in {
					vFrom = from
				}
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "c":
				in = false
			case "v":
				if in && vFrom >= 0 {
					cuts = append(cuts, cut{vFrom, to, ""})
				}
				vFrom = -1
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return applyCuts(data, cuts), nil
}

// zipParts reads the parts of a zip file.
func zipParts(data []byte) (*zip.Reader, map[string][]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, nil, err
	}
	parts := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			return nil, nil, err
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, nil, err
		}
		parts[f.Name] = b
	}
	return zr, parts, nil
}

// scrub empties what the file holds and no cell shows: the shared strings
// no cell uses, and the results kept for the formulas of the cells given.
// A file with nothing of that is given as it is.
func scrub(data []byte, formulas []MaskPlace) ([]byte, error) {
	zr, parts, err := zipParts(data)
	if err != nil {
		return nil, err
	}
	partOf := sheet.XLSXSheets(data) // sheet → part
	nameOf := map[string]string{}
	for name, part := range partOf {
		nameOf[part] = name
	}
	used := map[int]MaskPlace{}
	var strs []string
	for _, f := range zr.File {
		if !xmlPart(f.Name) {
			continue
		}
		switch xmlRoot(parts[f.Name]) {
		case "worksheet":
			if err := usedStrings(parts[f.Name], nameOf[f.Name], used); err != nil {
				return nil, err
			}
		case "sst":
			strs = append(strs, f.Name)
		}
	}
	changed := map[string][]byte{}
	for _, name := range strs {
		b, err := emptyUnused(parts[name], used)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(b, parts[name]) {
			changed[name] = b
		}
	}
	cells := map[string]map[string]bool{} // part → cells
	for _, p := range formulas {
		part, ok := partOf[p.Sheet]
		if !ok {
			return nil, fmt.Errorf("the part of the sheet %s is not found", p.Sheet)
		}
		if cells[part] == nil {
			cells[part] = map[string]bool{}
		}
		cells[part][p.Addr] = true
	}
	for part, set := range cells {
		b, err := dropResults(parts[part], set)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(b, parts[part]) {
			changed[part] = b
		}
	}
	if len(changed) == 0 {
		return data, nil
	}
	// The parts in the order and with the settings they had: the same book
	// gives the same bytes.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range zr.File {
		b, ok := changed[f.Name]
		if !ok {
			if err := zw.Copy(f); err != nil {
				return nil, err
			}
			continue
		}
		w, err := zw.CreateHeader(&zip.FileHeader{Name: f.Name, Method: f.Method, Modified: f.Modified})
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(b); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// seeker finds any of some texts in a text, in one pass over it.
type seeker struct {
	one  [256]bool
	two  map[uint16][]string
	has2 [1 << 16]bool
	none bool
}

// newSeeker makes the finder of the values of at least min bytes.
func newSeeker(values []string, min int) *seeker {
	f := &seeker{two: map[uint16][]string{}, none: true}
	for _, v := range values {
		if v == "" || len(v) < min {
			continue
		}
		f.none = false
		if len(v) == 1 {
			f.one[v[0]] = true
			continue
		}
		k := uint16(v[0])<<8 | uint16(v[1])
		f.two[k] = append(f.two[k], v)
		f.has2[k] = true
	}
	return f
}

func (f *seeker) in(s string) bool {
	if f.none {
		return false
	}
	for i := 0; i < len(s); i++ {
		if f.one[s[i]] {
			return true
		}
		if i+1 >= len(s) {
			break
		}
		k := uint16(s[i])<<8 | uint16(s[i+1])
		if !f.has2[k] {
			continue
		}
		for _, v := range f.two[k] {
			if strings.HasPrefix(s[i:], v) {
				return true
			}
		}
	}
	return false
}

// holds tells whether a text of the file has one of the values, as it is
// written or as it reads ("_x0041_" reads "A").
func (f *seeker) holds(s string) bool {
	if f.in(s) {
		return true
	}
	return strings.Contains(s, "_x") && f.in(sheet.Unescape(s))
}

// The attributes of the parts of a book that hold a text a person wrote.
var textAttrs = map[string]bool{"name": true, "display": true, "tooltip": true, "location": true, "prompt": true, "error": true,
	"promptTitle": true, "errorTitle": true, "Target": true, "displayName": true, "comment": true, "descr": true, "title": true}

// The elements whose pieces of text are one text for a person (a text with
// more than one format is kept in pieces).
var textBoxes = map[string]bool{"si": true, "is": true, "text": true}

// left looks through every part of the file for the values that were taken
// out, and notes the places in the report. The names of the elements and the
// numbers the format keeps (the number of a shared string) are not looked
// at: only what a person can read in the book.
func left(data []byte, rep *MaskReport) error {
	all := newSeeker(rep.Taken, 1)
	if all.none {
		return nil
	}
	long := newSeeker(rep.Taken, 4) // for the parts that are no text: a short value is in any of them by chance
	zr, parts, err := zipParts(data)
	if err != nil {
		return err
	}
	nameOf := map[string]string{}
	for name, part := range sheet.XLSXSheets(data) {
		nameOf[part] = name
	}
	said := map[MaskPlace]bool{}
	note := func(p MaskPlace) {
		if said[p] {
			return
		}
		said[p] = true
		rep.LeftCount++
		if len(rep.Left) < maxMaskLeft {
			rep.Left = append(rep.Left, p)
		}
	}
	// The sheets first: a shared string is told by the cell that shows it.
	used := map[int]MaskPlace{}
	roots := map[string]string{}
	for _, f := range zr.File {
		if !xmlPart(f.Name) {
			continue
		}
		roots[f.Name] = xmlRoot(parts[f.Name])
		if roots[f.Name] == "worksheet" {
			if err := usedStrings(parts[f.Name], nameOf[f.Name], used); err != nil {
				return err
			}
		}
	}
	for _, f := range zr.File {
		b := parts[f.Name]
		if !xmlPart(f.Name) {
			if long.in(string(b)) {
				note(MaskPlace{Part: f.Name})
			}
			continue
		}
		root := roots[f.Name]
		here := MaskPlace{Part: f.Name}
		if root == "worksheet" && nameOf[f.Name] != "" {
			here = MaskPlace{Sheet: nameOf[f.Name]}
		}
		var (
			stack      []string
			text, box  strings.Builder
			boxDepth   = -1
			phonetic   = 0
			typ        string
			si         = -1
			place      = here
			checkPlace = func(s string) {
				if s != "" && all.holds(s) {
					note(place)
				}
			}
		)
		flush := func() {
			if text.Len() == 0 {
				return
			}
			s := text.String()
			text.Reset()
			// The number of a shared string is no text.
			if root == "worksheet" && typ == "s" && len(stack) > 0 && stack[len(stack)-1] == "v" {
				return
			}
			if boxDepth >= 0 && phonetic == 0 {
				box.WriteString(s)
			}
			checkPlace(s)
		}
		err := xmlTokens(b, func(tok xml.Token, _, _ int) error {
			switch t := tok.(type) {
			case xml.StartElement:
				flush()
				stack = append(stack, t.Name.Local)
				switch {
				case root == "worksheet" && t.Name.Local == "c":
					typ = xmlAttr(t, "t")
					if here.Sheet != "" {
						place = MaskPlace{Sheet: here.Sheet, Addr: xmlAttr(t, "r")}
					}
				case root == "sst" && t.Name.Local == "si" && len(stack) == 2:
					si++
					place = here
					if p, ok := used[si]; ok && p.Sheet != "" {
						place = p
					}
				case t.Name.Local == "rPh":
					phonetic++
				}
				if textBoxes[t.Name.Local] && boxDepth < 0 {
					boxDepth = len(stack)
					box.Reset()
				}
				for _, a := range t.Attr {
					if textAttrs[a.Name.Local] {
						checkPlace(a.Value)
					}
				}
			case xml.EndElement:
				flush()
				if boxDepth == len(stack) {
					checkPlace(box.String())
					boxDepth = -1
				}
				switch {
				case root == "worksheet" && t.Name.Local == "c":
					typ = ""
					place = here
				case t.Name.Local == "rPh":
					phonetic = max(phonetic-1, 0)
				}
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
			case xml.CharData:
				text.Write(t)
			case xml.Comment:
				checkPlace(string(t))
			}
			return nil
		})
		flush()
		if err != nil {
			// A part that cannot be taken apart is looked through as it is.
			if all.in(string(b)) {
				note(here)
			}
		}
	}
	return nil
}
