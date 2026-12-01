package check_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/model"
	"github.com/kojio145/configchief/internal/schema"
	"github.com/kojio145/configchief/internal/tmpl"
)

// A check that can say two things of one cell that never come together
// (appendix C 3.1, spec 14.31.3): when the row turns from the one state to
// the other, the finding is another one, so an approval of the first does
// not stay on the second.

// at gives the one finding of a rule on a column of a device.
func at(t *testing.T, fs []check.Finding, rule, dev, col string) check.Finding {
	t.Helper()
	var hit []check.Finding
	for _, f := range fs {
		if f.RuleID == rule && f.Device == dev && f.Ref.Column == col {
			hit = append(hit, f)
		}
	}
	if len(hit) != 1 {
		t.Fatalf("%s %s %s: %d findings, want 1 (%v)", rule, dev, col, len(hit), told(fs, rule))
	}
	return hit[0]
}

// clear empties cells of a row.
func clear(r *model.Row, cols ...string) {
	for _, c := range cols {
		delete(r.Cells, c)
	}
}

func TestValuesKeysTurnWithTheState(t *testing.T) {
	sc := defs(t)
	for _, c := range []struct {
		rule, device, col string
		// build gives the data in the first state and what turns it into
		// the second.
		build func(ds *model.Dataset) (turn func())
	}{
		{"V-211", "rt-a01", "name", func(ds *model.Dataset) func() {
			put(t, sc, ds, "acls", "device", "rt-a01", "name", "ACL-SAMPLE-K", "type", "extended")
			return func() {
				put(t, sc, ds, "acl_entries", "device", "rt-a01", "acl", "ACL-SAMPLE-K", "seq", "10", "action", "deny", "protocol", "ip", "src", "any", "dst", "any")
			}
		}},
		{"V-227", "rt-a01", "dhcp_pd_valid", func(ds *model.Dataset) func() {
			r := put(t, sc, ds, "ipv6_interfaces", "device", "rt-a01", "if_name", "GigabitEthernet0/1", "ra", "send", "dhcp_server", "lan-sample", "dhcp_pd_preferred", "600")
			return func() { set(r, "dhcp_pd_valid", "600") }
		}},
		{"V-227", "rt-a01", "dhcp_pd_valid", func(ds *model.Dataset) func() {
			r := put(t, sc, ds, "ipv6_interfaces", "device", "rt-a01", "if_name", "GigabitEthernet0/1", "ra", "send", "dhcp_pd_valid", "600", "dhcp_pd_preferred", "600")
			return func() { set(r, "dhcp_server", "lan-sample") }
		}},
		{"V-229", "rt-a01", "target", func(ds *model.Dataset) func() {
			r := put(t, sc, ds, "tracks", "device", "rt-a01", "id", "1", "type", "icmp", "target", "sample-target")
			return func() { set(r, "type", "route") }
		}},
		{"V-244", "rt-a01", "local_session_id", func(ds *model.Dataset) func() {
			r := put(t, sc, ds, "l2tpv3", "device", "rt-a01", "if_name", "GigabitEthernet0/1", "peer_address", "203.0.113.2", "local_if", "Loopback0", "vc_id", "101",
				"signaling", "manual", "remote_session_id", "111")
			return func() {
				set(r, "signaling", "dynamic")
				set(r, "local_session_id", "222")
				clear(r, "remote_session_id")
			}
		}},
		{"V-268", "rt-a01", "destination_v6", func(ds *model.Dataset) func() {
			put(t, sc, ds, "interfaces", "device", "rt-a01", "name", "Tunnel1", "enabled", "true", "description", "sample tunnel")
			r := put(t, sc, ds, "tunnels", "device", "rt-a01", "if_name", "Tunnel1", "type", "ipv4_over_ipv6", "source", "GigabitEthernet0/0")
			return func() {
				set(r, "type", "gre")
				set(r, "destination_v6", "2001:db8::2")
			}
		}},
		{"V-276", "rt-a01", "flags", func(ds *model.Dataset) func() {
			put(t, sc, ds, "acls", "device", "rt-a01", "name", "ACL-SAMPLE-K", "type", "extended")
			r := put(t, sc, ds, "acl_entries", "device", "rt-a01", "acl", "ACL-SAMPLE-K", "seq", "10", "action", "permit", "protocol", "udp", "src", "any", "dst", "any", "flags", "ack|syn")
			return func() { set(r, "protocol", "tcp") }
		}},
		{"V-277", "rt-a01", "icmp_type", func(ds *model.Dataset) func() {
			put(t, sc, ds, "acls", "device", "rt-a01", "name", "ACL-SAMPLE-K", "type", "extended")
			r := put(t, sc, ds, "acl_entries", "device", "rt-a01", "acl", "ACL-SAMPLE-K", "seq", "10", "action", "permit", "protocol", "tcp", "src", "any", "dst", "any", "icmp_type", "echo")
			return func() { set(r, "protocol", "udp") }
		}},
		{"V-279", "rt-a01", "start_time", func(ds *model.Dataset) func() {
			r := put(t, sc, ds, "time_ranges", "device", "rt-a01", "name", "TR-SAMPLE-K", "seq", "10", "kind", "periodic", "days", "monday", "start_time", "8:00")
			return func() {
				set(r, "kind", "absolute")
				set(r, "end_date", "2026-12-31")
			}
		}},
		{"V-279", "rt-a01", "days", func(ds *model.Dataset) func() {
			r := put(t, sc, ds, "time_ranges", "device", "rt-a01", "name", "TR-SAMPLE-K", "seq", "10", "kind", "periodic", "start_time", "8:00", "end_time", "18:00")
			return func() {
				set(r, "kind", "absolute")
				set(r, "start_date", "2026-01-01")
				set(r, "end_date", "2026-12-31")
				r.Cells["days"] = &model.Cell{Values: []string{"monday"}, List: true}
			}
		}},
		{"V-280", "rt-a01", "extendable", func(ds *model.Dataset) func() {
			r := put(t, sc, ds, "nat_rules", "device", "rt-a01", "name", "nat-sample", "type", "pat_interface", "extendable", "true")
			return func() { set(r, "type", "dynamic") }
		}},
		{"V-281", "rt-a01", "members", func(ds *model.Dataset) func() {
			r := put(t, sc, ds, "tracks", "device", "rt-a01", "id", "10", "type", "list", "list_rule", "all_up")
			return func() {
				set(r, "type", "icmp")
				set(r, "target", "203.0.113.2")
			}
		}},
		{"V-287", "rt-a02", "type", func(ds *model.Dataset) func() {
			i := put(t, sc, ds, "interfaces", "device", "rt-a02", "name", "Tunnel0", "enabled", "true", "description", "sample etherip")
			put(t, sc, ds, "tunnels", "device", "rt-a02", "if_name", "Tunnel0", "type", "etherip", "source", "192.0.2.2", "destination", "192.0.2.1")
			return func() { set(i, "bridge_group", "7") }
		}},
		{"V-291", "rt-a01", "vrrpv2", func(ds *model.Dataset) func() {
			r := put(t, sc, ds, "fhrp", "device", "rt-a01", "if_name", "GigabitEthernet0/1", "protocol", "hsrp", "group", "1", "virtual_ip", "198.51.100.254", "vrrpv2", "true")
			return func() { set(r, "protocol", "vrrp") }
		}},
		{"V-271", "sw-a01", "vlans", func(ds *model.Dataset) func() {
			put(t, sc, ds, "devices", "hostname", "sw-a01", "vendor", "cisco_ios")
			put(t, sc, ds, "interfaces", "device", "sw-a01", "name", "GigabitEthernet1/0/1", "enabled", "true", "description", "sample port")
			g := put(t, sc, ds, "l2_settings", "device", "sw-a01", "stp_mode", "rstp")
			put(t, sc, ds, "stp_vlans", "device", "sw-a01", "vlans", "10,20", "priority", "8192")
			return func() { set(g, "stp_mode", "mst") }
		}},
		{"V-272", "sw-a01", "stp_priority", func(ds *model.Dataset) func() {
			put(t, sc, ds, "devices", "hostname", "sw-a01", "vendor", "cisco_ios")
			put(t, sc, ds, "interfaces", "device", "sw-a01", "name", "GigabitEthernet1/0/1", "enabled", "true", "description", "sample port")
			g := put(t, sc, ds, "l2_settings", "device", "sw-a01", "stp_mode", "pvst", "stp_priority", "4096")
			return func() { set(g, "stp_mode", "rapid_pvst") }
		}},
	} {
		ds := good(t, sc)
		turn := c.build(ds)
		fs, _ := run(sc, ds, nil)
		before := at(t, fs, c.rule, c.device, c.col)
		turn()
		fs, _ = run(sc, ds, nil)
		after := at(t, fs, c.rule, c.device, c.col)
		if before.Message == after.Message {
			t.Errorf("%s %s: the test does not turn the finding: %s", c.rule, c.col, before.Message)
		}
		if before.Ref != after.Ref {
			t.Errorf("%s %s: the test moved the finding: %v, then %v", c.rule, c.col, before.Ref, after.Ref)
		}
		if before.Key == after.Key {
			t.Errorf("%s %s: one key for two states (an approval would stay):\n  %s\n  %s", c.rule, c.col, before.Message, after.Message)
		}
	}
}

