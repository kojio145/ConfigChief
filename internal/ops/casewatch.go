package ops

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// The watch over a book whose secrets were masked (spec 14.30.1): a cell
// that reads **** says nothing of what the file still holds. A string no
// cell uses any more (the shared strings of an xlsx keep what a cell held
// before) is read by anyone who opens the file as a zip.

const sharedStringsPart = "xl/sharedStrings.xml"

// bookLeft looks into the parts of an xlsx for the values taken out of it.
// left names the parts where a value is still there though no cell uses the
// string (the book must not be written out); used counts the strings that
// cells use and that hold a value (cells of columns that are not secret:
// they are told, not masked). A value of minMask letters or more is looked
// for inside the strings, a shorter one as the whole string.
func bookLeft(data []byte, values []string) (left []string, used int, err error) {
	if len(values) == 0 {
		return nil, 0, nil
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, 0, err
	}
	var shared []string
	refs := map[int]bool{}
	for _, f := range zr.File {
		switch {
		case f.Name == sharedStringsPart:
			if shared, err = sharedStrings(f); err != nil {
				return nil, 0, fmt.Errorf("%s: %v", f.Name, err)
			}
		case strings.HasPrefix(f.Name, "xl/worksheets/") && strings.HasSuffix(f.Name, ".xml"):
			if err := sharedRefs(f, refs); err != nil {
				return nil, 0, fmt.Errorf("%s: %v", f.Name, err)
			}
		}
	}
	holds := func(s string) bool {
		for _, v := range values {
			if len([]rune(v)) >= minMask {
				if strings.Contains(s, v) {
					return true
				}
			} else if strings.TrimSpace(s) == v {
				return true
			}
		}
		return false
	}
	unused := 0
	for i, s := range shared {
		if s == "" || !holds(s) {
			continue
		}
		if refs[i] {
			used++
		} else {
			unused++
		}
	}
	if unused > 0 {
		left = append(left, fmt.Sprintf("%s（どのセルも使っていない文字列 %d 個）", sharedStringsPart, unused))
	}
	sort.Strings(left)
	return left, used, nil
}

// sharedStrings reads the strings of xl/sharedStrings.xml in their order:
// the text of each <si>, its runs put together.
func sharedStrings(f *zip.File) ([]string, error) {
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	dec := xml.NewDecoder(r)
	var out []string
	var sb strings.Builder
	inSI, inT := false, false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "si":
				inSI = true
				sb.Reset()
			case "t":
				inT = inSI
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "si":
				inSI = false
				out = append(out, sb.String())
			case "t":
				inT = false
			}
		case xml.CharData:
			if inT {
				sb.Write(t)
			}
		}
	}
}

// sharedRefs notes the shared strings the cells of a sheet use.
func sharedRefs(f *zip.File, refs map[int]bool) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	dec := xml.NewDecoder(r)
	shared, inV := false, false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "c":
				shared = false
				for _, a := range t.Attr {
					if a.Name.Local == "t" && a.Value == "s" {
						shared = true
					}
				}
			case "v":
				inV = shared
			}
		case xml.EndElement:
			if t.Name.Local == "v" {
				inV = false
			}
		case xml.CharData:
			if inV {
				if n, err := strconv.Atoi(strings.TrimSpace(string(t))); err == nil {
					refs[n] = true
				}
			}
		}
	}
}
