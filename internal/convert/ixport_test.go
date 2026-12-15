package convert

import (
	"regexp"
	"testing"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/model"
)

// apartNames stands for the packs of spec 14.46: the vendor "nec_ix" keeps a
// port ("Ge<n>") apart from its base interface ("Ge<n>.0"); the others do
// not.
func apartNames(vendor string) Names {
	if vendor == "nec_ix" {
		return sample{vlanOf: regexp.MustCompile(`^.+:(\d+)\.0$`), parent: "{parent}", port: regexp.MustCompile(`^Ge\d+$`),
			stay: []string{"speed", "duplex", "port_description"}, both: []string{"enabled", "description"}}
	}
	return sample{parent: "{parent}"}
}

// switchShape is a model with one routed port and a switch of four ports,
// whose VLAN groups are "Ge1:<g>.0" and whose base interface is "Ge1.0".
func switchShape(string, string) *Shape {
	sh := &Shape{ID: "sample-sw", Ports: []ShapePort{{Name: "Ge0", Role: "wan", Sub: "Ge0"}},
		Logical: map[string]string{"subif": "{parent}.{i}", "pppoe": "{parent}.{i}", "vlan": "BVI{j}", "loopback": "Loopback{n}.0"}}
	for _, n := range []string{"1", "2", "3", "4"} {
		sh.Ports = append(sh.Ports, ShapePort{Name: "Ge1:port" + n, Role: "switch", Sub: "Ge1:port" + n, VlanIf: "Ge1:{g}.0", BaseIf: "Ge1.0"})
	}
	return sh
}

func proposeSwitch(t *testing.T, d *model.Dataset) map[string]string {
	t.Helper()
	have := []book.DeviceMap{{OldHost: "rt-a01", NewHost: "ix-a01", NewVendor: "nec_ix", NewModel: "sample-sw"}}
	_, ifs := ProposeWith(d, nil, have, switchShape, apartNames)
	out := map[string]string{}
	for _, m := range ifs {
		out[m.OldIf] = m.NewIf
	}
	return out
}

func wantMap(t *testing.T, what string, got, want map[string]string) {
	t.Helper()
	for old, name := range want {
		if got[old] != name {
			t.Errorf("%s: %s → %q, not %q", what, old, got[old], name)
		}
	}
}

// The VLANs of the built-in switch (spec 14.46): the only VLAN in use goes
// to the base interface of the switch, whatever its number; the port of
// the WAN to the port, its PPPoE interface to a subinterface. Made-up values.
func TestShapeOneVlan(t *testing.T) {
	d := model.NewDataset("old")
	put(d, "devices", k("hostname", "rt-a01"), "vendor", "cisco_ios")
	for _, n := range []string{"Fa0", "Fa1", "Fa2"} {
		put(d, "interfaces", k("device", "rt-a01", "name", n), "enabled", "true", "kind", "physical")
		put(d, "switchports", k("device", "rt-a01", "if_name", n), "mode", "access", "access_vlan", "30")
	}
	put(d, "interfaces", k("device", "rt-a01", "name", "Gi8"), "enabled", "true", "kind", "physical")
	put(d, "interfaces", k("device", "rt-a01", "name", "Dialer1"), "enabled", "true", "kind", "dialer", "ipv4", "negotiated")
	put(d, "interfaces", k("device", "rt-a01", "name", "Vlan30"), "enabled", "true", "kind", "vlan", "vlan_id", "30", "ipv4", "192.0.2.1/25")
	put(d, "pppoe", k("device", "rt-a01", "name", "Dialer1"), "physical_if", "Gi8", "logical_if", "Dialer1")
	wantMap(t, "one VLAN", proposeSwitch(t, d), map[string]string{
		"Fa0": "Ge1:port1", "Fa1": "Ge1:port2", "Fa2": "Ge1:port3", "Gi8": "Ge0", "Dialer1": "Ge0.1", "Vlan30": "Ge1.0"})
}

