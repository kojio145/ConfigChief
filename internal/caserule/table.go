package caserule

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/schema"
	"github.com/kojio145/configchief/internal/sheet"
	"github.com/kojio145/configchief/internal/tmpl"
)

// The table of rules (rules/*.xlsx, appendix C 4.5): the same rules as a
// file of YAML, one row each, so that the rules of a company can be copied
// from a check list kept in a spreadsheet.

// SheetName is the name of the sheet a table of rules is read from.
const SheetName = "ルール"

// The ways a table of rules matches a line (the column 書き方).
const (
	MatchExact    = "そのまま"
	MatchPrefix   = "で始まる"
	MatchContains = "を含む"
	MatchRegexp   = "正規表現"
)

// Matches lists the ways to match a line, the default first.
var Matches = []string{MatchExact, MatchPrefix, MatchContains, MatchRegexp}

// The words of the column 範囲.
const (
	ScopeCase   = "案件の中"
	ScopeDevice = "機器の中"
)

// The columns of a table of rules, by their internal names.
const (
	colID       = "id"
	colTitle    = "title"
	colSeverity = "severity"
	colDevices  = "devices"
	colKind     = "kind"
	colText     = "text"
	colMatch    = "match"
	colUnder    = "under"
	colTable    = "table"
	colColumn   = "column"
	colWhere    = "where"
	colExpr     = "expr"
	colScope    = "scope"
)

// TableColumn is one column of a table of rules.
type TableColumn struct {
	Name    string // internal
	Heading string // the heading the template writes
	// Also are the other headings the column is found by (English, and
	// the words of a file of YAML).
	Also     []string
	Required bool
	// Note is what the template says of the column, on its heading.
	Note string
}

// TableColumns lists the columns of a table of rules in the order of the
// template.
var TableColumns = []TableColumn{
	{Name: colID, Heading: "ID", Required: true,
		Note: "ルールの ID（例 P-001）。案件の中で重複させません。V-101 のようなツールのチェックの形と、B- で始まる形は使えません。空の行と # で始まる行は読みません（記入例・書きかけ・止めたルールに使えます）"},
	{Name: colTitle, Heading: "題名", Also: []string{"title"}, Required: true,
		Note: "何を確かめるルールか。指摘の文の頭に出ます"},
	{Name: colSeverity, Heading: "重さ", Also: []string{"severity", "重大度"}, Required: true,
		Note: "エラー・警告・情報（error・warning・info も可）"},
	{Name: colDevices, Heading: "対象の機器", Also: []string{"devices"},
		Note: "空なら全台。* ・@グループ名・ホスト名・rt-* のような * を含むホスト名（大文字小文字を見ません）・vendor:パックの ID（例 vendor:cisco_ios）・model:機種。コンマで区切って並べられます"},
	{Name: colKind, Heading: "種類", Also: []string{"kind"}, Required: true,
		Note: "含むべき行・含んではいけない行（コンフィグの行を見ます）、行ごとの式・値の重複・機器の間でそろえる値（パラメータの表を見ます）"},
	{Name: colText, Heading: "文面", Also: []string{"line", "text"},
		Note: "含むべき行・含んではいけない行で探す行。字下げは書きません。書き方が「正規表現」でなければ、前後の空白と間の空白の数・大文字小文字を見ません。* は何でも（0 字以上）、? は 1 字"},
	{Name: colMatch, Heading: "書き方", Also: []string{"match"},
		Note: "文面と親の行の当て方。そのまま（既定。行の全体）・で始まる・を含む・正規表現（RE2）"},
	{Name: colUnder, Heading: "親の行", Also: []string{"under", "parent"},
		Note: "空でなければ、この行の下（字下げした子の行）だけを見ます。例 interface * 。書き方は「書き方」の欄に従います"},
	{Name: colTable, Heading: "表", Also: []string{"table"},
		Note: "表のルールで見る表。パラメータブックのシート名（例 インタフェース）でも内部の名前（例 interfaces）でも書けます"},
	{Name: colColumn, Heading: "列", Also: []string{"column"},
		Note: "値の重複・機器の間でそろえる値で見る列。見出しでも内部の名前でも書けます"},
	{Name: colWhere, Heading: "条件", Also: []string{"where"},
		Note: "表のルールで見る行を絞る式（例 row.kind == 'loopback'）。空ならすべての行。式では列を内部の名前で書きます"},
	{Name: colExpr, Heading: "式", Also: []string{"expr", "expression"},
		Note: "行ごとの式で、行ごとに真になるべき式（例 row.acl_in != ''）"},
	{Name: colScope, Heading: "範囲", Also: []string{"scope"},
		Note: "値の重複で、重複を見る範囲。案件の中（既定）か機器の中"},
}

