package check_test

import (
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/model"
	"github.com/kojio145/configchief/internal/schema"
)

// What a pack says of its devices, as the checks get it: the vendor
// "sample_a" numbers the access VLANs of its ports "Sw0:port<n>" by itself,
// and takes a list used as a condition by its deny lines too. The tool
// knows no vendor and no form of a name (spec 14.31.3).
func sampleTraits(vendor string) *check.PackModels {
	if vendor != "sample_a" {
		return &check.PackModels{}
	}
	return &check.PackModels{
		LocalAccessVLAN:           func(name string) bool { return strings.HasPrefix(name, "Sw0:port") },
		ACLConditionIgnoresAction: true,
	}
}

func crossWith(sc *schema.Set, ds *model.Dataset, models func(string) *check.PackModels) []check.Finding {
	return check.Cross(check.Input{Schema: sc, Data: ds, Models: models}, check.NewTally())
}

// X-384: the access VLAN of a port that numbers it by itself is not
// compared with the other end; the pair is told as not compared (X-389).
// The modes are still compared.
func TestCrossAccessVLANOfTheDeviceOnly(t *testing.T) {
	sc := defs(t)
	build := func() *model.Dataset {
		ds := model.NewDataset("book")
		put(t, sc, ds, "devices", "hostname", "rt-a01", "vendor", "sample_a")
		put(t, sc, ds, "devices", "hostname", "sw-b01", "vendor", "sample_b")
		port := func(dev, name, peerDev, peerIf string, cells ...string) {
			put(t, sc, ds, "interfaces", "device", dev, "name", name, "kind", "physical", "peer_device", peerDev, "peer_if", peerIf)
			put(t, sc, ds, "switchports", append([]string{"device", dev, "if_name", name}, cells...)...)
		}
		port("rt-a01", "Sw0:port1", "sw-b01", "Port1", "mode", "access", "access_vlan", "1")
		port("sw-b01", "Port1", "rt-a01", "Sw0:port1", "mode", "access", "access_vlan", "100")
		// The same number on both ends: nothing to tell.
		port("rt-a01", "Sw0:port2", "sw-b01", "Port2", "mode", "access", "access_vlan", "2")
		port("sw-b01", "Port2", "rt-a01", "Sw0:port2", "mode", "access", "access_vlan", "2")
		// A trunk on the other end is still an error.
		port("rt-a01", "Sw0:port3", "sw-b01", "Port3", "mode", "access", "access_vlan", "3")
		port("sw-b01", "Port3", "rt-a01", "Sw0:port3", "mode", "trunk")
		// Two ports that carry the VLAN of the frames: still compared.
		put(t, sc, ds, "devices", "hostname", "sw-b02", "vendor", "sample_b")
		port("sw-b01", "Port4", "sw-b02", "Port4", "mode", "access", "access_vlan", "10")
		port("sw-b02", "Port4", "sw-b01", "Port4", "mode", "access", "access_vlan", "20")
		return ds
	}
	// Without the word of the pack, every pair is compared.
	same(t, told(cross(sc, build()), "X-384", "X-389"), []string{
		"X-384 rt-a01 access_vlan",
		"X-384 rt-a01 mode",
		"X-384 sw-b01 access_vlan",
	})
	fs := crossWith(sc, build(), sampleTraits)
	same(t, told(fs, "X-384", "X-389"), []string{
		"X-389 rt-a01 access_vlan",
		"X-384 rt-a01 mode",
		"X-384 sw-b01 access_vlan",
	})
	f := only(fs, "X-389")[0]
	if f.Severity != check.Info || !strings.Contains(f.Message, "rt-a01 Sw0:port1 のアクセス VLAN は、機器の中だけの番号です") || len(f.Evidence) != 2 {
		t.Errorf("X-389: %s %s", f.Severity, text(f))
	}
}

