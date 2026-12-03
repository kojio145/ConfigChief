package ops

import (
	"bytes"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/caserule"
	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/sheet"
	"github.com/kojio145/configchief/internal/tmpl"
)

// rulesTable makes a table of rules (xlsx) of the headings of the template.
func rulesTable(t *testing.T, rows ...map[string]string) string {
	t.Helper()
	var header []string
	for _, c := range caserule.TableColumns {
		header = append(header, c.Heading)
	}
	var cells [][]string
	for _, r := range rows {
		row := make([]string, len(header))
		for i, h := range header {
			row[i] = r[h]
		}
		cells = append(cells, row)
	}
	var buf bytes.Buffer
	if err := book.WriteGrids(&buf, []book.Grid{{Name: caserule.SheetName, Header: header, Rows: cells}}); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// uncomment gives the table of rules of a file with the "#" taken off the
// IDs: the examples become rules.
func uncomment(t *testing.T, data []byte) string {
	t.Helper()
	b, err := sheet.Read(data)
	if err != nil {
		t.Fatal(err)
	}
	s := b.Sheets[0]
	var buf bytes.Buffer
	var rows [][]string
	for _, r := range s.Rows[1:] {
		r = append([]string(nil), r...)
		r[0] = strings.TrimPrefix(r[0], "#")
		rows = append(rows, r)
	}
	if err := book.WriteGrids(&buf, []book.Grid{{Name: s.Name, Header: s.Rows[0], Rows: rows}}); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestRulesTemplate(t *testing.T) {
	e := newCase(t, nil)
	if err := os.RemoveAll(e.Proj.Path("rules")); err != nil {
		t.Fatal(err)
	}
	rel, err := e.WriteRulesTemplate(at)
	if err != nil || rel != "rules/rules.xlsx" {
		t.Fatalf("%q, %v", rel, err)
	}
	data, err := os.ReadFile(e.Proj.Path(rel))
	if err != nil {
		t.Fatal(err)
	}

	// The headings, a note on each, the lists to choose from.
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if list := f.GetSheetList(); !reflect.DeepEqual(list, []string{"ルール"}) {
		t.Errorf("sheets %v", list)
	}
	head, _ := f.GetRows("ルール")
	if len(head) != 7 || head[0][0] != "ID" || head[0][1] != "題名" || head[0][4] != "種類" {
		t.Fatalf("rows %v", head)
	}
	if comments, _ := f.GetComments("ルール"); len(comments) != len(caserule.TableColumns) {
		t.Errorf("%d notes", len(comments))
	}
	dvs, _ := f.GetDataValidations("ルール")
	lists := map[string]string{}
	for _, dv := range dvs {
		lists[dv.Sqref[:1]] = dv.Formula1
	}
	for col, want := range map[string]string{"C": "警告", "E": "機器の間でそろえる値", "G": "正規表現", "M": "機器の中"} {
		if !strings.Contains(lists[col], want) {
			t.Errorf("the list of %s = %q", col, lists[col])
		}
	}
	f.Close()
	// Every example is a row the tool does not read.
	for _, r := range head[1:] {
		if !strings.HasPrefix(r[0], "#") {
			t.Errorf("example %v is read", r)
		}
	}
	rules, inputs, err := e.caseRules()
	if err != nil || len(rules) != 0 || len(inputs) != 1 || inputs[0].Path != rel || inputs[0].SHA256 != sha(data) {
		t.Errorf("%v %v %v", rules, inputs, err)
	}

	// A table there already is not written over.
	if err := os.WriteFile(e.Proj.Path(rel), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := e.WriteRulesTemplate(at); err == nil || !strings.Contains(err.Error(), "既にある") {
		t.Errorf("written again: %v", err)
	}
	if got, _ := os.ReadFile(e.Proj.Path(rel)); string(got) != "mine" {
		t.Error("the table was written over")
	}

	// The examples, with the "#" taken off, are rules that read and run.
	rs, problems := caserule.ParseTable(rel, []byte(uncomment(t, data)), e.Schema, tmpl.New(tmpl.Options{}))
	if len(problems) != 0 || len(rs) != 6 {
		t.Fatalf("%d rules: %v", len(rs), problems)
	}
	g := genCase(t, map[string]string{
		"input/new/rt-c01.txt": rendered(t, "cisco_ios"),
		"rules/rules.xlsx":     uncomment(t, data),
	})
	o, err := g.Generate(GenOptions{CheckOnly: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.CaseRules) != 6 {
		t.Fatalf("%d rules", len(o.CaseRules))
	}
	for _, it := range o.Items {
		if it.CaseRule != "" && strings.Contains(it.Message, "調べられません") {
			t.Errorf("an example does not run: %+v", it.Finding)
		}
	}
	// The rules of lines are for the device (the rules of rows may find no
	// row, or one device only, to look at).
	for _, id := range []string{"P-001", "P-002", "P-003"} {
		if s := statOf(t, g, o, id); s.State == wordNothing {
			t.Errorf("%s is for no device: %+v", id, s)
		}
	}
}

func TestCaseRulesOfTables(t *testing.T) {
	table := rulesTable(t,
		map[string]string{"ID": "#P-100", "題名": "記入例", "重さ": "エラー", "種類": "含むべき行", "文面": "x"},
		map[string]string{"ID": "P-002", "題名": "閉じたインタフェースを残さない", "重さ": "警告", "対象の機器": "RT-*",
			"種類": "含んではいけない行", "文面": "SHUTDOWN", "親の行": "interface *"},
		map[string]string{"ID": "P-003", "題名": "NTP サーバは全台で同じ", "重さ": "警告", "種類": "機器の間でそろえる値", "表": "NTP サーバ", "列": "サーバ"},
	)
	e := genCase(t, map[string]string{
		"input/new/rt-c01.txt": rendered(t, "cisco_ios"),
		"rules/a.yaml":         "rules:\n  - {id: P-001, title: SSH だけ, severity: error, under: '^line vty ', require_line: '^transport input ssh$'}\n",
		"rules/b.xlsx":         table,
	})
	o, err := e.Generate(GenOptions{CheckOnly: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, r := range o.CaseRules {
		ids = append(ids, r.ID)
	}
	if !reflect.DeepEqual(ids, []string{"P-001", "P-002", "P-003"}) {
		t.Fatalf("rules %v", ids)
	}
	p2 := itemsOfCase(o, "P-002")
	if len(p2) == 0 || p2[0].RuleID != "G-611" || p2[0].Severity != check.Warning || p2[0].Device != "rt-c01" ||
		!strings.HasPrefix(p2[0].Message, "P-002 閉じたインタフェースを残さない: ") {
		t.Fatalf("P-002 = %+v", p2)
	}
	found := false
	for _, in := range o.Inputs {
		found = found || in.Path == "rules/b.xlsx" && in.SHA256 == sha([]byte(table))
	}
	if !found {
		t.Errorf("inputs %v", o.Inputs)
	}

	// The faults of the tables stop everything, as those of YAML do; an ID
	// may not be in two files, whatever their kinds.
	for name, files := range map[string]map[string]string{
		"doubled": {
			"rules/a.yaml": "rules:\n  - {id: P-002, title: x, severity: error, require_line: '^end$'}\n",
			"rules/b.xlsx": table,
		},
		"fault": {"rules/c.xlsx": rulesTable(t, map[string]string{"ID": "P-001", "題名": "x", "重さ": "エラー", "種類": "なし"})},
		"xls":   {"rules/old.xls": "not read"},
		"sheet": {"rules/d.xlsx": func() string {
			var buf bytes.Buffer
			if err := book.WriteGrids(&buf, []book.Grid{{Name: "Sheet1", Header: []string{"ID"}}}); err != nil {
				t.Fatal(err)
			}
			return buf.String()
		}()},
	} {
		files["input/new/rt-c01.txt"] = rendered(t, "cisco_ios")
		e := genCase(t, files)
		_, err := e.Generate(GenOptions{}, at)
		want := map[string]string{
			"doubled": "rules/b.xlsx のシート「ルール」の 3 行目（P-002）: 同じ id が rules/a.yaml の P-002 にもあります",
			"fault":   "rules/c.xlsx のシート「ルール」の 2 行目（P-001）: 種類「なし」は使えません",
			"xls":     "rules/old.xls: ルールの表は .xlsx で保存します",
			"sheet":   "rules/d.xlsx: シート「ルール」がありません",
		}[name]
		if err == nil || !strings.Contains(err.Error(), "始めていません") || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