// V-286 and V-281 can say two things of one cell at once: two findings.
func TestValuesKeysApartAtOnce(t *testing.T) {
	sc := defs(t)
	ds := good(t, sc)
	put(t, sc, ds, "qos_classes", "device", "rt-a01", "name", "cm-sample-k", "match", "any")
	put(t, sc, ds, "qos_class_matches", "device", "rt-a01", "class", "cm-sample-k", "seq", "10", "cos", "5", "class_ref", "cm-sample-k")
	put(t, sc, ds, "tracks", "device", "rt-a01", "id", "3", "type", "interface", "target", "GigabitEthernet0/0", "source_if", "GigabitEthernet0/0", "source_ip", "198.51.100.1")
	fs, _ := run(sc, ds, nil)
	for _, c := range []struct{ rule, col string }{{"V-286", "class_ref"}, {"V-281", "source_ip"}} {
		var hit []check.Finding
		for _, f := range only(fs, c.rule) {
			if f.Ref.Column == c.col {
				hit = append(hit, f)
			}
		}
		if len(hit) != 2 {
			t.Fatalf("%s %s: %d findings, want 2", c.rule, c.col, len(hit))
		}
		if hit[0].Key == hit[1].Key {
			t.Errorf("%s %s: two findings with one key: %q and %q", c.rule, c.col, hit[0].Message, hit[1].Message)
		}
	}
}

