package book

import (
	"bytes"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"

	"github.com/kojio145/configchief/internal/model"
	"github.com/kojio145/configchief/internal/schema"
	"github.com/kojio145/configchief/internal/tmpl"
)

// The delivery sheets (spec 13.2): the values of the design data poured
// into a template the user made, or laid out in the standard form.

// DeliverOptions are what the user chooses for one run.
type DeliverOptions struct {
	Project string // project.name
	Mask    bool   // write *** for the secret values
	Lang    string
	// Revisions is the history of the versions ({{#rows revisions}}) and
	// Revision the version made now ({{ revision.version }}; nil = none).
	// Spec 13.7.
	Revisions []Revision
	Revision  *Revision
}

// Revision is one version of the history (spec 13.7).
type Revision struct {
	Version, Date, By, Summary string
}

// revisionTable tells the name {{#rows}} takes for the history.
func revisionTable(name string) bool { return name == "revisions" || name == "改版履歴" }

func (r *Revision) vars() map[string]any {
	if r == nil {
		return map[string]any{"version": "", "date": "", "by": "", "summary": ""}
	}
	return map[string]any{"version": r.Version, "date": r.Date, "by": r.By, "summary": r.Summary}
}

// Delivered is one file of delivery sheets.
type Delivered struct {
	Name string
	Data []byte
}

// maskText stands where a secret value is not shown.
const maskText = "***"

// rowsMark opens a row that is repeated for each row of a table.
var rowsMark = regexp.MustCompile(`\{\{\s*#rows\s+([^{}]+?)\s*\}\}`)

// plainNumber is a value Excel may hold as a number without changing how it
// looks: no sign, no leading zero, at most 15 digits.
var plainNumber = regexp.MustCompile(`^(0|[1-9][0-9]{0,14})$`)

// badFileChars may not stand in a file name on Windows.
const badFileChars = `\/:*?"<>|`

// deliver holds one run over one template.
type deliver struct {
	sc       *schema.Set
	ds       *model.Dataset
	opt      DeliverOptions
	eng      *tmpl.Engine
	hosts    []string
	problems []string
	// secret is set when the expression at hand read a secret column.
	secret bool
	// missing collects the names an expression asked for in vain.
	missing []string
	// revRow is the version of the history at hand in {{#rows revisions}}.
	revRow map[string]any
	// copies are the sheets made as a copy of a template sheet for a device:
	// the library keeps the comments of such copies in one part, so they are
	// not moved (they would move on every copy).
	copies map[string]bool
}

// shown is a row as an expression sees it: every cell as the book shows it.
type shown struct {
	d *deliver
	t *schema.Table
	r *model.Row
}

func (o shown) Field(name string) (any, bool) {
	c := o.t.Column(name)
	if c == nil {
		o.d.missing = append(o.d.missing, fmt.Sprintf("表 %s に列 %s はありません", o.t.Name, name))
		return "", true
	}
	if c.Secret || c.Type == "secret" {
		o.d.secret = true
	}
	return Show(c, o.r.Cells[c.Name], o.d.opt.Lang), true
}

func (o shown) Fields() []string {
	out := make([]string, len(o.t.Columns))
	for i, c := range o.t.Columns {
		out[i] = c.Name
	}
	return out
}

// nobody stands for "device" where no device is at hand.
type nobody struct{ d *deliver }

func (o nobody) Field(name string) (any, bool) {
	o.d.missing = append(o.d.missing, "device は、機器ごとのシート・ファイルの中と、機器の列を持つ表の {{#rows}} の行の中でだけ使えます")
	return "", true
}

func (o nobody) Fields() []string { return nil }