// VLAN 1 without ports and without an address is not carried over; the two
// VLANs in use take the groups 1 and 2 in the order of their numbers, and
// their ports are handed out VLAN by VLAN.
func TestShapeVlanGroups(t *testing.T) {
	d := model.NewDataset("old")
	put(d, "devices", k("hostname", "rt-a01"), "vendor", "cisco_ios")
	for n, vlan := range map[string]string{"Fa0": "20", "Fa1": "10", "Fa2": "20", "Fa3": "10"} {
		put(d, "interfaces", k("device", "rt-a01", "name", n), "enabled", "true", "kind", "physical")
		put(d, "switchports", k("device", "rt-a01", "if_name", n), "mode", "access", "access_vlan", vlan)
	}
	put(d, "interfaces", k("device", "rt-a01", "name", "Vlan1"), "enabled", "true", "kind", "vlan", "vlan_id", "1")
	put(d, "interfaces", k("device", "rt-a01", "name", "Vlan10"), "enabled", "true", "kind", "vlan", "vlan_id", "10", "ipv4", "192.0.2.1/26")
	put(d, "interfaces", k("device", "rt-a01", "name", "Vlan20"), "enabled", "true", "kind", "vlan", "vlan_id", "20", "ipv4", "192.0.2.65/26")
	wantMap(t, "two VLANs", proposeSwitch(t, d), map[string]string{
		"Vlan1": "-", "Vlan10": "Ge1:1.0", "Vlan20": "Ge1:2.0",
		"Fa1": "Ge1:port1", "Fa3": "Ge1:port2", "Fa0": "Ge1:port3", "Fa2": "Ge1:port4"})

	// VLAN 1 with an address counts only if it has ports: here it has
	// none, and its interface is a BVI; the other VLAN alone takes the
	// base interface.
	d = model.NewDataset("old")
	put(d, "devices", k("hostname", "rt-a01"), "vendor", "cisco_ios")
	put(d, "interfaces", k("device", "rt-a01", "name", "Fa0"), "enabled", "true", "kind", "physical")
	put(d, "switchports", k("device", "rt-a01", "if_name", "Fa0"), "mode", "access", "access_vlan", "10")
	put(d, "interfaces", k("device", "rt-a01", "name", "Vlan1"), "enabled", "true", "kind", "vlan", "vlan_id", "1", "ipv4", "198.51.100.1/24")
	put(d, "interfaces", k("device", "rt-a01", "name", "Vlan10"), "enabled", "true", "kind", "vlan", "vlan_id", "10", "ipv4", "192.0.2.1/26")
	wantMap(t, "VLAN 1 with an address", proposeSwitch(t, d), map[string]string{"Vlan1": "BVI0", "Vlan10": "Ge1.0", "Fa0": "Ge1:port1"})
}

// A port of another vendor with an address: its row stays the port, and a
// row of the base interface takes the settings of an interface; what
// points at the old port points at the base interface (spec 14.46). A port
// without such settings stays one row.
func TestApplyPartsPort(t *testing.T) {
	sc := defs(t)
	d := model.NewDataset("old")
	put(d, "devices", k("hostname", "rt-a01"), "vendor", "cisco_ios")
	put(d, "interfaces", k("device", "rt-a01", "name", "Gi8"), "enabled", "true", "description", "sample wan", "ipv4", "203.0.113.2/30", "speed", "100", "duplex", "full")
	put(d, "interfaces", k("device", "rt-a01", "name", "Gi9"), "enabled", "true", "description", "sample spare", "speed", "1000")
	put(d, "static_routes", k("device", "rt-a01", "vrf", "", "prefix", "0.0.0.0/0", "next_hop", "203.0.113.1", "out_if", "Gi8"))
	dev := []book.DeviceMap{{OldHost: "rt-a01", NewHost: "ix-a01", NewVendor: "nec_ix"}}
	ifs := []book.IfMap{{NewHost: "ix-a01", OldIf: "Gi8", NewIf: "Ge0"}, {NewHost: "ix-a01", OldIf: "Gi9", NewIf: "Ge1"}}
	a := Apply(sc, d, dev, ifs, apartNames)
	row := func(name string) *model.Row {
		return a.Data.Tables["interfaces"].Find([]model.KV{{Name: "device", Value: "ix-a01"}, {Name: "name", Value: name}})
	}
	port, base := row("Ge0"), row("Ge0.0")
	if port == nil || base == nil {
		t.Fatalf("the rows: port %v, base %v", port, base)
	}
	for col, want := range map[string]string{"speed": "100", "duplex": "full", "enabled": "true", "description": "sample wan", "ipv4": ""} {
		if got := port.Get(col); got != want {
			t.Errorf("the port: %s = %q, want %q", col, got, want)
		}
	}
	for col, want := range map[string]string{"speed": "", "enabled": "true", "description": "sample wan", "ipv4": "203.0.113.2/30"} {
		if got := base.Get(col); got != want {
			t.Errorf("the base interface: %s = %q, want %q", col, got, want)
		}
	}
	if r := a.Data.Tables["static_routes"].Rows; len(r) != 1 || r[0].Get("out_if") != "Ge0.0" {
		t.Errorf("the route points at %q", r[0].Get("out_if"))
	}
	if row("Ge1") == nil || row("Ge1.0") != nil || row("Ge1").Get("description") != "sample spare" {
		t.Errorf("a port without an address is one row: %v %v", row("Ge1"), row("Ge1.0"))
	}
	if len(a.Shared)+len(a.Clashes)+len(a.Undecided) != 0 {
		t.Errorf("notes: shared %+v, clashes %+v, undecided %+v", a.Shared, a.Clashes, a.Undecided)
	}
}