func TestCrossKeysTurnWithTheState(t *testing.T) {
	sc := defs(t)

	// X-322: the other side has no BGP at all, then none that points back.
	ds := pairBase(t, sc)
	put(t, sc, ds, "bgp_processes", "device", "rt-a01", "vrf", "", "asn", "64496")
	put(t, sc, ds, "bgp_neighbors", "device", "rt-a01", "vrf", "", "neighbor", "192.0.2.2", "remote_as", "64497")
	before := at(t, cross(sc, ds), "X-322", "rt-a01", "neighbor")
	put(t, sc, ds, "bgp_processes", "device", "rt-a02", "vrf", "", "asn", "64497")
	after := at(t, cross(sc, ds), "X-322", "rt-a01", "neighbor")
	turned(t, "X-322", before, after)

	// X-381: the port named on the other side is not there; then another
	// port that is not there either.
	ds, port := l2Base(t, sc)
	port("sw-a01", "GigabitEthernet1/0/1", "sw-a02", "GigabitEthernet1/0/9")
	before = at(t, cross(sc, ds), "X-381", "sw-a01", "peer_if")
	set(ds.Tables["interfaces"].Rows[0], "peer_if", "GigabitEthernet1/0/8")
	after = at(t, cross(sc, ds), "X-381", "sw-a01", "peer_if")
	turned(t, "X-381", before, after)

	// X-385: a member of a LAG whose other end is in none; then the port
	// leads to another port that is in none.
	ds, port = l2Base(t, sc)
	port("sw-a01", "GigabitEthernet1/0/1", "sw-a02", "GigabitEthernet1/0/1")
	port("sw-a02", "GigabitEthernet1/0/1", "", "")
	port("sw-a02", "GigabitEthernet1/0/2", "", "")
	put(t, sc, ds, "lags", "device", "sw-a01", "if_name", "GigabitEthernet1/0/1", "group", "1", "mode", "on")
	before = at(t, cross(sc, ds), "X-385", "sw-a01", "group")
	set(ds.Tables["interfaces"].Rows[0], "peer_if", "GigabitEthernet1/0/2")
	after = at(t, cross(sc, ds), "X-385", "sw-a01", "group")
	turned(t, "X-385", before, after)

	// X-388: one side only, in the one mode and then in the other.
	ds, port = l2Base(t, sc)
	port("sw-a01", "GigabitEthernet1/0/1", "sw-a02", "GigabitEthernet1/0/1", "mode", "trunk", "udld", "enable")
	port("sw-a02", "GigabitEthernet1/0/1", "sw-a01", "GigabitEthernet1/0/1", "mode", "trunk")
	before = at(t, cross(sc, ds), "X-388", "sw-a01", "udld")
	set(ds.Tables["switchports"].Rows[0], "udld", "aggressive")
	after = at(t, cross(sc, ds), "X-388", "sw-a01", "udld")
	turned(t, "X-388", before, after)
}

