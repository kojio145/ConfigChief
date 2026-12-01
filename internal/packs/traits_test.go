package packs

import (
	"testing"

	"github.com/kojio145/configchief/internal/pack"
)

// What the bundled packs say of their devices for the checks of the tool
// (appendix B 6.1): whose access VLAN is a number of the device only
// (X-384, X-389), and who takes a list used as a condition by its deny
// lines too (V-292).
func TestTraitsOfThePacks(t *testing.T) {
	for id, want := range map[string]struct {
		inner, outer []string
		ignores      bool
	}{
		"cisco_ios": {nil, []string{"GigabitEthernet0/1/0", "Vlan10"}, false},
		"nec_ix":    {[]string{"GigaEthernet2:port1", "GigaEthernet1:port4"}, []string{"GigaEthernet2:1.0", "GigaEthernet2.0", "GigaEthernet0.0"}, false},
		"nec_qx":    {nil, []string{"GigabitEthernet1/0/1"}, true},
	} {
		fsys, err := FS(id)
		if err != nil {
			t.Fatal(err)
		}
		p, err := pack.Load(fsys)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range want.inner {
			if !p.LocalAccessVLAN(n) {
				t.Errorf("%s: the access VLAN of %s is not told as a number of the device only", id, n)
			}
		}
		for _, n := range want.outer {
			if p.LocalAccessVLAN(n) {
				t.Errorf("%s: the access VLAN of %s is told as a number of the device only", id, n)
			}
		}
		if p.Traits.ACLConditionIgnoresAction != want.ignores {
			t.Errorf("%s: acl_condition_ignores_action = %v, want %v", id, p.Traits.ACLConditionIgnoresAction, want.ignores)
		}
	}
}