// Kinds lists the words of the column 種類, in the order of the template.
func Kinds() []string {
	var out []string
	for _, k := range []string{Require, Forbid, Expr, Unique, Equal} {
		out = append(out, (&Rule{Kind: k}).KindTitle())
	}
	return out
}

// Severities lists the words of the column 重さ.
var Severities = []string{"エラー", "警告", "情報"}

// fold makes a name for looking it up: no spaces, lower case.
func fold(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if !unicode.IsSpace(r) {
			sb.WriteRune(unicode.ToLower(r))
		}
	}
	return sb.String()
}

func severityOf(s string) string {
	switch fold(s) {
	case "エラー", check.Error:
		return check.Error
	case "警告", check.Warning:
		return check.Warning
	case "情報", check.Info:
		return check.Info
	}
	return ""
}

func kindOf(s string) string {
	f := fold(s)
	for _, k := range []string{Require, Forbid, Expr, Unique, Equal} {
		if f == k || f == fold((&Rule{Kind: k}).KindTitle()) {
			return k
		}
	}
	return ""
}

func matchOf(s string) string {
	switch fold(s) {
	case "", fold(MatchExact), "exact":
		return MatchExact
	case fold(MatchPrefix), "prefix":
		return MatchPrefix
	case fold(MatchContains), "contains":
		return MatchContains
	case fold(MatchRegexp), "regexp", "regex":
		return MatchRegexp
	}
	return ""
}

// LinePattern makes the regular expression of a line a table of rules
// gives (appendix C 4.5). But for MatchRegexp, the spaces around the text
// are not looked at, nor how many spaces there are between its words, nor
// the case; "*" is anything (none too) and "?" one character.
func LinePattern(text, match string) string {
	if match == MatchRegexp {
		return text
	}
	words := strings.Fields(text)
	for i, w := range words {
		var sb strings.Builder
		for _, r := range w {
			switch r {
			case '*':
				sb.WriteString(".*")
			case '?':
				sb.WriteString(".")
			default:
				sb.WriteString(regexp.QuoteMeta(string(r)))
			}
		}
		words[i] = sb.String()
	}
	re := strings.Join(words, `\s+`)
	switch match {
	case MatchPrefix:
		return "(?i)^" + re
	case MatchContains:
		return "(?i)" + re
	}
	return "(?i)^" + re + "$"
}

// findTable gives a table by its internal name, or by the name of its
// sheet in either language.
func findTable(sc *schema.Set, name string) *schema.Table {
	f := fold(name)
	for _, t := range sc.Tables {
		if f == fold(t.Name) || f == fold(t.Title.JA) || f == fold(t.Title.EN) {
			return t
		}
	}
	return nil
}

// findColumn gives a column by its internal name, or by its heading in
// either language, of now or of a version before.
func findColumn(t *schema.Table, name string) *schema.Column {
	f := fold(name)
	for _, c := range t.Columns {
		if f == fold(c.Name) || f == fold(c.Title.JA) || f == fold(c.Title.EN) {
			return c
		}
	}
	for _, c := range t.Columns {
		for _, w := range c.Was {
			if f == fold(w) {
				return c
			}
		}
	}
	return nil
}