// V-292: a list with a deny line that is a condition of QoS or of policy
// routing, on a device that takes such a list by its deny lines too.
func TestConditionListsWithDeny(t *testing.T) {
	sc := defs(t)
	ds := good(t, sc)
	for _, d := range [][2]string{{"sw-a01", "sample_a"}, {"sw-b01", "sample_b"}} {
		dev := d[0]
		put(t, sc, ds, "devices", "hostname", dev, "vendor", d[1])
		put(t, sc, ds, "interfaces", "device", dev, "name", "Port1", "enabled", "true", "description", "sample port", "policy_route", "PBR-SAMPLE")
		acl := func(name string, actions ...string) {
			put(t, sc, ds, "acls", "device", dev, "name", name, "type", "extended")
			for i, a := range actions {
				put(t, sc, ds, "acl_entries", "device", dev, "acl", name, "seq", string(rune('1'+i))+"0", "action", a, "protocol", "ip", "src", "any", "dst", "any")
			}
		}
		acl("ACL-SAMPLE-QOS", "deny", "permit")         // a condition of QoS, with a deny line
		acl("ACL-SAMPLE-PBR", "deny", "deny", "permit") // a condition of policy routing
		acl("ACL-SAMPLE-RM", "deny", "permit")          // a condition of a policy for routes: not looked at
		acl("ACL-SAMPLE-OK", "permit")                  // a condition without a deny line
		acl("ACL-SAMPLE-IF", "deny", "permit")          // not a condition
		put(t, sc, ds, "qos_classes", "device", dev, "name", "cm-sample", "match", "any")
		put(t, sc, ds, "qos_class_matches", "device", dev, "class", "cm-sample", "seq", "10", "acl", "ACL-SAMPLE-QOS")
		put(t, sc, ds, "qos_class_matches", "device", dev, "class", "cm-sample", "seq", "20", "acl", "ACL-SAMPLE-OK")
		put(t, sc, ds, "route_policies", "device", dev, "name", "PBR-SAMPLE", "seq", "10", "action", "permit", "match_acl", "ACL-SAMPLE-PBR", "set_next_hop", "192.0.2.2")
		put(t, sc, ds, "route_policies", "device", dev, "name", "RM-SAMPLE", "seq", "10", "action", "permit", "match_acl", "ACL-SAMPLE-RM")
		put(t, sc, ds, "bgp_processes", "device", dev, "vrf", "", "asn", "64496")
		put(t, sc, ds, "bgp_neighbors", "device", dev, "vrf", "", "neighbor", "192.0.2.9", "remote_as", "64497", "filter_in", "RM-SAMPLE")
	}
	in := check.Input{Schema: sc, Data: ds, HasPack: func(string) bool { return true }, Models: sampleTraits}
	tally := check.NewTally()
	fs := only(check.Values(in, tally), "V-292")
	if len(fs) != 2 {
		t.Fatalf("V-292: %d findings, want 2: %v", len(fs), told(fs, "V-292"))
	}
	for i, want := range []string{"ACL「ACL-SAMPLE-QOS」は条件（QoS のクラス cm-sample）に使われていて、deny の行が 1 行あります", "ACL「ACL-SAMPLE-PBR」は条件（ポリシールーティングの方針 PBR-SAMPLE）に使われていて、deny の行が 2 行あります"} {
		if fs[i].Device != "sw-a01" || fs[i].Severity != check.Warning || !strings.HasPrefix(fs[i].Message, want) {
			t.Errorf("V-292: %s %s: %s", fs[i].Device, fs[i].Severity, fs[i].Message)
		}
	}
	if !tally.Ran("V-292") {
		t.Error("V-292 did not run")
	}
	// No pack says so: nothing is told.
	in.Models = nil
	if fs := only(check.Values(in, check.NewTally()), "V-292"); len(fs) != 0 {
		t.Errorf("V-292 without the word of a pack: %v", told(fs, "V-292"))
	}
}