// Deliver pours the design data into one template. name is the file name
// of the template: with an expression in it, each device gets a file of its
// own. ds is the book spread out to the devices. The problems name the
// sheet and the cell; with any, no file comes back.
func Deliver(name string, template []byte, sc *schema.Set, ds *model.Dataset, opt DeliverOptions) ([]Delivered, []string) {
	d := &deliver{sc: sc, ds: ds, opt: opt, eng: tmpl.New(tmpl.Options{}), hosts: Hosts(ds)}
	if !strings.Contains(name, "{{") {
		data := d.pour(template, "")
		if len(d.problems) > 0 {
			return nil, d.problems
		}
		return []Delivered{{Name: name, Data: data}}, nil
	}
	if len(d.hosts) == 0 {
		return nil, []string{"機器が 1 台もないので、機器ごとのファイルを作れません"}
	}
	var out []Delivered
	seen := map[string]string{}
	for _, host := range d.hosts {
		file, ok := d.text(name, host, nil, nil)
		switch {
		case !ok:
			d.problems = append(d.problems, fmt.Sprintf("ファイル名（機器 %s）: 式を読めません", host))
			continue
		case strings.ContainsAny(file, badFileChars) || strings.TrimSpace(file) == "":
			d.problems = append(d.problems, fmt.Sprintf("ファイル名「%s」（機器 %s）は、ファイルの名前に使えません", file, host))
			continue
		case seen[strings.ToLower(file)] != "":
			d.problems = append(d.problems, fmt.Sprintf("ファイル名「%s」が、機器 %s と %s で重なります", file, seen[strings.ToLower(file)], host))
			continue
		}
		seen[strings.ToLower(file)] = host
		before := len(d.problems)
		data := d.pour(template, host)
		for i := before; i < len(d.problems); i++ {
			d.problems[i] = file + " の" + d.problems[i]
		}
		out = append(out, Delivered{Name: file, Data: data})
	}
	if len(d.problems) > 0 {
		return nil, d.problems
	}
	return out, nil
}

// rowsOf gives the rows of a table for a device ("" = every device, in the
// order of the book), each device's rows in the natural order of the keys.
func (d *deliver) rowsOf(t *schema.Table, host string) []*model.Row {
	tab := d.ds.Tables[t.Name]
	if tab == nil {
		return nil
	}
	devCol := t.DeviceColumn()
	if devCol == "" {
		return tab.Rows
	}
	pick := func(h string) []*model.Row {
		var rows []*model.Row
		for _, r := range tab.Rows {
			if r.Get(devCol) == h {
				rows = append(rows, r)
			}
		}
		sort.SliceStable(rows, func(i, j int) bool {
			a, b := rows[i], rows[j]
			for k := range a.Key {
				if k < len(b.Key) && a.Key[k].Value != b.Key[k].Value {
					return tmpl.NaturalLess(a.Key[k].Value, b.Key[k].Value)
				}
			}
			return false
		})
		return rows
	}
	if host != "" {
		return pick(host)
	}
	var out []*model.Row
	for _, h := range d.hosts {
		out = append(out, pick(h)...)
	}
	return out
}

// table finds a table by its inner name or by the name of its sheet.
func (d *deliver) table(name string) *schema.Table {
	if t := d.sc.Table(name); t != nil {
		return t
	}
	for _, t := range d.sc.Tables {
		if t.Title.JA == name || t.Title.EN == name {
			return t
		}
	}
	return nil
}

// text gives what a cell (or a name) turns into. host is the device of the
// sheet or the file ("" = none); t and row are the row of {{#rows}} (nil =
// none). ok is false when the expression is wrong; the reasons are in
// d.missing or were told by the engine.
func (d *deliver) text(src, host string, t *schema.Table, row *model.Row) (string, bool) {
	d.secret, d.missing = false, nil
	vars := map[string]any{"project": map[string]any{"name": d.opt.Project}, "revision": d.opt.Revision.vars()}
	dev := host
	if d.revRow != nil {
		vars["row"] = d.revRow
	}
	if row != nil {
		vars["row"] = shown{d, t, row}
		if col := t.DeviceColumn(); col != "" && dev == "" {
			dev = row.Get(col)
		}
	}
	vars["device"] = nobody{d}
	if dt := d.sc.Table("devices"); dt != nil && dev != "" {
		if tab := d.ds.Tables["devices"]; tab != nil {
			for _, r := range tab.Rows {
				if r.Get("hostname") == dev {
					vars["device"] = shown{d, dt, r}
				}
			}
		}
	}
	out, err := d.eng.Expand(src, vars)
	if err != nil {
		d.missing = append(d.missing, err.Error())
		return "", false
	}
	if len(d.missing) > 0 {
		return "", false
	}
	if d.secret && d.opt.Mask {
		return maskText, true
	}
	return out, true
}