// ParseTable reads a table of rules (an xlsx file, appendix C 4.5). Like
// Parse, it gives the rules that are well written and what is wrong with
// the others, each with the file, the sheet and the row.
func ParseTable(file string, data []byte, sc *schema.Set, eng *tmpl.Engine) ([]*Rule, []string) {
	b, err := sheet.Read(data)
	if err != nil {
		return nil, []string{fmt.Sprintf("%s: 読めません（%v）", file, err)}
	}
	var s *sheet.Sheet
	for i := range b.Sheets {
		if n := fold(b.Sheets[i].Name); n == fold(SheetName) || n == "rules" {
			s = &b.Sheets[i]
			break
		}
	}
	if s == nil {
		return nil, []string{fmt.Sprintf("%s: シート「%s」がありません（ルールはシート「%s」に、1 行目を見出しにして書きます）", file, SheetName, SheetName)}
	}
	var problems []string
	sheetBad := func(format string, a ...any) {
		problems = append(problems, fmt.Sprintf("%s のシート「%s」: ", file, s.Name)+fmt.Sprintf(format, a...))
	}

	// The columns, by their headings.
	names := map[string]string{}
	for _, c := range TableColumns {
		for _, h := range append([]string{c.Heading, c.Name}, c.Also...) {
			names[fold(h)] = c.Name
		}
	}
	cols := map[string]int{}
	if len(s.Rows) > 0 {
		for i, h := range s.Rows[0] {
			name, ok := names[fold(h)]
			if !ok || fold(h) == "" {
				continue // a column of notes
			}
			if _, dup := cols[name]; dup {
				sheetBad("見出し「%s」の列が 2 つあります（どちらを読むか決められません）", strings.TrimSpace(h))
				continue
			}
			cols[name] = i
		}
	}
	var missing []string
	for _, c := range TableColumns {
		if _, ok := cols[c.Name]; c.Required && !ok {
			missing = append(missing, c.Heading)
		}
	}
	if len(missing) > 0 {
		sheetBad("1 行目に、見出し「%s」がありません", strings.Join(missing, "」「"))
	}
	if len(problems) > 0 {
		return nil, problems
	}

	var rules []*Rule
	for ri := 1; ri < len(s.Rows); ri++ {
		row := s.Rows[ri]
		raw := func(col string) string {
			if i, ok := cols[col]; ok && i < len(row) {
				return row[i]
			}
			return ""
		}
		get := func(col string) string { return strings.TrimSpace(raw(col)) }
		id := get(colID)
		if id == "" || strings.HasPrefix(id, "#") || strings.HasPrefix(id, "＃") {
			continue
		}
		place := fmt.Sprintf("シート「%s」の %d 行目", s.Name, ri+1)
		r, ps := tableRule(get, raw, sc, eng)
		for _, p := range ps {
			problems = append(problems, fmt.Sprintf("%s の%s（%s）: %s", file, place, id, p))
		}
		if len(ps) == 0 {
			r.File, r.Place = file, place
			rules = append(rules, r)
		}
	}
	return rules, problems
}

// heading gives the heading of a column of a table of rules.
func heading(col string) string {
	for _, c := range TableColumns {
		if c.Name == col {
			return c.Heading
		}
	}
	return col
}