// The other way: a port and its base interface of the old vendor take the
// same new name and become one row; M-408 only where the two rows have
// different values in a column (the base interface's value is kept).
func TestApplyMergesPort(t *testing.T) {
	sc := defs(t)
	old := func(portOn string) *model.Dataset {
		d := model.NewDataset("old")
		put(d, "devices", k("hostname", "ix-a01"), "vendor", "nec_ix")
		put(d, "interfaces", k("device", "ix-a01", "name", "Ge0"), "kind", "physical", "enabled", portOn, "speed", "100", "port_description", "sample line")
		put(d, "interfaces", k("device", "ix-a01", "name", "Ge0.0"), "kind", "physical", "enabled", "true", "description", "sample wan", "ipv4", "203.0.113.2/30")
		put(d, "interfaces", k("device", "ix-a01", "name", "Ge0.1"), "kind", "subif", "enabled", "true", "encap_vlan", "10", "ipv4", "198.51.100.1/30")
		return d
	}
	dev := []book.DeviceMap{{OldHost: "ix-a01", NewHost: "rt-a01", NewVendor: "cisco_ios"}}
	ifs := []book.IfMap{{NewHost: "rt-a01", OldIf: "Ge0", NewIf: "Gi8"}, {NewHost: "rt-a01", OldIf: "Ge0.0", NewIf: "Gi8"}, {NewHost: "rt-a01", OldIf: "Ge0.1", NewIf: "Gi8.10"}}
	a := Apply(sc, old("true"), dev, ifs, apartNames)
	r := a.Data.Tables["interfaces"].Find([]model.KV{{Name: "device", Value: "rt-a01"}, {Name: "name", Value: "Gi8"}})
	if r == nil {
		t.Fatal("no row of Gi8")
	}
	for col, want := range map[string]string{"speed": "100", "port_description": "sample line", "description": "sample wan", "ipv4": "203.0.113.2/30", "enabled": "true"} {
		if got := r.Get(col); got != want {
			t.Errorf("Gi8: %s = %q, want %q", col, got, want)
		}
	}
	if len(a.Shared)+len(a.Clashes) != 0 {
		t.Errorf("the same values: shared %+v, clashes %+v", a.Shared, a.Clashes)
	}

	a = Apply(sc, old("false"), dev, ifs, apartNames)
	r = a.Data.Tables["interfaces"].Find([]model.KV{{Name: "device", Value: "rt-a01"}, {Name: "name", Value: "Gi8"}})
	if len(a.Shared) != 1 || a.Shared[0].Column != "enabled" || a.Shared[0].Key != "Ge0, Ge0.0" || r.Get("enabled") != "true" {
		t.Errorf("a column with two values: shared %+v, enabled %q", a.Shared, r.Get("enabled"))
	}
	if len(a.Clashes) != 0 {
		t.Errorf("clashes %+v", a.Clashes)
	}

	// The proposal gives the base interface the name of its port.
	got := map[string]string{}
	shapes := func(string, string) *Shape {
		return &Shape{ID: "sample-r", Ports: []ShapePort{{Name: "Gi8", Role: "wan", Sub: "Gi8"}}, Logical: map[string]string{"subif": "{parent}.{vlan}"}}
	}
	_, prop := ProposeWith(old("true"), nil, []book.DeviceMap{{OldHost: "ix-a01", NewHost: "rt-a01", NewVendor: "cisco_ios", NewModel: "sample-r"}}, shapes, apartNames)
	for _, m := range prop {
		got[m.OldIf] = m.NewIf
	}
	wantMap(t, "to another vendor", got, map[string]string{"Ge0": "Gi8", "Ge0.0": "Gi8", "Ge0.1": "Gi8.10"})
}

// An interface a line monitor names is carried over even when it is shut
// down (spec 14.51): before, the proposal gave it "-" and the rewriting
// left the monitor without its target. A shut port nothing names still
// gets "-". Made-up values.
func TestShapeWatchedKept(t *testing.T) {
	d := model.NewDataset("old")
	put(d, "devices", k("hostname", "rt-a01"), "vendor", "cisco_ios")
	put(d, "interfaces", k("device", "rt-a01", "name", "Fa0"), "enabled", "true", "kind", "physical")
	put(d, "switchports", k("device", "rt-a01", "if_name", "Fa0"), "mode", "access", "access_vlan", "10")
	put(d, "interfaces", k("device", "rt-a01", "name", "Vlan10"), "enabled", "true", "kind", "vlan", "vlan_id", "10", "ipv4", "192.0.2.1/26")
	put(d, "interfaces", k("device", "rt-a01", "name", "Gi8"), "enabled", "false", "kind", "physical", "ipv4", "203.0.113.2/30")
	put(d, "interfaces", k("device", "rt-a01", "name", "Gi9"), "enabled", "false", "kind", "physical")
	put(d, "tracks", k("device", "rt-a01", "id", "1"), "type", "interface", "target", "Gi8")
	got := proposeSwitch(t, d)
	wantMap(t, "watched", got, map[string]string{"Gi9": "-"})
	if got["Gi8"] == "" || got["Gi8"] == "-" {
		t.Errorf("watched Gi8 → %q, want a new port", got["Gi8"])
	}
}
