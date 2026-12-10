package packs

import (
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/pack"
)

// The names of interfaces a device of each bundled model may have (V-111,
// appendix C 1.1): the ports of the model, the logical interfaces the pack
// knows, and their subinterfaces. Upper and lower case do not matter.
func TestFitsModel(t *testing.T) {
	cases := []struct {
		pack, model string
		fit, not    []string
	}{
		{"cisco_ios", "isr-xe-8ge-2ge",
			[]string{"GigabitEthernet0/0/0", "gigabitethernet0/0/1", "GigabitEthernet0/1/7", "GigabitEthernet0/0/0.100", "Vlan10", "Loopback0", "Tunnel5", "Dialer1", "Port-channel1", "Port-channel1.20", "BVI1", "Virtual-Template1", "Null0"},
			[]string{"GigabitEthernet0/1/8", "GigabitEthernet0/0/2", "GigabitEthernet0/2/0.10", "FastEthernet0", "Serial0/1/0", "Unknown1"}},
		{"cisco_ios", "isr-4fe-1fe",
			[]string{"FastEthernet0", "FastEthernet3", "FastEthernet4", "FastEthernet4.10", "Vlan1"},
			[]string{"FastEthernet5", "GigabitEthernet0"}},
		{"nec_ix", "ix-2ge-8sw",
			[]string{"GigaEthernet0", "GigaEthernet0.0", "GigaEthernet0.1", "GigaEthernet1", "GigaEthernet1.3", "GigaEthernet2:port8", "GigaEthernet2", "GigaEthernet2.0", "GigaEthernet2:3.0", "GigaEthernet2:3.1", "Loopback0.0", "Tunnel10.0", "BVI0", "Null0.0", "USB-Serial0.0"},
			[]string{"GigaEthernet2:port9", "GigaEthernet3", "GigaEthernet3.0", "GigaEthernet1:port1", "GigaEthernet1:2.0"}},
		{"nec_ix", "ix-1ge-4sw",
			[]string{"GigaEthernet0", "GigaEthernet0.0", "GigaEthernet0.2", "GigaEthernet1", "GigaEthernet1.0", "GigaEthernet1:port4", "GigaEthernet1:2.0"},
			[]string{"GigaEthernet2", "GigaEthernet2.0", "GigaEthernet1:port5"}},
		{"nec_ix", "ix-4ge",
			[]string{"GigaEthernet3", "GigaEthernet3.0", "GigaEthernet3.2"},
			[]string{"GigaEthernet4", "GigaEthernet4.0", "GigaEthernet2:port1", "GigaEthernet2:1.0", "GigaEthernet2.0x"}},
		{"nec_qx", "qx-24ge-4xge",
			[]string{"GigabitEthernet1/0/1", "GigabitEthernet1/0/24", "Ten-GigabitEthernet1/0/28", "Vlan-interface100", "LoopBack0", "Bridge-Aggregation1", "NULL0", "Null0"},
			[]string{"GigabitEthernet1/0/25", "Ten-GigabitEthernet1/0/49", "GigabitEthernet2/0/1", "Route-Aggregation1"}},
	}
	loaded := map[string]*pack.Pack{}
	for _, c := range cases {
		p := loaded[c.pack]
		if p == nil {
			fsys, err := FS(c.pack)
			if err != nil {
				t.Fatal(err)
			}
			if p, err = pack.Load(fsys); err != nil {
				t.Fatal(err)
			}
			loaded[c.pack] = p
		}
		m := p.Model(c.model)
		if m == nil {
			t.Fatalf("%s has no model %s", c.pack, c.model)
		}
		for _, n := range c.fit {
			if !p.FitsModel(m, n) {
				t.Errorf("%s %s: %s does not fit", c.pack, c.model, n)
			}
		}
		for _, n := range c.not {
			if p.FitsModel(m, n) {
				t.Errorf("%s %s: %s fits", c.pack, c.model, n)
			}
		}
	}
	// ix-4ge has no built-in switch; no model of NEC IX and NEC QX has
	// EIGRP, and the finding says what to do instead (G-607).
	p := loaded["nec_ix"]
	if u := p.Model("ix-4ge").Unsupported; len(u) != 9 || u[0].Table != "switchports" || u[6].Table != "bgp_vpn_neighbors" || u[8].Table != "multicast_routes" {
		t.Errorf("ix-4ge unsupported = %+v", u)
	}
	for _, id := range []string{"nec_ix", "nec_qx"} {
		for _, m := range loaded[id].Models {
			tables := map[string]bool{}
			for _, u := range m.Unsupported {
				if u.Name == "EIGRP" && strings.Contains(u.Hint, "OSPF かスタティック") {
					tables[u.Table] = true
				}
			}
			if len(tables) != 5 || !tables["eigrp_processes"] || !tables["eigrp_interfaces"] || !tables["eigrp_redistribute"] || !tables["eigrp_offsets"] || !tables["eigrp_summary_metrics"] {
				t.Errorf("%s %s: EIGRP is not said to be missing: %+v", id, m.ID, m.Unsupported)
			}
			// Neither has the zone-based firewall nor the old inspection
			// of Cisco (appendix A 3.33): NEC QX says so of the eight
			// tables, with what to do; NEC IX turns them into its filters
			// (adapt.yaml) and says nothing here.
			fw := map[string]bool{}
			for _, u := range m.Unsupported {
				if strings.HasPrefix(u.Table, "fw_") && (u.Name == "ゾーンのファイアウォール" || u.Name == "古い検査（CBAC）") &&
					u.When == "" && strings.Contains(u.Hint, "設計し直") && strings.Contains(u.Hint, "ツールは書き換えません") {
					fw[u.Table] = true
				}
			}
			if id == "nec_ix" {
				if len(fw) > 0 {
					t.Errorf("%s %s: the firewall is said to be missing: %v", id, m.ID, fw)
				}
				continue
			}
			for _, tb := range []string{"fw_zones", "fw_zone_pairs", "fw_classes", "fw_class_matches", "fw_policies", "fw_parameters", "fw_inspect_rules", "fw_inspect_bindings", "fw_regex"} {
				if !fw[tb] {
					t.Errorf("%s %s: the firewall table %s is not said to be missing", id, m.ID, tb)
				}
			}
		}
	}
}

