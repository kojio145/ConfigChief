package sheet

import (
	"path"
	"strconv"
	"strings"
)

// Items gives the values of a cell that holds several: the parts between
// commas (",", "，"), the Japanese comma "、" and line breaks, without the
// spaces around them and without the empty ones. Every place that takes a
// cell apart uses this one function, so that a cell reads the same way
// wherever it stands (spec 14.30, appendix A 5.2).
func Items(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '，' || r == '、' || r == '\n' || r == '\r'
	})
	out := parts[:0]
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// XLSXSheets gives, for an xlsx file, the name of the part of the file each
// sheet is kept in ("xl/worksheets/sheet1.xml"), by the name of the sheet.
// nil = the bytes are no xlsx file.
func XLSXSheets(data []byte) map[string]string {
	if len(data) < 4 || string(data[:4]) != "PK\x03\x04" {
		return nil
	}
	out := map[string]string{}
	func() {
		defer func() { _ = recover() }()
		x, wbPath, wb, err := openXLSX(data)
		if x == nil || err != nil {
			return
		}
		rels := x.rels(relsPath(wbPath), path.Dir(wbPath))
		for i, ws := range parseWorkbookSheets(wb) {
			target := path.Join(path.Dir(wbPath), "worksheets", "sheet"+strconv.Itoa(i+1)+".xml")
			if rel, ok := rels[ws.rid]; ok {
				target = rel.target
			}
			if f := x.files[normPart(target)]; f != nil && ws.name != "" {
				if _, dup := out[ws.name]; !dup {
					out[ws.name] = f.Name
				}
			}
		}
	}()
	return out
}