// pour fills one copy of the template. host is the device of the whole file
// ("" = the file is for every device).
func (d *deliver) pour(template []byte, host string) []byte {
	f, err := excelize.OpenReader(bytes.NewReader(template))
	if err != nil {
		d.problems = append(d.problems, fmt.Sprintf("ひな形を開けません（xlsx のファイルですか）: %v", err))
		return nil
	}
	defer f.Close()
	names := map[string]bool{}
	for _, s := range f.GetSheetList() {
		names[strings.ToLower(s)] = true
	}
	// rename gives the name of a sheet for a device, or tells why not.
	rename := func(sheet, dev string) (string, bool) {
		name, ok := d.text(sheet, dev, nil, nil)
		switch {
		case !ok:
			d.problems = append(d.problems, fmt.Sprintf("シート名「%s」: %s", sheet, strings.Join(d.missing, "、")))
			return "", false
		case name == "" || utf8.RuneCountInString(name) > 31 || strings.ContainsAny(name, `:\/?*[]`):
			d.problems = append(d.problems, fmt.Sprintf("シート名「%s」（機器 %s）は、Excel のシートの名前に使えません（31 字まで。: \\ / ? * [ ] は使えません）", name, dev))
			return "", false
		case names[strings.ToLower(name)]:
			d.problems = append(d.problems, fmt.Sprintf("シート名「%s」（機器 %s）が、ほかのシートと重なります", name, dev))
			return "", false
		}
		names[strings.ToLower(name)] = true
		return name, true
	}
	for _, sheet := range f.GetSheetList() {
		switch {
		case !strings.Contains(sheet, "{{"):
			d.fill(f, sheet, host)
		case host != "":
			delete(names, strings.ToLower(sheet))
			if name, ok := rename(sheet, host); ok {
				if err := f.SetSheetName(sheet, name); err != nil {
					d.problems = append(d.problems, fmt.Sprintf("シート「%s」: %v", name, err))
					continue
				}
				d.fill(f, name, host)
			}
		default:
			// A copy for each device, in the place of the template sheet.
			if len(d.hosts) == 0 {
				d.problems = append(d.problems, fmt.Sprintf("シート「%s」: 機器が 1 台もないので、機器ごとのシートを作れません", sheet))
				continue
			}
			for _, dev := range d.hosts {
				name, ok := rename(sheet, dev)
				if !ok {
					continue
				}
				to, err := f.NewSheet(name)
				if err == nil {
					var from int
					if from, err = f.GetSheetIndex(sheet); err == nil {
						err = f.CopySheet(from, to)
					}
				}
				if err == nil {
					err = f.MoveSheet(name, sheet)
				}
				if err != nil {
					d.problems = append(d.problems, fmt.Sprintf("シート「%s」を写せません: %v", name, err))
					continue
				}
				if d.copies == nil {
					d.copies = map[string]bool{}
				}
				d.copies[name] = true
				d.fill(f, name, dev)
			}
			if err := f.DeleteSheet(sheet); err != nil {
				d.problems = append(d.problems, fmt.Sprintf("シート「%s」: %v", sheet, err))
			}
		}
	}
	if len(d.problems) > 0 {
		return nil
	}
	if list := f.GetSheetList(); len(list) > 0 {
		if i, err := f.GetSheetIndex(list[0]); err == nil {
			f.SetActiveSheet(i)
		}
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		d.problems = append(d.problems, fmt.Sprintf("書き出せません: %v", err))
		return nil
	}
	return buf.Bytes()
}

