package ops

import (
	"sort"
	"strings"

	"github.com/kojio145/configchief/internal/check"
)

// What the check of new configurations tells of a finding beyond its
// message (spec 14.37.1), and the same finding of many devices put on one
// row (spec 14.37.2).

// FindingWhat tells where a finding set beside a base is and what differs,
// in a line: the table, its row, the column and the evidence
// ("OSPF インタフェース（…）の「コスト」: 旧=20、新=10"). The messages of
// those checks say only that something differs. "" for any other finding:
// its message tells it already.
func (e *Env) FindingWhat(f check.Finding) string {
	switch {
	case check.Kind(f.RuleID) == "M", check.Kind(f.RuleID) == "S":
	case f.RuleID == "N-911", f.RuleID == "N-912", f.RuleID == "N-913":
	default:
		return ""
	}
	place := ""
	if f.Ref.Table != "" {
		place = e.tableTitle(f.Ref.Table)
		if k := e.keyLabel(f.Ref.Table, f.Ref.Key); k != "" {
			place += "（" + k + "）"
		}
		if f.Ref.Column != "" {
			place += "の「" + e.columnTitle(f.Ref.Table, f.Ref.Column) + "」"
		}
	}
	var ev []string
	for _, kv := range f.Evidence {
		name := kv.Name
		// The evidence of a row that is on one side only names its columns
		// by their IDs: the titles are what a person reads.
		if t := e.Schema.Table(f.Ref.Table); t != nil && t.Column(name) != nil {
			name = e.columnTitle(f.Ref.Table, name)
		}
		ev = append(ev, name+"="+kv.Value)
	}
	switch {
	case place == "":
		return strings.Join(ev, "、")
	case len(ev) == 0:
		return place
	}
	return place + ": " + strings.Join(ev, "、")
}

// FindingShort is FindingWhat without the table and the row, for the
// narrow place on the right of a line of the text, which is in that row
// already: the column and the evidence ("「コスト」: 旧=20、新=10").
func (e *Env) FindingShort(f check.Finding) string {
	if e.FindingWhat(f) == "" {
		return ""
	}
	var ev []string
	for _, kv := range f.Evidence {
		name := kv.Name
		if t := e.Schema.Table(f.Ref.Table); t != nil && t.Column(name) != nil {
			name = e.columnTitle(f.Ref.Table, name)
		}
		ev = append(ev, name+"="+kv.Value)
	}
	out := strings.Join(ev, "、")
	if f.Ref.Table != "" && f.Ref.Column != "" {
		out = "「" + e.columnTitle(f.Ref.Table, f.Ref.Column) + "」: " + out
	}
	return out
}

// configFixes is how the findings of the checks of the book are put right
// in the check of new configurations, where no book is written: the file
// of the new configuration is what a person changes.
var configFixes = map[string]string{
	"M-403": "新しい機器にも要る設定なら、新コンフィグのファイルにその設定の行を足します。要らなくなった設定なら、承認します。",
	"M-404": "わざと足した設定なら、承認します。間違って入った行なら、新コンフィグのファイルから消します。",
	"M-405": "わざと変えた値なら、承認します。写し間違いなら、新コンフィグのファイルの指摘の行を旧の値に直します。",
	"S-501": "一覧が正しいなら、新コンフィグのファイルにその設定を足します。一覧の方が古いなら、承認します。",
	"S-503": "一覧が正しいなら、新コンフィグのファイルの指摘の行を一覧の値に直します。新コンフィグが正しいなら、承認し、一覧を出した人に知らせます。",
}

// ccFixLead goes before a way to put right that speaks of the sheets and
// the cells of a book.
const ccFixLead = "このチェックでは、新コンフィグのファイルの指摘の行を直します（下の「シート」「セル」は、その設定の行のことです）。"

// ConfigFix is how a finding of the check of new configurations is put
// right (spec 14.37.1): the words of check.Fix, said for a check that
// writes no book.
func ConfigFix(ruleID string) string {
	if s, ok := configFixes[ruleID]; ok {
		return s
	}
	fix := check.Fix(ruleID)
	if fix == "" || check.Kind(ruleID) == "N" {
		return fix
	}
	if strings.Contains(fix, "シート") || strings.Contains(fix, "セル") || strings.Contains(fix, "パラメータブック") {
		return ccFixLead + fix
	}
	return fix
}

// plainLine gives the line a pattern asks for when the pattern is that one
// line and nothing else ("^no ip source-route$"); any other pattern is
// given as it is (spec 14.37.1).
func plainLine(pattern string) string {
	if !strings.HasPrefix(pattern, "^") || !strings.HasSuffix(pattern, "$") || len(pattern) < 3 {
		return pattern
	}
	body := pattern[1 : len(pattern)-1]
	var sb strings.Builder
	for i := 0; i < len(body); i++ {
		c := body[i]
		if c == '\\' {
			// An escaped sign is that sign; an escaped letter is a class.
			if i+1 >= len(body) || isWord(body[i+1]) {
				return pattern
			}
			i++
			sb.WriteByte(body[i])
			continue
		}
		if strings.IndexByte(".*+?()[]{}|^$", c) >= 0 {
			return pattern
		}
		sb.WriteByte(c)
	}
	return sb.String()
}

