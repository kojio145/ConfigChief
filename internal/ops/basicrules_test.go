package ops

import (
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/check"
)

func ruleIDs(t *testing.T, e *Env, names ...string) map[string]string {
	t.Helper()
	rules, _, err := e.basicRules(names)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, r := range rules {
		out[r.ID] = r.Severity
	}
	return out
}

// The bundled rules of the packs named are read once each, with what
// project.yaml says of them (appendix C 4.7).
func TestBasicRules(t *testing.T) {
	e := newCase(t, nil)
	rules, inputs, err := e.basicRules([]string{"nec_qx", "cisco_ios", "", "cisco_ios"})
	if err != nil {
		t.Fatal(err)
	}
	if len(inputs) != 2 || inputs[0].Path != "pack:cisco_ios@"+e.Packs["cisco_ios"].Version+"/rules.yaml" ||
		inputs[1].Path != "pack:nec_qx@"+e.Packs["nec_qx"].Version+"/rules.yaml" ||
		inputs[0].SHA256 != sha(e.Packs["cisco_ios"].BasicRules) || len(inputs[0].SHA256) != 64 {
		t.Errorf("inputs %+v", inputs)
	}
	seen := map[string]bool{}
	for _, r := range rules {
		if seen[r.ID] {
			t.Errorf("%s twice", r.ID)
		}
		seen[r.ID] = true
		if !strings.HasPrefix(r.ID, "B-1") && !strings.HasPrefix(r.ID, "B-3") {
			t.Errorf("%s is not of the packs named", r.ID)
		}
		if r.File != "pack:cisco_ios/rules.yaml" && r.File != "pack:nec_qx/rules.yaml" {
			t.Errorf("%s comes from %q", r.ID, r.File)
		}
	}
	if !seen["B-101"] || !seen["B-301"] {
		t.Errorf("rules %v", seen)
	}
	if n := len(ruleIDs(t, e)); n != 0 {
		t.Errorf("%d rules of no pack", n)
	}

	// checks.disable with an ID, checks.severity.
	e.Proj.Config.Checks.Disable = []string{"B-101", " B-302 "}
	e.Proj.Config.Checks.Severity = map[string]string{"B-102": check.Error, "B-301": check.Info, "V-101": check.Warning}
	got := ruleIDs(t, e, "cisco_ios", "nec_qx")
	if _, ok := got["B-101"]; ok {
		t.Error("B-101 was not stopped")
	}
	if _, ok := got["B-302"]; ok {
		t.Error("B-302 was not stopped")
	}
	if got["B-102"] != check.Error || got["B-301"] != check.Info || got["B-103"] != check.Error || got["B-104"] != check.Warning {
		t.Errorf("severities %v", got)
	}

	// "B-*" stops them all; the files are still read (a fault in them is
	// still told).
	e.Proj.Config.Checks.Disable = []string{"B-*"}
	rules, inputs, err = e.basicRules([]string{"cisco_ios", "nec_ix", "nec_qx"})
	if err != nil || len(rules) != 0 || len(inputs) != 3 {
		t.Errorf("B-*: %d rules, %d inputs, %v", len(rules), len(inputs), err)
	}
	e.Proj.Config.Checks.Disable = nil

	// A pack that is not there.
	if _, _, err := e.basicRules([]string{"cisco_ios", "no_such_pack"}); err == nil || !strings.Contains(err.Error(), "no_such_pack") {
		t.Errorf("an unknown pack: %v", err)
	}

	// A fault in rules.yaml stops everything, with the place.
	bad := *e.Packs["nec_ix"]
	bad.BasicRules = []byte("rules:\n  - id: B-201\n    title: x\n    severity: fatal\n    forbid_line: '^x$'\n")
	e.Packs["nec_ix"] = &bad
	if _, _, err := e.basicRules([]string{"nec_ix"}); err == nil || !strings.Contains(err.Error(), "pack:nec_ix/rules.yaml の B-201") {
		t.Errorf("a fault: %v", err)
	}
	// A pack without rules.yaml gives nothing and no input.
	bad.BasicRules = nil
	if rules, inputs, err := e.basicRules([]string{"nec_ix"}); err != nil || len(rules) != 0 || len(inputs) != 0 {
		t.Errorf("no rules.yaml: %d, %d, %v", len(rules), len(inputs), err)
	}
}

// The checks of a generation do not call the IDs of the bundled rules
// unknown, and the list of the checks shows the rules (spec 14.11.5).
func TestBasicRulesSettings(t *testing.T) {
	e := newCase(t, nil)
	e.Proj.Config.Checks.Disable = []string{"B-*", "B-104", "Z-998"}
	e.Proj.Config.Checks.Severity = map[string]string{"B-102": check.Error, "Z-999": check.Warning}
	out := &GenerateOutcome{Disabled: map[string]bool{}}
	e.judge(out, nil)
	notes := strings.Join(out.Notes, "\n")
	if strings.Contains(notes, "B-") || !strings.Contains(notes, "Z-998") || !strings.Contains(notes, "Z-999") {
		t.Errorf("notes:\n%s", notes)
	}

	e.Proj.Config.Checks.Disable = []string{"B-104"}
	e.Proj.Config.Checks.Severity = map[string]string{}
	list := e.CheckSettings()
	byID := map[string]CheckSetting{}
	for _, s := range list.Checks {
		byID[s.ID] = s
	}
	if s := byID["B-104"]; s.Now != "off" || s.Default != check.Warning || !strings.Contains(s.Title, "cisco_ios") {
		t.Errorf("B-104: %+v", s)
	}
	if s := byID["B-201"]; s.Now != "" || s.Stays {
		t.Errorf("B-201: %+v", s)
	}
	if _, ok := byID["B-301"]; !ok || len(list.Unknown) != 0 {
		t.Errorf("B-301 missing, or unknown %v", list.Unknown)
	}

	// Saved: a bundled rule is stopped and weighed like a check of the tool.
	if _, err := e.SaveCheckSettings(map[string]string{"B-104": "", "B-201": "off", "B-301": check.Error}, at); err != nil {
		t.Fatal(err)
	}
	c := e.Proj.Config.Checks
	if strings.Join(c.Disable, ",") != "B-201" || c.Severity["B-301"] != check.Error {
		t.Errorf("saved: %+v", c)
	}
	// With "B-*", the list shows every bundled rule stopped, and saving
	// does not add them one by one.
	e.Proj.Config.Checks.Disable = []string{"B-*"}
	for _, s := range e.CheckSettings().Checks {
		if strings.HasPrefix(s.ID, "B-") && s.Now != "off" {
			t.Errorf("under B-*: %+v", s)
		}
	}
	if _, err := e.SaveCheckSettings(map[string]string{"V-208": check.Warning}, at); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(e.Proj.Config.Checks.Disable, ","); got != "B-*" {
		t.Errorf("disable after saving under B-*: %s", got)
	}
}