// fill turns the expressions of one sheet into values.
func (d *deliver) fill(f *excelize.File, sheet, host string) {
	rows, err := f.GetRows(sheet)
	if err != nil {
		d.problems = append(d.problems, fmt.Sprintf("シート「%s」を読めません: %v", sheet, err))
		return
	}
	at := func(col, row int) string {
		name, _ := excelize.CoordinatesToCellName(col+1, row)
		return name
	}
	put := func(cell, src string, t *schema.Table, row *model.Row) {
		val, ok := d.text(src, host, t, row)
		if !ok {
			d.problems = append(d.problems, fmt.Sprintf("シート「%s」の %s: %s", sheet, cell, strings.Join(d.missing, "、")))
			return
		}
		if plainNumber.MatchString(val) {
			if n, err := strconv.ParseInt(val, 10, 64); err == nil {
				err = f.SetCellInt(sheet, cell, n)
				if err == nil {
					return
				}
			}
		}
		if err := f.SetCellStr(sheet, cell, guard(val)); err != nil {
			d.problems = append(d.problems, fmt.Sprintf("シート「%s」の %s: %v", sheet, cell, err))
		}
	}
	// The cells of a row the copies of a row take: a cell without a value
	// may have a format (a border). The size the sheet says it has (a file
	// the library wrote says none), the widest row with a value, and some
	// cells more.
	width := 0
	if dim, err := f.GetSheetDimension(sheet); err == nil {
		if _, last, ok := strings.Cut(dim, ":"); ok {
			if c, _, err := excelize.CellNameToCoordinates(last); err == nil {
				width = c
			}
		}
	}
	for _, cells := range rows {
		width = max(width, len(cells))
	}
	width = min(width+repeatMargin, maxRepeatCols)
	shift := 0 // how far the rows below have moved
	for i, cells := range rows {
		line := i + 1 + shift
		marks := 0
		var t *schema.Table
		history := false
		for _, c := range cells {
			if m := rowsMark.FindAllStringSubmatch(c, -1); len(m) > 0 {
				marks += len(m)
				if revisionTable(m[0][1]) {
					history = true
					continue
				}
				t = d.table(m[0][1])
				if t == nil {
					d.problems = append(d.problems, fmt.Sprintf("シート「%s」の %d 行目: {{#rows %s}} の表がありません", sheet, line, m[0][1]))
				}
			}
		}
		switch {
		case marks == 0:
			for c, src := range cells {
				if strings.Contains(src, "{{") {
					put(at(c, line), src, nil, nil)
				}
			}
			continue
		case marks > 1:
			d.problems = append(d.problems, fmt.Sprintf("シート「%s」の %d 行目: {{#rows}} が 2 つ以上あります（1 つの行に 1 つです）", sheet, line))
			continue
		case history:
			// The history of the versions (spec 13.7).
			n := len(d.opt.Revisions)
			if n == 0 {
				if err := d.removeRow(f, sheet, line); err != nil {
					d.problems = append(d.problems, fmt.Sprintf("シート「%s」の %d 行目: %v", sheet, line, err))
				}
				shift--
				continue
			}
			if err := d.repeatRow(f, sheet, line, n, cells, width); err != nil {
				d.problems = append(d.problems, fmt.Sprintf("シート「%s」の %d 行目を増やせません: %v", sheet, line, err))
				continue
			}
			for k := range d.opt.Revisions {
				d.revRow = d.opt.Revisions[k].vars()
				for c, src := range cells {
					if rowsMark.MatchString(src) || strings.Contains(src, "{{") {
						put(at(c, line+k), rowsMark.ReplaceAllString(src, ""), nil, nil)
					}
				}
			}
			d.revRow = nil
			shift += n - 1
			continue
		case t == nil:
			continue
		}
		data := d.rowsOf(t, host)
		if len(data) == 0 {
			if err := d.removeRow(f, sheet, line); err != nil {
				d.problems = append(d.problems, fmt.Sprintf("シート「%s」の %d 行目: %v", sheet, line, err))
			}
			shift--
			continue
		}
		if err := d.repeatRow(f, sheet, line, len(data), cells, width); err != nil {
			d.problems = append(d.problems, fmt.Sprintf("シート「%s」の %d 行目を増やせません: %v", sheet, line, err))
			continue
		}
		for k, r := range data {
			for c, src := range cells {
				if src = rowsMark.ReplaceAllString(src, ""); strings.Contains(src, "{{") {
					put(at(c, line+k), src, t, r)
				} else if rowsMark.MatchString(cells[c]) {
					put(at(c, line+k), src, t, r) // the mark alone, or with plain text
				}
			}
		}
		shift += len(data) - 1
	}
}

// maxRepeatCols is the number of cells of a row repeatRow looks at, at most,
// and repeatMargin the cells it looks at right of the last one with a value.
const (
	maxRepeatCols = 1024
	repeatMargin  = 32
)

