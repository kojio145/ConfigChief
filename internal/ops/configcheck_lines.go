package ops

import (
	"sort"
	"strings"

	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/compare"
	"github.com/kojio145/configchief/internal/importer"
	"github.com/kojio145/configchief/internal/model"
)

// The lines of a configuration a setting came from, as a person reads them
// in a finding and beside the old configuration (spec 14.45): the lines as
// written, with the lines they go below, instead of the columns and their
// values one under another.

// ConfLine is a line of a configuration shown for a setting.
type ConfLine struct {
	No   int
	Text string // as written, the indent kept; the secret values sealed
	// Above tells a line shown only because the lines of the setting go
	// below it (interface …).
	Above bool
}

// FindingLines is the lines of the old configuration and of the new one a
// finding set beside the old configuration is about (M-403 to M-405).
type FindingLines struct {
	Old, New []ConfLine
}

// snipMax is the most lines a setting shows; a longer one ends in "…".
const snipMax = 40

// confText is a configuration the lines of a setting are taken from.
type confText struct {
	res  *importer.Result
	text func(line int) string
}

// confOf reads a configuration for its lines, the secret values sealed
// whatever the case says (as the evidence of a finding).
func (e *Env) confOf(r *importer.Result) *confText {
	if r == nil {
		return nil
	}
	sealed := *e
	sealed.screen = true
	m := sealed.newMasker(r)
	return &confText{res: r, text: func(n int) string {
		if n < 1 || n > len(r.Lines) {
			return ""
		}
		return m.text(r.Lines[n-1])
	}}
}

// snip gives the lines and those they go below, in the order of the text.
func (c *confText) snip(lines []int) []ConfLine {
	if c == nil || len(lines) == 0 {
		return nil
	}
	want, show := map[int]bool{}, map[int]bool{}
	for _, l := range lines {
		if l < 1 || l > len(c.res.Lines) {
			continue
		}
		want[l] = true
		for p := l; p > 0 && p <= len(c.res.Lines) && !show[p]; p = c.res.Lines[p-1].Parent {
			show[p] = true
		}
	}
	nos := make([]int, 0, len(show))
	for n := range show {
		nos = append(nos, n)
	}
	sort.Ints(nos)
	var out []ConfLine
	for i, n := range nos {
		if i == snipMax {
			out = append(out, ConfLine{Text: "…", Above: true})
			break
		}
		out = append(out, ConfLine{No: n, Text: strings.TrimRight(c.text(n), " \t\r"), Above: !want[n]})
	}
	return out
}

// lineNos gives the lines of the configuration the origins name.
func lineNos(os []model.Origin) []int {
	var out []int
	for _, o := range os {
		if o.Line > 0 && o.Kind != "book" {
			out = append(out, o.Line)
		}
	}
	return out
}

// rowLineNos gives the lines a row came from: those of a column (or, when
// no line gave the column, those that opened the row), or of the whole row
// when col is "".
func rowLineNos(r *model.Row, col string) []int {
	if r == nil {
		return nil
	}
	if col != "" {
		if c := r.Cells[col]; c != nil {
			if ls := lineNos(c.Origins); len(ls) > 0 {
				return ls
			}
		}
		return lineNos(r.Origins)
	}
	ls := lineNos(r.Origins)
	for _, c := range r.Cells {
		if c != nil {
			ls = append(ls, lineNos(c.Origins)...)
		}
	}
	return ls
}

// keepFindingLines notes the lines of the findings of a comparison with the
// old side, by the key of the finding. findings is what diffFindings gave
// for res: those of OnlyA, of OnlyB, then of Cells, in that order.
func (o *ConfigCheckOutcome) keepFindingLines(res *compare.Result, findings []check.Finding) {
	if o.findLines == nil {
		o.findLines = map[string]FindingLines{}
	}
	i := 0
	next := func() string {
		if i >= len(findings) {
			return ""
		}
		i++
		return findings[i-1].Key
	}
	for _, x := range res.OnlyA {
		if k := next(); k != "" {
			o.findLines[k] = FindingLines{Old: o.oldConf[x.Device].snip(rowLineNos(x.Row, ""))}
		}
	}
	for _, x := range res.OnlyB {
		if k := next(); k != "" {
			o.findLines[k] = FindingLines{New: o.newConf[x.Device].snip(rowLineNos(x.Row, ""))}
		}
	}
	for _, x := range res.Cells {
		if k := next(); k != "" {
			o.findLines[k] = FindingLines{
				Old: o.oldConf[x.Device].snip(rowLineNos(x.ARow, x.Column)),
				New: o.newConf[x.Device].snip(rowLineNos(x.BRow, x.Column)),
			}
		}
	}
}

// LinesOf gives the lines of the old configuration and of the new one a
// finding is about (spec 14.45); false for a finding that knows none.
func (o *ConfigCheckOutcome) LinesOf(key string) (FindingLines, bool) {
	l, ok := o.findLines[key]
	if !ok || len(l.Old)+len(l.New) == 0 {
		return FindingLines{}, false
	}
	return l, true
}