// What the bundled packs say of the names of interfaces (appendix B 6.1,
// names): only the pack whose vendor names the interface of a VLAN by a
// number says so, and the others tell no VLAN from a name.
func TestNamesOfPacks(t *testing.T) {
	load := func(id string) *pack.Pack {
		fsys, err := FS(id)
		if err != nil {
			t.Fatal(err)
		}
		p, err := pack.Load(fsys)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	ix := load("nec_ix")
	for name, want := range map[string]string{"GigaEthernet2:3.0": "3", "GigaEthernet1:12.0": "12", "GigaEthernet2:3.1": "", "GigaEthernet2:port3": "", "GigaEthernet0.0": "", "BVI3": ""} {
		if got := ix.VlanOfIf(name); got != want {
			t.Errorf("nec_ix VlanOfIf(%s) = %q, want %q", name, got, want)
		}
	}
	// A subinterface is under the port, which has a row of its own apart
	// from its base interface (spec 14.46).
	if parent, n := ix.SubifOf("GigaEthernet0.2"); parent != "GigaEthernet0" || n != "2" {
		t.Errorf("nec_ix SubifOf = %q, %q", parent, n)
	}
	if parent, _ := ix.SubifOf("GigaEthernet0.0"); parent != "" {
		t.Errorf("nec_ix: the base interface is no subinterface (%q)", parent)
	}
	for name, want := range map[string]string{"GigaEthernet0": "GigaEthernet0.0", "GigaEthernet12": "GigaEthernet12.0", "GigaEthernet0.0": "", "GigaEthernet2:port1": "", "Loopback0": "", "BVI0": ""} {
		if got := ix.PortBase(name); got != want {
			t.Errorf("nec_ix PortBase(%s) = %q, want %q", name, got, want)
		}
	}
	if stay, both := ix.PortColumns(); len(stay) == 0 || len(both) == 0 {
		t.Errorf("nec_ix PortColumns = %v, %v", stay, both)
	}
	for _, id := range []string{"cisco_ios", "nec_qx"} {
		p := load(id)
		if got := p.VlanOfIf("GigaEthernet2:3.0"); got != "" {
			t.Errorf("%s tells a VLAN from a name of another vendor: %q", id, got)
		}
		if parent, n := p.SubifOf("GigabitEthernet0/0.100"); parent != "GigabitEthernet0/0" || n != "100" {
			t.Errorf("%s SubifOf = %q, %q", id, parent, n)
		}
		if b := p.PortBase("GigabitEthernet0/0"); b != "" {
			t.Errorf("%s keeps a port apart from its interface: %q", id, b)
		}
	}
}
