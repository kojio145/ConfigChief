package caserule

import (
	"bytes"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/tmpl"
)

// table makes an xlsx file of one sheet.
func table(t *testing.T, name string, header []string, rows ...[]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := book.WriteGrids(&buf, []book.Grid{{Name: name, Header: header, Rows: rows}}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// The headings of the tables of the tests: in an order of their own, with a
// column of notes, and some of them in English.
var testHeader = []string{"メモ", "ID", "Title", "重さ", "種類", "対象の機器", "文面", "書き方", "親の行", "表", "列", "条件", "式", "範囲"}

func trow(cells map[string]string) []string {
	row := make([]string, len(testHeader))
	for i, h := range testHeader {
		row[i] = cells[h]
	}
	return row
}

func TestParseTable(t *testing.T) {
	sc := load(t)
	data := table(t, "ルール", testHeader,
		trow(map[string]string{"ID": "#P-000", "Title": "記入例", "重さ": "エラー", "種類": "含むべき行", "文面": "x"}),
		trow(map[string]string{"メモ": "ID の無い書きかけの行", "Title": "書きかけ", "種類": "どれでもない"}),
		trow(map[string]string{"ID": " P-001 ", "Title": "SSH の版 2", "重さ": "エラー", "種類": "含むべき行", "文面": "  ip  ssh version 2 ", "対象の機器": "rt-a01、rt-a02"}),
		trow(map[string]string{"ID": "P-002", "Title": "NTP の行", "重さ": "warning", "種類": "含むべき行", "文面": "ntp server", "書き方": "で始まる"}),
		trow(map[string]string{"ID": "P-003", "Title": "telnet を使わない", "重さ": "警告", "種類": "含んではいけない行", "文面": "telnet", "書き方": "を含む", "親の行": "line vty *"}),
		trow(map[string]string{"ID": "P-004", "Title": "ログの送り先", "重さ": "情報", "種類": "含むべき行", "文面": `^logging host 192\.0\.2\.\d+$`, "書き方": "正規表現"}),
		trow(map[string]string{"ID": "P-005", "Title": "名前の形", "重さ": "エラー", "種類": "require_line", "文面": "hostname rt-a0?", "書き方": "exact"}),
		trow(map[string]string{"ID": "P-006", "Title": "WAN 側の IF", "重さ": "警告", "種類": "行ごとの式", "表": "インタフェース", "条件": "'WAN' in row.description", "式": "row.acl_in != ''"}),
		trow(map[string]string{"ID": "P-007", "Title": "ループバックの重複", "重さ": "エラー", "種類": "値の重複", "表": "Interfaces", "列": "IPv4 アドレス", "条件": "row.kind == 'loopback'", "範囲": "機器の中"}),
		trow(map[string]string{"ID": "P-008", "Title": "NTP をそろえる", "重さ": "警告", "種類": "機器の間でそろえる値", "表": "ntp_servers", "列": "server"}),
		trow(map[string]string{"ID": "P-009", "Title": "重複（案件の中）", "重さ": "エラー", "種類": "値の重複", "表": "interfaces", "列": "ipv4", "範囲": "案件の中"}),
	)
	rs, problems := ParseTable("rules/table.xlsx", data, sc, tmpl.New(tmpl.Options{}))
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	got := map[string]*Rule{}
	var ids []string
	for _, r := range rs {
		got[r.ID] = r
		ids = append(ids, r.ID)
	}
	if want := []string{"P-001", "P-002", "P-003", "P-004", "P-005", "P-006", "P-007", "P-008", "P-009"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("rules %v, want %v", ids, want)
	}
	r := got["P-001"]
	if r.Kind != Require || r.Severity != "error" || r.File != "rules/table.xlsx" || r.Place != "シート「ルール」の 4 行目" ||
		!reflect.DeepEqual(r.Devices, []string{"rt-a01", "rt-a02"}) || r.Text != "ip  ssh version 2" || r.Match != MatchExact ||
		r.Pattern != `(?i)^ip\s+ssh\s+version\s+2$` {
		t.Errorf("P-001 = %+v", r)
	}
	if r := got["P-002"]; r.Severity != "warning" || r.Match != MatchPrefix || !reflect.DeepEqual(r.Devices, []string{"*"}) {
		t.Errorf("P-002 = %+v", r)
	}
	if r := got["P-003"]; r.Kind != Forbid || r.UnderText != "line vty *" || r.Under != `(?i)line\s+vty\s+.*` {
		t.Errorf("P-003 = %+v", r)
	}
	if r := got["P-004"]; r.Severity != "info" || r.Pattern != `^logging host 192\.0\.2\.\d+$` {
		t.Errorf("P-004 = %+v", r)
	}
	if r := got["P-006"]; r.Kind != Expr || r.Table != "interfaces" || r.Where == "" || r.Expr != "row.acl_in != ''" {
		t.Errorf("P-006 = %+v", r)
	}
	if r := got["P-007"]; r.Kind != Unique || r.Table != "interfaces" || r.Column != "ipv4" || !r.InDevice {
		t.Errorf("P-007 = %+v", r)
	}
	if r := got["P-008"]; r.Kind != Equal || r.Table != "ntp_servers" || r.Column != "server" || r.CheckID() != "G-612" {
		t.Errorf("P-008 = %+v", r)
	}
	if r := got["P-009"]; r.InDevice {
		t.Errorf("P-009 = %+v", r)
	}

	// How the lines are matched: the case and the spaces are not looked at.
	text := Text{
		Lines: []string{
			"HOSTNAME rt-a01",
			"IP SSH   Version 2",
			"ntp server 192.0.2.123 prefer",
			"logging host 192.0.2.10",
			"line vty 0 4",
			" transport input TELNET ssh",
			"line con 0",
			" transport input telnet",
		},
		Shown: func(i int) string { return "" },
	}
	text.Shown = func(i int) string { return text.Lines[i-1] }
	for id, want := range map[string]int{"P-001": 0, "P-002": 0, "P-003": 1, "P-004": 0, "P-005": 0} {
		fs := got[id].Lines("rt-a01", text)
		if len(fs) != want {
			t.Errorf("%s: %d findings, want %d: %+v", id, len(fs), want, fs)
		}
		if id == "P-003" && len(fs) == 1 && fs[0].Line != 6 {
			t.Errorf("P-003 at line %d", fs[0].Line)
		}
	}
	// What a finding shows: the line as written, and how it is matched.
	text.Lines = []string{"hostname rt-a10"}
	fs := got["P-005"].Lines("rt-a01", text)
	if len(fs) != 1 || fs[0].Evidence[1].Name != "探す行" || fs[0].Evidence[1].Value != "hostname rt-a0?（そのまま）" {
		t.Errorf("P-005 = %+v", fs)
	}
}

func TestLinePattern(t *testing.T) {
	for _, c := range []struct{ text, match, line string }{
		{"ip ssh version 2", MatchExact, "ip ssh version 2"},
		{"ip ssh version 2", MatchExact, "IP  SSH VERSION 2"},
		{"snmp-server community *", MatchExact, "snmp-server community sample RO"},
		{"a.b", MatchExact, "a.b"},
		{"service *", MatchPrefix, "service password-encryption"},
		{"vty", MatchContains, "line vty 0 4"},
		{"(x)", MatchContains, "a (x) b"},
	} {
		re := LinePattern(c.text, c.match)
		if !mustCompile(t, re).MatchString(c.line) {
			t.Errorf("%q (%s) = %s does not hit %q", c.text, c.match, re, c.line)
		}
	}
	for _, c := range []struct{ text, match, line string }{
		{"ip ssh version 2", MatchExact, "ip ssh version 20"},
		{"a.b", MatchExact, "axb"},
		{"hostname rt-a0?", MatchExact, "hostname rt-a0"},
		{"ip http", MatchPrefix, "no ip http server"},
		{"*", MatchRegexp, "anything"},
	} {
		re := LinePattern(c.text, c.match)
		if c.match == MatchRegexp {
			if _, err := compile(re); err == nil {
				t.Errorf("%q as a regular expression should not compile", c.text)
			}
			continue
		}
		if mustCompile(t, re).MatchString(c.line) {
			t.Errorf("%q (%s) = %s hits %q", c.text, c.match, re, c.line)
		}
	}
}

func TestParseTableFaults(t *testing.T) {
	sc := load(t)
	eng := tmpl.New(tmpl.Options{})
	// The whole file.
	for _, c := range []struct {
		data []byte
		want string
	}{
		{table(t, "Sheet", testHeader), "rules/x.xlsx: シート「ルール」がありません"},
		{table(t, "ルール", []string{"ID", "題名", "メモ"}), "見出し「重さ」「種類」がありません"},
		{table(t, "ルール", []string{"ID", "題名", "重さ", "種類", "Kind"}), "見出し「Kind」の列が 2 つあります"},
		{[]byte("PK\x03\x04 broken"), "rules/x.xlsx: 読めません"},
	} {
		rs, ps := ParseTable("rules/x.xlsx", c.data, sc, eng)
		if len(rs) != 0 || len(ps) != 1 || !strings.Contains(ps[0], c.want) {
			t.Errorf("want %q: %v %v", c.want, rs, ps)
		}
	}

	// Each row has its faults told, with the file, the sheet and the row.
	rows := []map[string]string{
		{"ID": "P-101", "Title": "種類が知らない", "重さ": "エラー", "種類": "行がある"},
		{"ID": "P-102", "Title": "重さが知らない", "重さ": "致命", "種類": "含むべき行", "文面": "x"},
		{"ID": "P-103", "Title": "正規表現が読めない", "重さ": "エラー", "種類": "含むべき行", "文面": "(x", "書き方": "正規表現"},
		{"ID": "P-104", "Title": "表が無い", "重さ": "エラー", "種類": "行ごとの式", "表": "no_such_table", "式": "true"},
		{"ID": "P-105", "Title": "列が無い", "重さ": "エラー", "種類": "値の重複", "表": "interfaces", "列": "no_such_column"},
		{"ID": "P-106", "Title": "書き方が知らない", "重さ": "エラー", "種類": "含むべき行", "文面": "x", "書き方": "あいまい"},
		{"ID": "P-107", "Title": "範囲が知らない", "重さ": "エラー", "種類": "値の重複", "表": "interfaces", "列": "ipv4", "範囲": "拠点の中"},
		{"ID": "N-901", "Title": "ツールの形", "重さ": "エラー", "種類": "含むべき行", "文面": "x"},
		{"ID": "B-101", "Title": "基本ルールの形", "重さ": "エラー", "種類": "含むべき行", "文面": "x"},
		{"ID": "P-110", "Title": "種類に合わない欄", "重さ": "エラー", "種類": "含むべき行", "文面": "x", "表": "interfaces", "式": "true"},
		{"ID": "P-111", "Title": "文面が無い", "重さ": "エラー", "種類": "含んではいけない行"},
		{"ID": "P-112", "Title": "式が無い", "重さ": "エラー", "種類": "行ごとの式", "表": "interfaces"},
		{"ID": "P-113", "Title": "式が読めない", "重さ": "エラー", "種類": "行ごとの式", "表": "interfaces", "式": "row.(("},
		{"ID": "P-114", "Title": "2 行の文面", "重さ": "エラー", "種類": "含むべき行", "文面": "a\nb"},
		{"ID": "P-115", "重さ": "エラー", "種類": "含むべき行", "文面": "x"},
		{"ID": "P-116", "Title": "重さが無い", "種類": "含むべき行", "文面": "x"},
		{"ID": "P-117", "Title": "列が要る", "重さ": "エラー", "種類": "機器の間でそろえる値", "表": "ntp_servers"},
		{"ID": "P-118", "Title": "範囲はそろえる値に書けない", "重さ": "エラー", "種類": "機器の間でそろえる値", "表": "ntp_servers", "列": "server", "範囲": "機器の中"},
		{"ID": "G-610", "Title": "ツールの形", "重さ": "エラー", "種類": "含むべき行", "文面": "x"},
		{"ID": "P-120", "Title": "種類が無い", "重さ": "エラー"},
		{"ID": "P-121", "Title": "親の行が読めない", "重さ": "エラー", "種類": "含むべき行", "文面": "x", "親の行": "[", "書き方": "正規表現"},
	}
	var cells [][]string
	for _, r := range rows {
		cells = append(cells, trow(r))
	}
	rs, problems := ParseTable("rules/bad.xlsx", table(t, "ルール", testHeader, cells...), sc, eng)
	if len(rs) != 0 {
		t.Errorf("%d rules read from a table where every rule is wrong", len(rs))
	}
	for _, want := range []string{
		"rules/bad.xlsx のシート「ルール」の 2 行目（P-101）: 種類「行がある」は使えません",
		"3 行目（P-102）: 重さ「致命」は使えません",
		"（P-103）: 文面の正規表現を読めません",
		"（P-104）: 表「no_such_table」は、表の定義にありません",
		"（P-105）: 表「interfaces」に、列「no_such_column」はありません",
		"（P-106）: 書き方「あいまい」は使えません",
		"（P-107）: 範囲「拠点の中」は使えません",
		"（N-901）: ID「N-901」は、ツールのチェックと同じ形",
		"（B-101）: ID「B-101」は、パックに同梱する基本ルールと同じ形",
		"（P-110）: 種類が「含むべき行」のルールには、「表」「式」を書けません",
		"（P-111）: 文面が要ります",
		"（P-112）: 式が要ります",
		"（P-113）: 式を読めません",
		"（P-114）: 文面は 1 行で書きます",
		"（P-115）: 題名が要ります",
		"（P-116）: 重さが要ります",
		"（P-117）: 列が要ります",
		"（P-118）: 種類が「機器の間でそろえる値」のルールには、「範囲」を書けません",
		"（G-610）: ID「G-610」は、ツールのチェックと同じ形",
		"（P-120）: 種類が要ります",
		"（P-121）: 親の行の正規表現を読めません",
	} {
		found := false
		for _, p := range problems {
			found = found || strings.Contains(p, want)
		}
		if !found {
			t.Errorf("no fault told like %q", want)
		}
	}
	if t.Failed() {
		t.Log(strings.Join(problems, "\n"))
	}
}

func TestBasicIDs(t *testing.T) {
	sc := load(t)
	eng := tmpl.New(tmpl.Options{})
	yaml := func(id string) []byte {
		return []byte("rules:\n  - {id: " + id + ", title: x, severity: warning, devices: 'vendor:cisco_ios', require_line: '^end$'}\n")
	}
	for _, c := range []struct {
		id          string
		caseOK, bOK bool
	}{
		{"P-001", true, false},
		{"B-101", false, true},
		{"b-102", false, true},
		{"N-901", false, false},
		{"n-905", false, false},
		{"G-610", false, false},
		{"NB-1", true, false},
	} {
		_, ps := Parse("rules/x.yaml", yaml(c.id), sc, eng)
		if (len(ps) == 0) != c.caseOK {
			t.Errorf("a rule of a case with the id %s: %v", c.id, ps)
		}
		_, ps = ParseBasic("packs/x/rules.yaml", yaml(c.id), sc, eng)
		if (len(ps) == 0) != c.bOK {
			t.Errorf("a bundled rule with the id %s: %v", c.id, ps)
		}
	}
}

func TestDoubledAcrossFiles(t *testing.T) {
	sc := load(t)
	eng := tmpl.New(tmpl.Options{})
	a, _ := Parse("rules/a.yaml", []byte("rules:\n  - {id: P-001, title: x, severity: error, require_line: '^end$'}\n"), sc, eng)
	b, ps := ParseTable("rules/b.xlsx", table(t, "ルール", testHeader,
		trow(map[string]string{"ID": "p-001", "Title": "y", "重さ": "エラー", "種類": "含むべき行", "文面": "end"})), sc, eng)
	if len(ps) != 0 {
		t.Fatal(ps)
	}
	d := Doubled(append(a, b...))
	if len(d) != 1 || d[0] != "rules/b.xlsx のシート「ルール」の 2 行目（p-001）: 同じ id が rules/a.yaml の P-001 にもあります" {
		t.Errorf("doubled = %v", d)
	}
}

func TestTargetsModelAndPattern(t *testing.T) {
	sc := load(t)
	ds := dataset(t, sc,
		"devices hostname=rt-a01 vendor=cisco_ios model=sample-model-1",
		"devices hostname=RT-A02 vendor=cisco_ios model=sample-model-2",
		"devices hostname=sw-a01 vendor=nec_qx model=Sample-Model-1",
		"devices hostname=rt-b01 vendor=nec_ix",
	)
	for devices, want := range map[string]string{
		"model:sample-model-1":       "rt-a01 sw-a01",
		"model: SAMPLE-MODEL-2":      "RT-A02",
		"rt-a*":                      "rt-a01 RT-A02",
		"*-a01":                      "rt-a01 sw-a01",
		"rt-*, model:sample-model-1": "rt-a01 RT-A02 sw-a01 rt-b01",
		"model:no-such-model":        "",
		"rt-c*":                      "",
		"*":                          "rt-a01 RT-A02 sw-a01 rt-b01",
	} {
		rs, ps := Parse("rules/x.yaml", []byte("rules:\n  - {id: P-001, title: x, severity: error, devices: '"+devices+"', require_line: '^end$'}\n"), sc, tmpl.New(tmpl.Options{}))
		if len(ps) != 0 {
			t.Fatal(ps)
		}
		if got := strings.Join(rs[0].Targets(ds, vendorOf(ds)), " "); got != want {
			t.Errorf("%q: %q, want %q", devices, got, want)
		}
	}
}

func compile(re string) (*regexp.Regexp, error) { return regexp.Compile(re) }

func mustCompile(t *testing.T, re string) *regexp.Regexp {
	t.Helper()
	r, err := compile(re)
	if err != nil {
		t.Fatalf("%s: %v", re, err)
	}
	return r
}
