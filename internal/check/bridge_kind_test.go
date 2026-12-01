package check_test

import (
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/check"
)

// V-256 tells the routed interface of a bridge group from its members by
// the kind of the interface: the kind of the row, or, when the row has
// none, what the pack of the device makes of the name. The tool knows no
// shape of a name itself (spec 14.30.7).
func TestBridgeGroupKind(t *testing.T) {
	sc := defs(t)
	ds := good(t, sc)
	// Group 1: a member and the routed interface, its kind in the row.
	put(t, sc, ds, "interfaces", "device", "rt-a02", "name", "GigabitEthernet0/3", "enabled", "true", "description", "sample e", "bridge_group", "1")
	put(t, sc, ds, "interfaces", "device", "rt-a02", "name", "Routed1", "kind", "bvi", "enabled", "true", "description", "sample f", "bridge_group", "1")
	// Group 2: the same, the kind not written.
	put(t, sc, ds, "interfaces", "device", "rt-a02", "name", "GigabitEthernet0/4", "enabled", "true", "description", "sample g", "bridge_group", "2")
	put(t, sc, ds, "interfaces", "device", "rt-a02", "name", "Routed2", "enabled", "true", "description", "sample h", "bridge_group", "2")

	told := func(models func(string) *check.PackModels) []string {
		in := check.Input{Schema: sc, Data: ds, HasPack: func(id string) bool { return id == "cisco_ios" }, Models: models}
		var out []string
		for _, f := range check.Values(in, check.NewTally()) {
			if f.RuleID == "V-256" {
				out = append(out, f.Message)
			}
		}
		return out
	}
	// Without a pack that knows the names, the row without a kind counts
	// as a member: only group 1 is a group of one.
	got := told(nil)
	if len(got) != 1 || !strings.Contains(got[0], "ブリッジグループ 1 ") {
		t.Errorf("without the pack: %q", got)
	}
	// The pack tells the kind of the name: both groups have one member.
	got = told(func(string) *check.PackModels {
		return &check.PackModels{IfKind: func(name string) string {
			if strings.HasPrefix(name, "Routed") {
				return "bvi"
			}
			return "physical"
		}}
	})
	if len(got) != 2 || !strings.Contains(got[1], "ブリッジグループ 2 ") {
		t.Errorf("with the pack: %q", got)
	}
}