func turned(t *testing.T, rule string, before, after check.Finding) {
	t.Helper()
	if before.Message == after.Message {
		t.Errorf("%s: the test does not turn the finding: %s", rule, before.Message)
	}
	if before.Ref != after.Ref {
		t.Errorf("%s: the test moved the finding: %v, then %v", rule, before.Ref, after.Ref)
	}
	if before.Key == after.Key {
		t.Errorf("%s: one key for two states (an approval would stay):\n  %s\n  %s", rule, before.Message, after.Message)
	}
}

// X-314: the MTU and the MSS of one pair of tunnel interfaces are two
// findings, also when the numbers are the same.
func TestCrossTunnelMTUAndMSSKeysApart(t *testing.T) {
	sc := defs(t)
	ds := tunnelPair(t, sc)
	fs := only(cross(sc, ds), "X-314")
	if len(fs) != 2 {
		t.Fatalf("X-314: %d findings, want 2 (%v)", len(fs), told(fs, "X-314"))
	}
	if fs[0].Key == fs[1].Key {
		t.Errorf("X-314: two findings with one key: %q and %q", fs[0].Message, fs[1].Message)
	}
}

func tunnelPair(t *testing.T, sc *schema.Set) *model.Dataset {
	ds := vpnBase(t, sc)
	put(t, sc, ds, "interfaces", "device", "rt-a01", "name", "Tunnel1", "kind", "tunnel", "ipv4", "192.0.2.209/30", "mtu", "1400", "tcp_mss", "1400")
	put(t, sc, ds, "interfaces", "device", "ix-a02", "name", "Tunnel0.0", "kind", "tunnel", "ipv4", "192.0.2.210/30", "mtu", "1300", "tcp_mss", "1300")
	put(t, sc, ds, "tunnels", "device", "rt-a01", "if_name", "Tunnel1", "type", "gre", "source", "GigabitEthernet0/0", "destination", "203.0.113.21")
	put(t, sc, ds, "tunnels", "device", "ix-a02", "if_name", "Tunnel0.0", "type", "gre", "source", "GigaEthernet0.0", "destination", "203.0.113.9")
	return ds
}

