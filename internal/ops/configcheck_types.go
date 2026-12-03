package ops

import (
	"strings"

	"github.com/kojio145/configchief/internal/check"
)

// The types the check of new configurations shares among its parts (spec
// 14.35, appendix C 7): the engine (configcheck.go), the report
// (configcheckdoc.go), the samples (samples.go), the bundled rules
// (basicrules.go) and the screen.

// The bases a check of new configurations can set the files beside (spec
// 14.35.4).
const (
	BaseBook      = "book"
	BaseOld       = "old"
	BaseCustomer  = "customer"
	BaseGenerated = "generated"
	BaseSamples   = "samples"
)

// ConfigBases lists the bases in the order they are shown.
var ConfigBases = []string{BaseBook, BaseOld, BaseCustomer, BaseGenerated, BaseSamples}

// BaseTitle names a base for a person.
func BaseTitle(base string) string {
	switch base {
	case BaseBook:
		return "パラメータブック"
	case BaseOld:
		return "旧コンフィグ"
	case BaseCustomer:
		return "外部一覧"
	case BaseGenerated:
		return "生成元"
	case BaseSamples:
		return "見本コンフィグ"
	}
	return base
}

// ConfigCheckOptions says what ConfigCheck does.
type ConfigCheckOptions struct {
	// Bases is the bases to use. With BasesGiven false, every base that can
	// be used is (spec 14.35.1: "省くと置いてあるもの全部"); with BasesGiven
	// true and Bases empty, none is ("--base none").
	Bases      []string
	BasesGiven bool
	// Devices, if set, are the devices shown in the result. The pairs (X)
	// and the rules that look across devices still look at all of them.
	Devices []string
}

// BaseState tells what became of one base.
type BaseState struct {
	Name   string
	Usable bool   // what it needs is there
	Used   bool   // it was used this time
	Why    string // why it is not usable, or not used ("" when used)
}

// Category is one column of the table of signals (spec 14.35.3).
type Category struct {
	ID, Title string
	// Base is the base the column needs ("" = none: it is always looked at).
	Base string
}

// The columns of the table of signals, in their order.
const (
	CatUnread    = "unread"
	CatValue     = "value"
	CatPeer      = "peer"
	CatRule      = "rule"
	CatSample    = "sample"
	CatBook      = "book"
	CatOld       = "old"
	CatList      = "list"
	CatGenerated = "generated"
)

// CheckCategories lists the columns of the table of signals.
var CheckCategories = []Category{
	{ID: CatUnread, Title: "読めない行"},
	{ID: CatValue, Title: "値"},
	{ID: CatPeer, Title: "対向"},
	{ID: CatRule, Title: "ルール"},
	{ID: CatSample, Title: "見本", Base: BaseSamples},
	{ID: CatBook, Title: "ブック", Base: BaseBook},
	{ID: CatOld, Title: "旧", Base: BaseOld},
	{ID: CatList, Title: "一覧", Base: BaseCustomer},
	{ID: CatGenerated, Title: "生成元", Base: BaseGenerated},
}

// CategoryOf gives the column of the table of signals a check goes in.
func CategoryOf(ruleID string) string {
	switch ruleID {
	case "N-901", "N-902":
		return CatUnread
	case "N-903", "N-904", "N-905":
		return CatRule
	case "N-906", "N-907":
		return CatSample
	case "N-911", "N-912", "N-913":
		return CatBook
	case "N-914":
		return CatGenerated
	}
	switch check.Kind(ruleID) {
	case "V":
		return CatValue
	case "X":
		return CatPeer
	case "M":
		return CatOld
	case "S":
		return CatList
	}
	return CatValue
}

// The verdicts of a device (spec 14.35.5), worst first.
const (
	VerdictFail  = "fail"  // 不合格
	VerdictCheck = "check" // 要確認
	VerdictPass  = "pass"  // 合格
)

// VerdictTitle names a verdict for a person.
func VerdictTitle(v string) string {
	switch v {
	case VerdictFail:
		return "不合格"
	case VerdictCheck:
		return "要確認"
	case VerdictPass:
		return "合格"
	}
	return v
}