// repeatRow makes n rows of the row line of a sheet: n-1 copies below it,
// put in at once. Putting them in one by one moves all the rows below every
// time, which takes a minute for some ten thousand rows (spec 14.30.5).
//
// A copy takes what the row has: the formats of its cells, its height,
// whether it is hidden and its outline level, its merged cells, the lists to
// choose from and the conditional formats of its cells, the links of its
// cells, the formulas (a reference to a cell of the row itself points to the
// copy) and the values of the cells without an expression, with the formats
// of the parts of their text. cells are the texts of the row as the sheet was
// read; the cells with an expression are written by the caller (as one text
// in the format of the cell). The comments of the cells of the row are not
// copied; the caller moves those of the rows below down with their cells
// (spec 14.31.7).
func repeatRow(f *excelize.File, sheet string, line, n int, cells []string, width int) error {
	if n < 2 {
		return nil
	}
	width = max(width, len(cells))
	at := func(col, row int) string {
		name, _ := excelize.CoordinatesToCellName(col+1, row)
		return name
	}
	// What the row holds, read before the rows are put in.
	type held struct {
		style   int
		formula string
		kind    excelize.CellType
		raw     string
		copied  bool
		runs    []excelize.RichTextRun // the text in parts, when a part has a format of its own
		link    string
		linkTo  string // "External" | "Location" ("" = no link that is copied)
	}
	row := make([]held, width)
	for c := range row {
		cell := at(c, line)
		row[c].style, _ = f.GetCellStyle(sheet, cell)
		if ok, target, err := f.GetCellHyperLink(sheet, cell); err == nil && ok && target != "" {
			row[c].link, row[c].linkTo = target, linkKind(target)
		}
		if row[c].formula, _ = f.GetCellFormula(sheet, cell); row[c].formula != "" {
			continue
		}
		if c < len(cells) && cells[c] != "" && !strings.Contains(cells[c], "{{") {
			row[c].kind, _ = f.GetCellType(sheet, cell)
			row[c].raw, _ = f.GetCellValue(sheet, cell, excelize.Options{RawCellValue: true})
			row[c].copied = true
			if row[c].kind == excelize.CellTypeSharedString || row[c].kind == excelize.CellTypeInlineString {
				if runs, err := f.GetCellRichText(sheet, cell); err == nil && formatted(runs) {
					row[c].runs = runs
				}
			}
		}
	}
	height, _ := f.GetRowHeight(sheet, line)
	visible, verr := f.GetRowVisible(sheet, line)
	level, _ := f.GetRowOutlineLevel(sheet, line)
	plain, _ := f.GetRowHeight(sheet, excelize.TotalRows)
	merges, err := f.GetMergeCells(sheet, true)
	if err != nil {
		return err
	}
	type span struct{ from, to int } // columns, from 1
	var spans []span
	for _, m := range merges {
		c1, r1, err1 := excelize.CellNameToCoordinates(m.GetStartAxis())
		c2, r2, err2 := excelize.CellNameToCoordinates(m.GetEndAxis())
		if err1 == nil && err2 == nil && r1 == line && r2 == line {
			spans = append(spans, span{c1, c2})
		}
	}

	last := line + n - 1
	if err := f.InsertRows(sheet, line+1, n-1); err != nil {
		return err
	}
	for c, h := range row {
		if h.style != 0 {
			if err := f.SetCellStyle(sheet, at(c, line+1), at(c, last), h.style); err != nil {
				return err
			}
		}
		if h.linkTo != "" {
			for r := line + 1; r <= last; r++ {
				if err := f.SetCellHyperLink(sheet, at(c, r), h.link, h.linkTo); err != nil {
					return err
				}
			}
		}
		if h.formula == "" && !h.copied {
			continue
		}
		for r := line + 1; r <= last; r++ {
			cell := at(c, r)
			var err error
			switch {
			case h.runs != nil:
				err = f.SetCellRichText(sheet, cell, h.runs)
			case h.formula != "":
				err = f.SetCellFormula(sheet, cell, shiftRow(h.formula, line, r))
			case h.kind == excelize.CellTypeBool:
				err = f.SetCellBool(sheet, cell, h.raw == "1" || strings.EqualFold(h.raw, "true"))
			case h.kind == excelize.CellTypeNumber || h.kind == excelize.CellTypeUnset:
				if _, bad := strconv.ParseFloat(h.raw, 64); bad == nil {
					err = f.SetCellDefault(sheet, cell, h.raw)
				} else {
					err = f.SetCellStr(sheet, cell, h.raw)
				}
			default:
				err = f.SetCellStr(sheet, cell, h.raw)
			}
			if err != nil {
				return err
			}
		}
	}
	if height != plain {
		for r := line + 1; r <= last; r++ {
			if err := f.SetRowHeight(sheet, r, height); err != nil {
				return err
			}
		}
	}
	if hidden := verr == nil && !visible; hidden || level > 0 {
		for r := line + 1; r <= last; r++ {
			if level > 0 {
				if err := f.SetRowOutlineLevel(sheet, r, level); err != nil {
					return err
				}
			}
			if hidden {
				if err := f.SetRowVisible(sheet, r, false); err != nil {
					return err
				}
			}
		}
	}
	for _, s := range spans {
		for r := line + 1; r <= last; r++ {
			if err := f.MergeCell(sheet, at(s.from-1, r), at(s.to-1, r)); err != nil {
				return err
			}
		}
	}
	// The lists to choose from and the conditional formats of the cells of
	// the row cover the copies too.
	grow := func(sqref string) (string, bool) {
		parts := strings.Fields(sqref)
		changed := false
		for i, p := range parts {
			a, b, two := strings.Cut(p, ":")
			if !two {
				b = a
			}
			c1, r1, err1 := excelize.CellNameToCoordinates(strings.ReplaceAll(a, "$", ""))
			c2, r2, err2 := excelize.CellNameToCoordinates(strings.ReplaceAll(b, "$", ""))
			if err1 != nil || err2 != nil || r1 != line || r2 != line {
				continue
			}
			parts[i] = at(c1-1, line) + ":" + at(c2-1, last)
			changed = true
		}
		return strings.Join(parts, " "), changed
	}
	if dvs, err := f.GetDataValidations(sheet); err == nil {
		changed := false
		for _, dv := range dvs {
			if ref, ok := grow(dv.Sqref); ok {
				dv.Sqref, changed = ref, true
			}
		}
		if changed {
			if err := f.DeleteDataValidation(sheet); err != nil {
				return err
			}
			for _, dv := range dvs {
				if err := f.AddDataValidation(sheet, dv); err != nil {
					return err
				}
			}
		}
	}
	if cfs, err := f.GetConditionalFormats(sheet); err == nil {
		refs := make([]string, 0, len(cfs))
		for ref := range cfs {
			refs = append(refs, ref)
		}
		sort.Strings(refs)
		for _, ref := range refs {
			to, ok := grow(ref)
			if !ok {
				continue
			}
			if err := f.UnsetConditionalFormat(sheet, ref); err != nil {
				return err
			}
			if err := f.SetConditionalFormat(sheet, to, cfs[ref]); err != nil {
				return err
			}
		}
	}
	return nil
}