// X-365 in a renewal that keeps the vendor: every link has a key that each
// end saved in its own way. The pairs of a device are one finding, not one
// for each pair (spec 14.31.3); no pair is left out, and a finding holds 50
// pairs at most.
func TestCrossSavedSecretsOfADevice(t *testing.T) {
	sc := defs(t)
	const spokes = 60
	ds := model.NewDataset("book")
	put(t, sc, ds, "devices", "hostname", "rt-a00", "vendor", "cisco_ios")
	put(t, sc, ds, "ospf_processes", "device", "rt-a00", "process_id", "1")
	var far []*model.Row
	for i := 1; i <= spokes; i++ {
		host := fmt.Sprintf("rt-b%02d", i)
		hubIf := fmt.Sprintf("GigabitEthernet0/%d", i)
		net := fmt.Sprintf("198.18.%d.", i)
		put(t, sc, ds, "devices", "hostname", host, "vendor", "cisco_ios")
		put(t, sc, ds, "interfaces", "device", "rt-a00", "name", hubIf, "kind", "physical", "ipv4", net+"1/30")
		put(t, sc, ds, "interfaces", "device", host, "name", "GigabitEthernet0/0", "kind", "physical", "ipv4", net+"2/30")
		put(t, sc, ds, "ospf_processes", "device", host, "process_id", "1")
		put(t, sc, ds, "ospf_interfaces", "device", "rt-a00", "process_id", "1", "if_name", hubIf, "area", "0", "auth_type", "md5", "auth_key_id", "1",
			"auth_key", fmt.Sprintf("7 dummy7sampleA%02d", i))
		far = append(far, put(t, sc, ds, "ospf_interfaces", "device", host, "process_id", "1", "if_name", "GigabitEthernet0/0", "area", "0", "auth_type", "md5", "auth_key_id", "1",
			"auth_key", fmt.Sprintf("7 dummy7sampleB%02d", i)))
	}
	all := cross(sc, ds)
	fs := only(all, "X-365")
	if len(all) != len(fs) {
		t.Errorf("other findings: %v", told(all, "X-"))
	}
	if len(fs) != 2 {
		t.Fatalf("X-365: %d findings for %d pairs of one device, want 2 (50 pairs and 10)", len(fs), spokes)
	}
	pairs := 0
	for _, f := range fs {
		if f.Device != "rt-a00" || f.Severity != check.Warning || f.At == "" {
			t.Errorf("X-365: device %q, severity %s, cell %q", f.Device, f.Severity, f.At)
		}
		pairs += len(f.Evidence)
		if strings.Contains(text(f), "dummy7sample") {
			t.Errorf("a secret is in the finding: %s", text(f))
		}
	}
	if pairs != spokes || len(fs[0].Evidence) != 50 {
		t.Errorf("X-365: %d pairs in the evidence (%d in the first finding), want %d (50)", pairs, len(fs[0].Evidence), spokes)
	}
	for i := 1; i <= spokes; i++ {
		if host := fmt.Sprintf("rt-b%02d ", i); !strings.Contains(text(fs[0])+text(fs[1]), host) {
			t.Errorf("X-365 does not name the pair with %s", host)
		}
	}
	// The secret of one pair changes: the finding that holds the pair is
	// another one, the other finding stays.
	set(far[0], "auth_key", "7 dummy7sampleC01")
	again := only(cross(sc, ds), "X-365")
	if len(again) != 2 || again[0].Key == fs[0].Key || again[1].Key != fs[1].Key {
		t.Errorf("X-365: the keys after one secret changed: %v, were %v", keysOf(again), keysOf(fs))
	}
	// The two ends of a pair get the same text: the pair is gone from the
	// finding, and the finding is another one.
	set(far[spokes-1], "auth_key", fmt.Sprintf("7 dummy7sampleA%02d", spokes))
	last := only(cross(sc, ds), "X-365")
	if len(last) != 2 || len(last[1].Evidence) != 9 || last[1].Key == again[1].Key {
		t.Errorf("X-365: a pair that agrees now is still told, or the key stayed: %v", told(last, "X-365"))
	}
}