func isWord(c byte) bool {
	return c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// FindingKind is the same finding of many devices as one row.
type FindingKind struct {
	Key      string // tells the kinds apart; the same from run to run
	RuleID   string // N-903
	CaseRule string // B-115 ("" = a check of the tool)
	Severity string // the heaviest of its findings
	Title    string
	Devices  []string // the devices it is on, in the order of their names ("" = the case as a whole, last)
	Findings []Judged
	Open     int // errors and warnings not approved
	Approved int
	Info     int
	Fixes    int // not approved and not to be approved (N-902)
}

// kindOf tells which kind a finding is of, and how the kind is named.
func (e *Env) kindOf(f Judged) (key, title string) {
	rule, _ := check.Lookup(f.RuleID)
	switch {
	case f.CaseRule != "":
		// "B-115 title: 含むべき行がありません": the rule and what it found.
		return f.RuleID + "\x00" + f.CaseRule, f.Message
	case f.RuleID == "N-901":
		text := ""
		for _, kv := range f.Evidence {
			if kv.Name == "行" {
				text = kv.Value
			}
		}
		return f.RuleID + "\x00" + text, "読めなかった行: " + text
	case e.FindingWhat(f.Finding) != "" && f.Ref.Table != "":
		place := e.tableTitle(f.Ref.Table)
		if f.Ref.Column != "" {
			place += "の「" + e.columnTitle(f.Ref.Table, f.Ref.Column) + "」"
		}
		return f.RuleID + "\x00" + f.Ref.Table + "\x00" + f.Ref.Column, f.Message + "（" + place + "）"
	case rule.Title != "":
		return f.RuleID, rule.Title
	}
	return f.RuleID + "\x00" + f.Message, f.Message
}

// FindingKinds puts the findings of a check of new configurations together
// by kind (spec 14.37.2): not approved errors first, then warnings, those
// all approved, information; within, the kind of more devices first.
func (e *Env) FindingKinds(o *ConfigCheckOutcome) []FindingKind {
	index := map[string]int{}
	var out []FindingKind
	seen := map[string]map[string]bool{}
	for _, f := range o.Items {
		key, title := e.kindOf(f)
		i, ok := index[key]
		if !ok {
			i = len(out)
			index[key] = i
			out = append(out, FindingKind{Key: key, RuleID: f.RuleID, CaseRule: f.CaseRule, Severity: f.Severity, Title: title})
			seen[key] = map[string]bool{}
		}
		k := &out[i]
		k.Findings = append(k.Findings, f)
		if !seen[key][f.Device] {
			seen[key][f.Device] = true
			k.Devices = append(k.Devices, f.Device)
		}
		if sevRank(f.Severity) > sevRank(k.Severity) {
			k.Severity = f.Severity
		}
		switch {
		case f.Severity == check.Info:
			k.Info++
		case f.Approval != nil:
			k.Approved++
		case !check.Approvable(f.RuleID):
			k.Fixes++
			k.Open++
		default:
			k.Open++
		}
	}
	rank := func(k *FindingKind) int {
		switch {
		case k.Open > 0 && k.openError():
			return 0
		case k.Open > 0:
			return 1
		case k.Approved > 0:
			return 2
		}
		return 3
	}
	for i := range out {
		sort.SliceStable(out[i].Devices, func(a, b int) bool {
			x, y := out[i].Devices[a], out[i].Devices[b]
			if (x == "") != (y == "") {
				return y == ""
			}
			return x < y
		})
	}
	sort.SliceStable(out, func(a, b int) bool {
		x, y := &out[a], &out[b]
		if rx, ry := rank(x), rank(y); rx != ry {
			return rx < ry
		}
		if len(x.Devices) != len(y.Devices) {
			return len(x.Devices) > len(y.Devices)
		}
		if x.RuleID != y.RuleID {
			return x.RuleID < y.RuleID
		}
		return x.Key < y.Key
	})
	return out
}

func sevRank(s string) int {
	switch s {
	case check.Error:
		return 2
	case check.Warning:
		return 1
	}
	return 0
}

// openError tells whether an error of the kind is not approved.
func (k *FindingKind) openError() bool {
	for _, f := range k.Findings {
		if f.Approval == nil && f.Severity == check.Error {
			return true
		}
	}
	return false
}

// Tone is the tone of the kind, as the cells of the table of signals have
// it: the heaviest of what is not approved.
func (k *FindingKind) Tone() string {
	switch {
	case k.Open > 0 && k.openError():
		return ToneFail
	case k.Open > 0:
		return ToneCheck
	case k.Approved > 0:
		return ToneApproved
	}
	return ToneInfo
}