// tableRule makes the rule of one row of a table of rules.
func tableRule(get, raw func(string) string, sc *schema.Set, eng *tmpl.Engine) (*Rule, []string) {
	var problems []string
	bad := func(format string, a ...any) { problems = append(problems, fmt.Sprintf(format, a...)) }

	r := &Rule{ID: get(colID), Title: get(colTitle)}
	if why := badID(r.ID, false); why != "" {
		bad("%s", strings.Replace(why, "id「", "ID「", 1))
	}
	if r.Title == "" {
		bad("題名が要ります")
	}
	switch sev := get(colSeverity); {
	case sev == "":
		bad("重さが要ります（エラー・警告・情報）")
	case severityOf(sev) == "":
		bad("重さ「%s」は使えません（エラー・警告・情報）", sev)
	default:
		r.Severity = severityOf(sev)
	}
	r.Devices = sheet.Items(get(colDevices))
	if len(r.Devices) == 0 {
		r.Devices = []string{"*"}
	}
	kind := get(colKind)
	switch {
	case kind == "":
		bad("種類が要ります（%s）", strings.Join(Kinds(), "・"))
		return nil, problems
	case kindOf(kind) == "":
		bad("種類「%s」は使えません（%s）", kind, strings.Join(Kinds(), "・"))
		return nil, problems
	}
	r.Kind = kindOf(kind)

	// The cells a kind of rule does not use have to be empty: a value the
	// tool passes over would read as checked.
	var uses []string
	switch r.Kind {
	case Require, Forbid:
		uses = []string{colText, colMatch, colUnder}
	case Expr:
		uses = []string{colTable, colWhere, colExpr}
	case Unique:
		uses = []string{colTable, colColumn, colWhere, colScope}
	case Equal:
		uses = []string{colTable, colColumn, colWhere}
	}
	var extra []string
	for _, col := range []string{colText, colMatch, colUnder, colTable, colColumn, colWhere, colExpr, colScope} {
		if get(col) != "" && !has(uses, col) {
			extra = append(extra, heading(col))
		}
	}
	if len(extra) > 0 {
		bad("種類が「%s」のルールには、「%s」を書けません", r.KindTitle(), strings.Join(extra, "」「"))
	}
	expr := func(col, src string) {
		if src == "" {
			return
		}
		if err := eng.Check("", "{{ capture("+src+") }}"); err != nil {
			if col == colExpr {
				bad("式を読めません: %v", err)
			} else {
				bad("%sの式を読めません: %v", heading(col), err)
			}
		}
	}

	switch r.Kind {
	case Require, Forbid:
		r.Match = matchOf(get(colMatch))
		if r.Match == "" {
			bad("書き方「%s」は使えません（%s）", get(colMatch), strings.Join(Matches, "・"))
			return nil, problems
		}
		line := func(col string) (string, string, *regexp.Regexp) {
			text := get(col)
			if r.Match == MatchRegexp {
				text = strings.Trim(raw(col), "\r\n")
			}
			switch {
			case strings.TrimSpace(text) == "":
				return "", "", nil
			case strings.ContainsAny(text, "\r\n"):
				bad("%sは 1 行で書きます", heading(col))
				return text, "", nil
			}
			pat := LinePattern(text, r.Match)
			re, err := regexp.Compile(pat)
			if err != nil {
				bad("%sの正規表現を読めません: %v", heading(col), err)
				return text, pat, nil
			}
			return text, pat, re
		}
		if r.Text, r.Pattern, r.line = line(colText); r.Text == "" {
			bad("文面が要ります（探す行）")
		}
		r.UnderText, r.Under, r.under = line(colUnder)
	case Expr:
		r.Where, r.Expr = get(colWhere), get(colExpr)
		if r.Expr == "" {
			bad("式が要ります")
		}
		expr(colExpr, r.Expr)
		expr(colWhere, r.Where)
	case Unique, Equal:
		r.Where = get(colWhere)
		expr(colWhere, r.Where)
		switch scope := get(colScope); fold(scope) {
		case "", fold(ScopeCase), "project", "case":
		case fold(ScopeDevice), "device":
			r.InDevice = true
		default:
			bad("範囲「%s」は使えません（%s か %s。空なら%s）", scope, ScopeCase, ScopeDevice, ScopeCase)
		}
	}
	if r.Kind == Expr || r.Kind == Unique || r.Kind == Equal {
		tab := get(colTable)
		t := findTable(sc, tab)
		switch {
		case tab == "":
			bad("表が要ります")
		case t == nil:
			bad("表「%s」は、表の定義にありません（パラメータブックのシート名か、内部の名前で書きます）", tab)
		default:
			r.Table = t.Name
		}
		if r.Kind != Expr {
			col := get(colColumn)
			switch {
			case col == "":
				bad("列が要ります")
			case t == nil:
			case findColumn(t, col) == nil:
				bad("表「%s」に、列「%s」はありません（見出しか、内部の名前で書きます）", tab, col)
			default:
				r.Column = findColumn(t, col).Name
			}
		}
	}
	return r, problems
}

func has(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