func keysOf(fs []check.Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Key)
	}
	return out
}

// A device with one pair that cannot be compared is told as that pair.
func TestCrossSavedSecretsOnePair(t *testing.T) {
	sc := defs(t)
	ds := pairBase(t, sc)
	for _, d := range [][2]string{{"rt-a01", "7 dummy7sample0A1B"}, {"rt-a02", "7 dummy7sample2C3D"}} {
		put(t, sc, ds, "ospf_processes", "device", d[0], "process_id", "1")
		put(t, sc, ds, "ospf_interfaces", "device", d[0], "process_id", "1", "if_name", "GigabitEthernet0/0", "area", "0", "auth_type", "md5", "auth_key_id", "1", "auth_key", d[1])
	}
	fs := only(cross(sc, ds), "X-365")
	if len(fs) != 1 || len(fs[0].Evidence) != 2 || fs[0].Ref.Column != "auth_key" ||
		fs[0].Message != "OSPF の認証の鍵が、機器が保存した形（種別と値）なので、rt-a02 GigabitEthernet0/0 と同じ値かどうかを比べられません" {
		t.Errorf("X-365 for one pair: %v", fs)
	}
}

// A list of VLANs that stops a template where it turns the list into
// numbers (tmpl.Ranges) is told by V-257 before, with its cell: the allowed
// VLANs and the two lists of a hybrid port (spec 14.31.3).
func TestVLANListsAreToldBeforeTheTemplate(t *testing.T) {
	sc := defs(t)
	stops := 0
	for _, v := range []string{
		"10|20-30", "10,20", "1-4094", // can be read
		"add", "add|10", "10|except", "10-x", "x-10", "30-20", "1-9999", "-5", "10-", "10 - 20", "10;20", "99999999999999999999", "１０", "10-20-30",
		"0", "4095", "+10", // numbers a template takes and no VLAN has
	} {
		_, err := tmpl.Ranges(strings.Split(v, "|"))
		if err != nil {
			stops++
		}
		for _, col := range []string{"allowed_vlans", "hybrid_tagged", "hybrid_untagged"} {
			ds := good(t, sc)
			put(t, sc, ds, "interfaces", "device", "rt-a02", "name", "GigabitEthernet0/3", "enabled", "true", "description", "sample trunk")
			put(t, sc, ds, "switchports", "device", "rt-a02", "if_name", "GigabitEthernet0/3", "mode", "trunk", col, v)
			fs, _ := run(sc, ds, nil)
			var told []check.Finding
			for _, f := range only(fs, "V-257") {
				if f.Ref.Column == col {
					told = append(told, f)
				}
			}
			bad := err != nil || v == "0" || v == "4095" || v == "+10"
			if bad && len(told) != 1 {
				t.Errorf("%s %q: %d findings of V-257, want 1 (the template stops: %v)", col, v, len(told), err)
			}
			if !bad && len(told) != 0 {
				t.Errorf("%s %q: V-257 for a list that can be read: %s", col, v, told[0].Message)
			}
		}
	}
	if stops < 12 {
		t.Errorf("the test has %d lists that stop a template, want 12 or more", stops)
	}
	// The words all and none stand for no number in a template: a hybrid
	// port would be written with the word. They are for the allowed VLANs
	// only.
	for _, v := range []string{"all", "none", "ALL"} {
		for col, want := range map[string]int{"allowed_vlans": 0, "hybrid_tagged": 1, "hybrid_untagged": 1} {
			ds := good(t, sc)
			put(t, sc, ds, "interfaces", "device", "rt-a02", "name", "GigabitEthernet0/3", "enabled", "true", "description", "sample trunk")
			put(t, sc, ds, "switchports", "device", "rt-a02", "if_name", "GigabitEthernet0/3", "mode", "trunk", col, v)
			fs, _ := run(sc, ds, nil)
			if got := len(only(fs, "V-257")); got != want {
				t.Errorf("%s %q: %d findings of V-257, want %d", col, v, got, want)
			}
		}
	}
}
