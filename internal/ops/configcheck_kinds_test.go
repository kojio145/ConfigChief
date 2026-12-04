package ops

import (
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/check"
)

// A pattern that is one line is told as that line; any other as it is
// (spec 14.37.1).
func TestPlainLine(t *testing.T) {
	for in, want := range map[string]string{
		`^no ip source-route$`:             "no ip source-route",
		`^ip ssh version 2$`:               "ip ssh version 2",
		`^ip address 192\.0\.2\.1$`:        "ip address 192.0.2.1",
		`^transport input (ssh|none)$`:     `^transport input (ssh|none)$`,
		`^logging buffered( .*)?$`:         `^logging buffered( .*)?$`,
		`^vlan \d+$`:                       `^vlan \d+$`,
		`no ip source-route`:               "no ip source-route",
		`^$`:                               `^$`,
		`^service timestamps log datetime`: `^service timestamps log datetime`,
	} {
		if got := plainLine(in); got != want {
			t.Errorf("plainLine(%q) = %q, want %q", in, got, want)
		}
	}
}

// The way to put a finding right speaks of the file of the new
// configuration, not of a book (spec 14.37.1).
func TestConfigFix(t *testing.T) {
	for _, id := range []string{"M-403", "M-404", "M-405"} {
		if fix := ConfigFix(id); strings.Contains(fix, "パラメータブック") || !strings.Contains(fix, "新コンフィグ") {
			t.Errorf("%s: %s", id, fix)
		}
	}
	if fix := ConfigFix("V-106"); !strings.HasPrefix(fix, ccFixLead) || !strings.HasSuffix(fix, check.Fix("V-106")) {
		t.Errorf("V-106: %s", fix)
	}
	if fix := ConfigFix("N-901"); fix != check.Fix("N-901") {
		t.Errorf("N-901: %s", fix)
	}
}

// The same finding of many devices is one row; what differs from the old
// configuration is told in a line; no device is told to have no model
// (spec 14.37).
func TestConfigCheckKinds(t *testing.T) {
	files := map[string]string{}
	for k, v := range ccFiles(t, nil) {
		if strings.Contains(k, "/rt-") {
			files[k] = v
		}
	}
	for _, h := range []string{"rt-a01", "rt-a02"} {
		files["input/old/"+h+".txt"] = strings.Replace(files["input/new/"+h+".txt"], "exec-timeout 10 0", "exec-timeout 5 0", 1)
		files["input/new/"+h+".txt"] += "made-up-word gamma\n"
	}
	e := newCase(t, files)
	e.Proj.Config.Checks.Disable = []string{"B-*"}
	o, err := e.ConfigCheck(ConfigCheckOptions{Bases: []string{"old"}, BasesGiven: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range o.Items {
		if f.RuleID == "V-114" {
			t.Errorf("V-114 is told: %+v", f)
		}
	}
	if why := o.Tally.Skipped("V-114")[""]; why != ccNoModel {
		t.Errorf("V-114 skipped = %q", why)
	}
	kinds := e.FindingKinds(o)
	var unread, old *FindingKind
	total := 0
	for i := range kinds {
		k := &kinds[i]
		total += len(k.Findings)
		switch {
		case k.RuleID == "N-901" && strings.Contains(k.Title, "made-up-word gamma"):
			unread = k
		case k.RuleID == "M-405":
			old = k
		}
	}
	if total != len(o.Items) {
		t.Errorf("the kinds hold %d findings of %d", total, len(o.Items))
	}
	if unread == nil || strings.Join(unread.Devices, ",") != "rt-a01,rt-a02" || unread.Open != 2 || unread.Tone() != ToneCheck {
		t.Fatalf("the line no rule read, on two devices = %+v", unread)
	}
	if old == nil || len(old.Devices) != 2 || !strings.Contains(old.Title, "旧と新で値が違います（") {
		t.Fatalf("the value that differs from the old one = %+v", old)
	}
	what := e.FindingWhat(old.Findings[0].Finding)
	if !strings.Contains(what, "旧=5") || !strings.Contains(what, "新=10") || !strings.Contains(what, "」: ") {
		t.Errorf("what differs = %q", what)
	}
	if w := e.FindingWhat(unread.Findings[0].Finding); w != "" {
		t.Errorf("a line no rule read needs no more words: %q", w)
	}
	// Errors not approved come first, information last.
	last := -1
	for _, k := range kinds {
		r := map[string]int{ToneFail: 0, ToneCheck: 1, ToneApproved: 2, ToneInfo: 3}[k.Tone()]
		if r < last {
			t.Errorf("the order of the kinds: %s %s after a lighter one", k.RuleID, k.Tone())
		}
		last = r
	}
	// Approved on every device: the kind is all approved.
	var keys []string
	for _, f := range unread.Findings {
		keys = append(keys, f.Key)
	}
	if done, left, err := e.ApproveFindings(o.Items, keys, "検証で確かめた", "見本の担当", at); err != nil || len(done) != 2 || len(left) != 0 {
		t.Fatalf("approve: %v %v %v", done, left, err)
	}
	o, err = e.RecheckConfigs(ConfigCheckOptions{Bases: []string{"old"}, BasesGiven: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range e.FindingKinds(o) {
		if k.RuleID == "N-901" && strings.Contains(k.Title, "made-up-word gamma") && (k.Open != 0 || k.Approved != 2 || k.Tone() != ToneApproved) {
			t.Errorf("after the approval = %+v", k)
		}
	}
}
