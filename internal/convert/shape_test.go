package convert

import (
	"testing"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/model"
)

// The interface a subinterface is under is what the pack of the old vendor
// tells from its name (spec 14.30.7, appendix B 6.1): the tool tries no form
// of its own. Made-up values.
func TestSubifParentFromPack(t *testing.T) {
	old := func(vendor, port, sub string) *model.Dataset {
		d := model.NewDataset("old")
		put(d, "devices", k("hostname", "rt-a01"), "vendor", vendor)
		put(d, "interfaces", k("device", "rt-a01", "name", port), "enabled", "true", "kind", "physical")
		put(d, "interfaces", k("device", "rt-a01", "name", sub), "enabled", "true", "kind", "subif", "encap_vlan", "20")
		return d
	}
	shapes := func(string, string) *Shape {
		return &Shape{ID: "sample-a", Ports: []ShapePort{{Name: "Port1", Role: "wan", Sub: "Port1"}}, Logical: map[string]string{"subif": "{parent}.{vlan}"}}
	}
	have := []book.DeviceMap{{OldHost: "rt-a01", NewHost: "rt-b01", NewVendor: "sample", NewModel: "sample-a"}}
	newIf := func(d *model.Dataset, names Namers, oldIf string) string {
		_, ifs := ProposeWith(d, nil, have, shapes, names)
		for _, m := range ifs {
			if m.OldIf == oldIf {
				return m.NewIf
			}
		}
		return "(no row)"
	}
	// A vendor whose subinterfaces are under the name before the dot, and one
	// whose port is "<name>.0".
	if got := newIf(old("plain", "Eth0", "Eth0.20"), sampleNames, "Eth0.20"); got != "Port1.20" {
		t.Errorf("parent as it is: %q", got)
	}
	if got := newIf(old("nec_ix", "Eth0.0", "Eth0.1"), sampleNames, "Eth0.1"); got != "Port1.20" {
		t.Errorf("parent with .0: %q", got)
	}
	// The form of one vendor is not tried for another, and nothing is tried
	// without a pack.
	if got := newIf(old("plain", "Eth0.0", "Eth0.1"), sampleNames, "Eth0.1"); got != "" {
		t.Errorf("the .0 form for a vendor that does not say it: %q", got)
	}
	if got := newIf(old("plain", "Eth0", "Eth0.20"), nil, "Eth0.20"); got != "" {
		t.Errorf("without a pack: %q", got)
	}
}