// Signal is one cell of the table of signals: what the findings of a column
// came to for one device.
type Signal struct {
	Errors   int // errors not approved
	Warnings int // warnings not approved
	Approved int
	Info     int
	// Ran tells that the column looked at the device; Why tells why not
	// (not run, nothing to look at, the base is not used).
	Ran bool
	Why string
}

// Mark gives the text of the cell: ● ✕n ▲n ✓n ―.
func (s Signal) Mark() string {
	switch {
	case !s.Ran:
		return "―"
	case s.Errors > 0 && s.Warnings > 0:
		return "✕" + num(s.Errors) + " ▲" + num(s.Warnings)
	case s.Errors > 0:
		return "✕" + num(s.Errors)
	case s.Warnings > 0:
		return "▲" + num(s.Warnings)
	case s.Approved > 0:
		return "✓" + num(s.Approved)
	}
	return "●"
}

// Tone gives the colour of the cell: "fail" (red), "check" (yellow),
// "approved" (blue), "pass" (green) or "none" (grey).
func (s Signal) Tone() string {
	switch {
	case !s.Ran:
		return "none"
	case s.Errors > 0:
		return "fail"
	case s.Warnings > 0:
		return "check"
	case s.Approved > 0:
		return "approved"
	}
	return "pass"
}

// The states of a line of a new configuration in the result.
const (
	LineRead    = "read"    // a rule of the pack read it
	LineIgnored = "ignored" // a line that is no setting (spec 8.2)
	LineUnknown = "unknown" // no rule read it (N-901)
	LineJudged  = "judged"  // no rule read it, and a person judged it (spec 8.4)
)

// CheckedLine is one line of a new configuration, as the result shows it.
type CheckedLine struct {
	No    int    // from 1
	Text  string // the secret values sealed
	State string
	// Findings are the keys of the findings about the line.
	Findings []string
}

// MissingLine is a line a device ought to have and does not (spec 14.35.6
// "無い行"): of a rule, of a sample, of the book.
type MissingLine struct {
	Device  string
	From    string   // "ルール P-001"・"見本 cisco_ios.txt"・"パラメータブック"
	Parents []string // the lines it goes below, the outermost first
	Text    string
	Key     string // the key of the finding
}

// UnreadLine is a line of a new configuration no rule of the pack read.
type UnreadLine struct {
	Device   string
	File     string
	Line     int
	Parents  []string
	Text     string // the secret values sealed
	Judgment string // the verdict a person gave ("" = none)
}

// CheckedDevice is one device of the result.
type CheckedDevice struct {
	Host    string
	Pack    string
	Model   string
	Group   string // of the book, "" if none
	File    string // input/new/…
	Verdict string
	Signals map[string]Signal // by category
	Lines   []CheckedLine
	Missing []MissingLine
	// Findings are those of the device, in the order of the result.
	Findings []Judged
}

// ConfigCheckOutcome is what ConfigCheck did. The embedded outcome holds
// what a generation's check holds (the findings with their approvals, the
// tally, the inputs, the notes, the rules), so the parts of the check
// results that are the same are made the same way.
type ConfigCheckOutcome struct {
	*GenerateOutcome
	Check   ConfigCheckOptions
	Bases   []BaseState
	Devices []CheckedDevice // fail, then check, then pass; by host name within
	// Whole is the findings of no one device (（案件全体）).
	Whole  []Judged
	Unread []UnreadLine
	// Files is the files of input/new and what became of them.
	Files []*File
}

// Verdicts counts the devices by verdict.
func (o *ConfigCheckOutcome) Verdicts() (fail, chk, pass int) {
	for _, d := range o.Devices {
		switch d.Verdict {
		case VerdictFail:
			fail++
		case VerdictCheck:
			chk++
		default:
			pass++
		}
	}
	return
}

// Left counts what a person has to look at: the errors and warnings not
// approved (N-902 among them).
func (o *ConfigCheckOutcome) Left() int {
	c := o.Count()
	return c.Errors + c.Warnings
}

// basePicked tells whether the options ask for a base.
func (o ConfigCheckOptions) basePicked(base string) bool {
	if !o.BasesGiven {
		return true
	}
	for _, b := range o.Bases {
		if strings.EqualFold(strings.TrimSpace(b), base) {
			return true
		}
	}
	return false
}
