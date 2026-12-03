package ops

import (
	"fmt"
	"sort"
	"strings"

	"github.com/kojio145/configchief/internal/caserule"
	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/tmpl"
)

// The rules bundled with the packs (appendix C 4.7).
//
// Owner: m33-basic.

// allBasic is the word of checks.disable that stops every bundled rule.
const allBasic = "B-*"

// isBasic tells whether an ID is that of a bundled rule (or "B-*").
func isBasic(id string) bool { return strings.HasPrefix(strings.TrimSpace(id), "B-") }

// basicRules gives the bundled rules of the packs named, with what
// project.yaml says of them (checks.disable with an ID or "B-*",
// checks.severity) already put on.
//
// Each pack is read once, in the order of its ID. A pack named that is not
// loaded, or rules.yaml with a fault, is an error: rules passed over
// without a word would read as "nothing found" (appendix C 4.1). An empty
// name is passed over (a file of no vendor has no pack). The inputs name
// the pack and its version: "pack:cisco_ios@<version>/rules.yaml".
func (e *Env) basicRules(packs []string) ([]*caserule.Rule, []InputFile, error) {
	ids := map[string]bool{}
	for _, id := range packs {
		if id = strings.TrimSpace(id); id != "" {
			ids[id] = true
		}
	}
	order := make([]string, 0, len(ids))
	for id := range ids {
		order = append(order, id)
	}
	sort.Strings(order)

	off := map[string]bool{}
	for _, id := range e.Proj.Config.Checks.Disable {
		off[strings.TrimSpace(id)] = true
	}
	eng := tmpl.New(tmpl.Options{})
	var rules []*caserule.Rule
	var inputs []InputFile
	var problems []string
	for _, id := range order {
		p := e.Packs[id]
		if p == nil {
			problems = append(problems, fmt.Sprintf("パック %s がありません（同梱の基本ルールを読めません）", id))
			continue
		}
		if p.BasicRules == nil {
			continue
		}
		rs, ps := caserule.ParseBasic("pack:"+id+"/rules.yaml", p.BasicRules, e.Schema, eng)
		problems = append(problems, ps...)
		inputs = append(inputs, InputFile{Path: "pack:" + id + "@" + p.Version + "/rules.yaml", SHA256: sha(p.BasicRules)})
		for _, r := range rs {
			if off[allBasic] || off[r.ID] {
				continue
			}
			switch s := e.Proj.Config.Checks.Severity[r.ID]; s {
			case check.Error, check.Warning, check.Info:
				r.Severity = s
			}
			rules = append(rules, r)
		}
	}
	problems = append(problems, caserule.Doubled(rules)...)
	if len(problems) > 0 {
		return nil, nil, fmt.Errorf("パックに同梱の基本ルール（rules.yaml）に誤りがあるため、始めていません。\n- %s", strings.Join(problems, "\n- "))
	}
	return rules, inputs, nil
}

// basicSettings lists the bundled rules of the packs that are loaded, as
// the list of the checks shows them (spec 14.11.5): the rules of a pack
// that cannot be read are left out (the check of new configurations tells
// of them).
func (e *Env) basicSettings() []check.Rule {
	eng := tmpl.New(tmpl.Options{})
	var out []check.Rule
	for _, id := range e.packIDs() {
		p := e.Packs[id]
		if p == nil || p.BasicRules == nil {
			continue
		}
		rs, ps := caserule.ParseBasic("pack:"+id+"/rules.yaml", p.BasicRules, e.Schema, eng)
		if len(ps) > 0 {
			continue
		}
		for _, r := range rs {
			out = append(out, check.Rule{ID: r.ID, Title: r.Title + "（" + id + " の基本ルール）", Severity: r.Severity})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
