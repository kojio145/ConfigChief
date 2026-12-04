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

// BaseHint tells in a line what a base is set beside (spec 14.36.3).
func BaseHint(base string) string {
	switch base {
	case BaseBook:
		return "パラメータブックの値と比べます"
	case BaseOld:
		return "旧機器のコンフィグと比べます（旧と組にした台だけ）"
	case BaseCustomer:
		return "外部一覧（mappings/ の割り当て）の値と比べます"
	case BaseGenerated:
		return "今のパラメータブックから生成したものと比べ、手で直した所を出します"
	case BaseSamples:
		return "見本コンフィグ（samples/）の行が抜けていないかを見ます"
	}
	return ""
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
	// Hint tells in a line what the column looked at (spec 14.36.4): the
	// tip of the heading on the screen and in the report, and the table of
	// how to read the result.
	Hint string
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
	{ID: CatUnread, Title: "読めない行", Hint: "ツールが読めなかった行（打ち間違い・未対応のコマンドの疑い）と、取り込めなかったファイル"},
	{ID: CatValue, Title: "値", Hint: "値の誤り（必須の値が無い・形式・範囲・重複・サブネットの重なり・参照先が無い など）"},
	{ID: CatPeer, Title: "対向", Hint: "相手の台と値が合っているか（BGP・OSPF・IPsec・VRRP/HSRP・トンネル など）"},
	{ID: CatRule, Title: "ルール", Hint: "案件のルール（rules/）と、同梱の基本ルール"},
	{ID: CatSample, Title: "見本", Base: BaseSamples, Hint: "見本コンフィグ（samples/）の行が抜けていないか"},
	{ID: CatBook, Title: "ブック", Base: BaseBook, Hint: "パラメータブックの値との違い"},
	{ID: CatOld, Title: "旧", Base: BaseOld, Hint: "旧コンフィグとの違い（旧と組にした台だけ）"},
	{ID: CatList, Title: "一覧", Base: BaseCustomer, Hint: "外部一覧の値との違い"},
	{ID: CatGenerated, Title: "生成元", Base: BaseGenerated, Hint: "今のパラメータブックから生成したものとの違い（手で直した所）"},
}

// CategoryOf gives the column of the table of signals a check goes in.
func CategoryOf(ruleID string) string {
	switch ruleID {
	case "N-901", "N-902", "N-915":
		return CatUnread
	case "N-916":
		return CatOld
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
	// Old tells how the setting the line gave stands beside the old
	// configuration of the pair (spec 14.42.4): OldSame, OldChanged,
	// OldAdded, or "" (not set beside one, or no setting).
	Old string
}

// How a setting of a new configuration stands beside the old one (spec
// 14.42.4).
const (
	OldSame    = "same"    // 引き継げた・値も同じ
	OldChanged = "changed" // 引き継げた・値が違う
	OldMissing = "missing" // 旧にあって新に無い（引き継げていない）
	OldAdded   = "added"   // 新にあって旧に無い（新しく足した）
)

// OldSetting is a setting (a row of the design data) set beside the old
// configuration of the pair: the old and the new values of its columns.
type OldSetting struct {
	Table string // the title of the table
	Where string // the key, by the titles of the columns
	State string // OldSame …
	Cells []OldValue
	Line  int // the line of the new configuration that gave it (0 = none)
	// OldLines and NewLines are the lines of the old configuration and of
	// the new one that gave it (spec 14.45; nil = none known).
	OldLines, NewLines []ConfLine
}

// OldValue is a column of a setting: the old value and the new one, as a
// report shows them (secrets sealed).
type OldValue struct {
	Column   string // the title
	Old, New string
	Same     bool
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
	// Old is its settings set beside the old configuration of the pair, in
	// the order of the tables (nil: not set beside one; spec 14.42.4).
	Old []OldSetting
}

// ConfigCheckOutcome is what ConfigCheck did. The embedded outcome holds
// what a generation's check holds (the findings with their approvals, the
// tally, the inputs, the notes, the rules), so the parts of the check
// results that are the same are made the same way.
type ConfigCheckOutcome struct {
	*GenerateOutcome
	// oldShapes is the lines of the old configuration set beside each new
	// one, by new host name (spec 14.42.3).
	oldShapes map[string]map[string]bool
	// oldRows is the comparison with the old side, by new host name.
	oldRows map[string]*oldRows
	// oldConf and newConf are the old configuration of the pair and the
	// new one, by new host name; findLines the lines of the findings set
	// beside the old side, by key (spec 14.45).
	oldConf, newConf map[string]*confText
	findLines        map[string]FindingLines
	Check            ConfigCheckOptions
	Bases            []BaseState
	Devices          []CheckedDevice // fail, then check, then pass; by host name within
	// Whole is the findings of no one device (（案件全体）).
	Whole  []Judged
	Unread []UnreadLine
	// Files is the files of input/new and what became of them.
	Files []*File
	// OldPairs is how the new devices were set beside the old ones (spec
	// 14.36.3), by new host name; NewAlone and OldAlone are the new and old
	// devices that were not (nil when the old base was not used).
	OldPairs []OldPair
	NewAlone []string
	OldAlone []string
}

// How a new device was set beside an old one (spec 14.36.3).
const (
	PairMapping = "mapping" // 新旧対照表（機器）
	PairPicked  = "picked"  // chosen on the screen (state/cc_pairs.yaml)
	PairSame    = "same"    // the same host name
	// PairNone is kept in state/cc_pairs.yaml as the old device of a new
	// one a person set beside none (not even one of the same host name).
	PairNone = "-"
)

// PairTitle names how a pair was made, for a person.
func PairTitle(how string) string {
	switch how {
	case PairMapping:
		return "新旧対照表"
	case PairPicked:
		return "選んだ組"
	case PairSame:
		return "同じホスト名"
	}
	return how
}

// OldPair is a new device and the old device it was set beside.
type OldPair struct {
	New, Old, How string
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