// removeRow takes a row out of a sheet; the comments of the rows below move
// up with their cells, and those of the row go with it.
func (d *deliver) removeRow(f *excelize.File, sheet string, line int) error {
	if err := f.RemoveRow(sheet, line); err != nil {
		return err
	}
	if d.copies[sheet] {
		return nil
	}
	return moveComments(f, sheet, line, -1)
}

// repeatRow is repeatRow with the comments of the rows below moved down
// with their cells.
func (d *deliver) repeatRow(f *excelize.File, sheet string, line, n int, cells []string, width int) error {
	if err := repeatRow(f, sheet, line, n, cells, width); err != nil {
		return err
	}
	if n < 2 || d.copies[sheet] {
		return nil
	}
	return moveComments(f, sheet, line+1, n-1)
}

// formatted tells whether a part of a text has a format of its own.
func formatted(runs []excelize.RichTextRun) bool {
	for _, r := range runs {
		if r.Font != nil {
			return true
		}
	}
	return false
}

// linkScheme is how the target of a link to a place outside the book begins
// ("https:", "mailto:", "file:").
var linkScheme = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]+:`)

// linkPlace is the target of a link to a cell of the book ("Sheet1!A1",
// "'my sheet'!A1:B2", "A1").
var linkPlace = regexp.MustCompile(`^(('[^']+'|[^'!\\/:*?\[\]]+)!)?\$?[A-Za-z]{1,3}\$?[0-9]+(:\$?[A-Za-z]{1,3}\$?[0-9]+)?$`)

// linkKind tells what the target of a link of a cell is, as the library
// wants it said when the link is set: "External" (an address with a scheme)
// or "Location" (a cell of the book). "" = it cannot be told from the target
// (a file named without a scheme, a name of the book): such a link is not
// copied.
func linkKind(target string) string {
	switch {
	case linkPlace.MatchString(target):
		return "Location"
	case linkScheme.MatchString(target):
		return "External"
	}
	return ""
}

// moveComments moves the comments of the cells in the rows from and below by
// some rows (down, or up for a number below 0): the library moves the cells
// when rows are put in or taken out, and leaves their comments where they
// were. A comment that would go above the row from (its row was taken out)
// is taken away. A comment keeps its text and its author.
func moveComments(f *excelize.File, sheet string, from, by int) error {
	if by == 0 {
		return nil
	}
	comments, err := f.GetComments(sheet)
	if err != nil || len(comments) == 0 {
		return nil // a sheet whose comments cannot be read is left as it is
	}
	type moved struct {
		c        excelize.Comment
		col, row int
	}
	var list []moved
	for _, c := range comments {
		col, row, err := excelize.CellNameToCoordinates(c.Cell)
		if err != nil || row < from {
			continue
		}
		list = append(list, moved{c, col, row})
	}
	for _, m := range list {
		if err := f.DeleteComment(sheet, m.c.Cell); err != nil {
			return err
		}
	}
	for _, m := range list {
		if m.row+by < from {
			continue
		}
		cell, err := excelize.CoordinatesToCellName(m.col, m.row+by)
		if err != nil {
			return err
		}
		m.c.Cell = cell
		if err := f.AddComment(sheet, m.c); err != nil {
			return err
		}
	}
	return nil
}

// shiftRow gives the formula of a cell of the row from for its copy in the
// row to: a reference to a cell of the row from ("B5", "$B5"; not "B$5")
// points to the row to. Texts in quotes are left alone.
func shiftRow(formula string, from, to int) string {
	word := func(b byte) bool {
		return b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z' || b >= '0' && b <= '9' || b == '_' || b == '.'
	}
	letter := func(b byte) bool { return b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z' }
	var sb strings.Builder
	for i := 0; i < len(formula); {
		b := formula[i]
		if b == '"' || b == '\'' {
			j := i + 1
			for j < len(formula) && formula[j] != b {
				j++
			}
			j = min(j+1, len(formula))
			sb.WriteString(formula[i:j])
			i = j
			continue
		}
		if (b == '$' || letter(b)) && (i == 0 || !word(formula[i-1]) && formula[i-1] != '$') {
			j := i
			if formula[j] == '$' {
				j++
			}
			l := j
			for j < len(formula) && letter(formula[j]) {
				j++
			}
			if n := j - l; n >= 1 && n <= 3 && j < len(formula) && formula[j] >= '1' && formula[j] <= '9' {
				k := j
				for k < len(formula) && formula[k] >= '0' && formula[k] <= '9' {
					k++
				}
				if k == len(formula) || !word(formula[k]) && formula[k] != '(' && formula[k] != '!' {
					if row, err := strconv.Atoi(formula[j:k]); err == nil && row == from {
						sb.WriteString(formula[i:j])
						sb.WriteString(strconv.Itoa(to))
						i = k
						continue
					}
				}
			}
		}
		// A name or a number is passed over as a whole.
		if word(b) || b == '$' {
			j := i + 1
			for j < len(formula) && (word(formula[j]) || formula[j] == '$') {
				j++
			}
			sb.WriteString(formula[i:j])
			i = j
			continue
		}
		sb.WriteByte(b)
		i++
	}
	return sb.String()
}

// Standard lays the design data out as the book does, one sheet for each
// table that has rows: the form of the delivery sheets when the case has no
// template (spec 13.2).
func Standard(sc *schema.Set, ds *model.Dataset, opt DeliverOptions) ([]byte, error) {
	d := &deliver{sc: sc, ds: ds, opt: opt, hosts: Hosts(ds)}
	var grids []Grid
	for _, t := range sc.Tables {
		rows := d.rowsOf(t, "")
		if len(rows) == 0 {
			continue
		}
		g := TableGrid(t, rows, opt.Lang)
		g.Notes, g.Choices = nil, nil
		if opt.Mask {
			for i, c := range t.Columns {
				if !c.Secret && c.Type != "secret" {
					continue
				}
				for _, line := range g.Rows {
					if line[i] != "" {
						line[i] = maskText
					}
				}
			}
		}
		grids = append(grids, g)
	}
	if len(grids) == 0 {
		return nil, fmt.Errorf("パラメータブックに、書き出す行がありません")
	}
	var buf bytes.Buffer
	if err := WriteGrids(&buf, grids); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
