package ops

import (
	"bytes"
	"fmt"
	"os"
	"time"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/caserule"
	"github.com/kojio145/configchief/internal/fsx"
)

// RulesTemplate is where the template of the table of rules is written, from
// the case folder.
const RulesTemplate = "rules/rules.xlsx"

// WriteRulesTemplate writes the template of the table of rules,
// rules/rules.xlsx, when there is none (appendix C 4.5): the headings, the
// lists to choose from, a note on each heading and rows of examples that
// begin with "#" (rows the tool does not read). A file there already is not
// written over. It gives the path written, from the case folder.
func (e *Env) WriteRulesTemplate(now time.Time) (string, error) {
	path := e.Proj.Path(RulesTemplate)
	if _, err := os.Stat(path); err == nil {
		return "", fmt.Errorf("%s は既にあるため、書きませんでした（上書きしません）。ひな形が要るときは、今のファイルの名前を変えてから、もう一度実行してください", RulesTemplate)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("%s を確かめられません（%s）", RulesTemplate, fsx.Why(err))
	}
	var buf bytes.Buffer
	if err := book.WriteGrids(&buf, []book.Grid{e.rulesTemplateGrid()}); err != nil {
		return "", err
	}
	if err := os.MkdirAll(e.Proj.Path("rules"), 0o755); err != nil {
		return "", fmt.Errorf("rules を作れません（%s）", fsx.Why(err))
	}
	if err := fsx.WriteAtomic(path, buf.Bytes(), 0o644); err != nil {
		return "", fmt.Errorf("%s を書けません（%s）", RulesTemplate, fsx.Why(err))
	}
	return RulesTemplate, nil
}

// rulesTemplateGrid makes the sheet of the template. The examples name the
// tables and the columns by the names of the sheets and the headings of the
// book, as a person would.
func (e *Env) rulesTemplateGrid() book.Grid {
	g := book.Grid{Name: caserule.SheetName, Notes: map[int]string{}, Choices: map[int][]string{}}
	place := map[string]int{}
	for i, c := range caserule.TableColumns {
		g.Header = append(g.Header, c.Heading)
		g.Notes[i] = c.Note
		place[c.Heading] = i
	}
	g.Choices[place["重さ"]] = caserule.Severities
	g.Choices[place["種類"]] = caserule.Kinds()
	g.Choices[place["書き方"]] = caserule.Matches
	g.Choices[place["範囲"]] = []string{caserule.ScopeCase, caserule.ScopeDevice}

	title := func(table, column string) (string, string) {
		t := e.Schema.Table(table)
		if t == nil {
			return table, column
		}
		if column == "" {
			return t.Title.JA, ""
		}
		if c := t.Column(column); c != nil {
			return t.Title.JA, c.Title.JA
		}
		return t.Title.JA, column
	}
	ifs, _ := title("interfaces", "")
	ntp, server := title("ntp_servers", "server")
	_, ipv4 := title("interfaces", "ipv4")
	kinds := caserule.Kinds()
	examples := []map[string]string{
		{"ID": "#P-001", "題名": "SSH の版 2 を指定している", "重さ": "エラー", "対象の機器": "vendor:cisco_ios",
			"種類": kinds[0], "文面": "ip ssh version 2", "書き方": caserule.MatchExact},
		{"ID": "#P-002", "題名": "HTTP サーバを止めている", "重さ": "エラー", "対象の機器": "vendor:cisco_ios",
			"種類": kinds[1], "文面": "ip http server", "書き方": caserule.MatchExact},
		{"ID": "#P-003", "題名": "VTY で telnet を受け付けない", "重さ": "警告", "対象の機器": "rt-*",
			"種類": kinds[1], "文面": "transport input *telnet*", "書き方": caserule.MatchExact, "親の行": "line vty *"},
		{"ID": "#P-004", "題名": "WAN 側の IF には入力 ACL がある", "重さ": "警告",
			"種類": kinds[2], "表": ifs, "条件": "'WAN' in row.description", "式": "row.acl_in != ''"},
		{"ID": "#P-005", "題名": "NTP サーバを全台でそろえる", "重さ": "警告",
			"種類": kinds[4], "表": ntp, "列": server},
		{"ID": "#P-006", "題名": "ループバックのアドレスは重複しない", "重さ": "エラー",
			"種類": kinds[3], "表": ifs, "列": ipv4, "条件": "row.kind == 'loopback'", "範囲": caserule.ScopeCase},
	}
	for _, ex := range examples {
		row := make([]string, len(g.Header))
		for h, v := range ex {
			row[place[h]] = v
		}
		g.Rows = append(g.Rows, row)
	}
	return g
}
