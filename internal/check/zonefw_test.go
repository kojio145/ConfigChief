package check_test

import (
	"testing"
)

// V-340 to V-345: the zone-based firewall and the old inspection (appendix
// A 3.33).
func TestZoneFirewall(t *testing.T) {
	sc := defs(t)
	ds := good(t, sc)
	// Two zones with an interface each, a pair with a policy, a class with
	// an access list: nothing to tell.
	put(t, sc, ds, "acls", "device", "rt-a01", "name", "ACL-SAMPLE", "type", "extended")
	in := put(t, sc, ds, "fw_zones", "device", "rt-a01", "name", "INSIDE", "interfaces", "GigabitEthernet0/1")
	out := put(t, sc, ds, "fw_zones", "device", "rt-a01", "name", "OUTSIDE", "interfaces", "GigabitEthernet0/0")
	pair := put(t, sc, ds, "fw_zone_pairs", "device", "rt-a01", "name", "ZP-IN-OUT", "source", "INSIDE", "destination", "OUTSIDE", "policy", "PM-SAMPLE")
	put(t, sc, ds, "fw_classes", "device", "rt-a01", "name", "CM-SAMPLE", "match", "all")
	m1 := put(t, sc, ds, "fw_class_matches", "device", "rt-a01", "class", "CM-SAMPLE", "seq", "10", "acl", "ACL-SAMPLE")
	put(t, sc, ds, "fw_class_matches", "device", "rt-a01", "class", "CM-SAMPLE", "seq", "20", "protocol", "tcp")
	p1 := put(t, sc, ds, "fw_policies", "device", "rt-a01", "policy", "PM-SAMPLE", "class", "CM-SAMPLE", "seq", "10", "action", "inspect", "parameter", "PMAP-SAMPLE", "police_rate", "8000000", "police_burst", "16000")
	p2 := put(t, sc, ds, "fw_policies", "device", "rt-a01", "policy", "PM-SAMPLE", "class", "default", "seq", "20", "action", "drop", "log", "true")
	pm := put(t, sc, ds, "fw_parameters", "device", "rt-a01", "kind", "map", "name", "PMAP-SAMPLE", "sessions_max", "1000", "tcp_host_max_incomplete", "50", "tcp_host_block_time", "1")
	cl := put(t, sc, ds, "fw_parameters", "device", "rt-a01", "kind", "classic", "name", "", "audit_trail", "true")
	ir := put(t, sc, ds, "fw_inspect_rules", "device", "rt-a01", "name", "FW-SAMPLE", "protocol", "tcp", "router_traffic", "true")
	put(t, sc, ds, "fw_inspect_bindings", "device", "rt-a01", "if_name", "GigabitEthernet0/0", "direction", "out", "name", "FW-SAMPLE")
	ids := []string{"V-340", "V-341", "V-342", "V-343", "V-344", "V-345"}
	fs, tally := run(sc, ds, nil)
	same(t, told(fs, append(ids, "V-106")...), nil)
	for _, id := range ids {
		if !tally.Ran(id) {
			t.Errorf("%s did not run", id)
		}
	}

	// V-340: a list that is nowhere; an IPv6 list is one too.
	set(m1, "acl", "ACL-NOWHERE")
	fs, _ = run(sc, ds, nil)
	same(t, told(fs, ids...), []string{"V-340 rt-a01 acl"})
	put(t, sc, ds, "ipv6_acl_entries", "device", "rt-a01", "acl", "ACL6-SAMPLE", "seq", "10", "action", "permit", "protocol", "ipv6", "src", "any", "dst", "any")
	set(m1, "acl", "ACL6-SAMPLE")
	fs, _ = run(sc, ds, nil)
	same(t, told(fs, ids...), nil)

	// V-341: a zone with no interface. V-342: a zone in no pair (the zone
	// "default" lists no interface and is in no pair here). V-343: a pair
	// with no policy. V-345: an interface in two zones.
	set(pair, "policy", "")
	set(out, "interfaces", "GigabitEthernet0/1")
	put(t, sc, ds, "fw_zones", "device", "rt-a01", "name", "DMZ")
	put(t, sc, ds, "fw_zones", "device", "rt-a01", "name", "default")
	put(t, sc, ds, "fw_zones", "device", "rt-a01", "name", "GUEST", "interfaces", "Loopback0")
	fs, _ = run(sc, ds, nil)
	same(t, told(fs, ids...), []string{
		"V-341 rt-a01 interfaces", "V-342 rt-a01 name", "V-342 rt-a01 name", "V-343 rt-a01 policy", "V-345 rt-a01 interfaces",
	})
	set(pair, "policy", "PM-SAMPLE")
	set(out, "interfaces", "GigabitEthernet0/0")
	_ = in

	// V-344: two conditions on a row, a log on inspect, parameters on
	// drop, a burst with no rate, no name on a map row, a limit of sessions
	// and the mismatch of zones on a classic row (its name is a VRF: no
	// finding), a time under attack alone, a block time alone, the traffic
	// of the device and a Java list on DNS, self on both sides.
	set(m1, "protocol", "udp")
	set(p1, "log", "true")
	set(p1, "police_rate", "")
	set(p2, "parameter", "PMAP-SAMPLE")
	set(pm, "name", "")
	set(pm, "tcp_host_max_incomplete", "")
	set(cl, "name", "OLD")
	set(cl, "sessions_max", "10")
	set(cl, "zone_mismatch_drop", "true")
	set(cl, "udp_idle_ageout", "20")
	set(ir, "protocol", "dns")
	set(ir, "java_list", "10")
	put(t, sc, ds, "fw_zone_pairs", "device", "rt-a01", "name", "ZP-SELF", "source", "self", "destination", "self", "policy", "PM-SAMPLE")
	fs, _ = run(sc, ds, nil)
	same(t, told(fs, "V-344"), []string{
		"V-344 rt-a01 protocol", "V-344 rt-a01 log", "V-344 rt-a01 police_burst", "V-344 rt-a01 parameter",
		"V-344 rt-a01 name", "V-344 rt-a01 tcp_host_block_time", "V-344 rt-a01 sessions_max",
		"V-344 rt-a01 zone_mismatch_drop", "V-344 rt-a01 udp_idle_ageout", "V-344 rt-a01 router_traffic", "V-344 rt-a01 java_list", "V-344 rt-a01 destination",
	})
}

// V-344 of the application (Layer 7) inspection: the conditions of an
// application class, the actions of an application policy, and the policy
// put on a class that does not inspect.
func TestZoneFirewallApplication(t *testing.T) {
	sc := defs(t)
	ds := good(t, sc)
	put(t, sc, ds, "fw_classes", "device", "rt-a01", "name", "CM-HTTP", "match", "any", "app", "http")
	put(t, sc, ds, "fw_classes", "device", "rt-a01", "name", "CM-WEB", "match", "any")
	put(t, sc, ds, "fw_class_matches", "device", "rt-a01", "class", "CM-HTTP", "seq", "10", "app_match", "request method connect")
	put(t, sc, ds, "fw_class_matches", "device", "rt-a01", "class", "CM-WEB", "seq", "10", "protocol", "http")
	put(t, sc, ds, "fw_policies", "device", "rt-a01", "policy", "PM-HTTP", "class", "CM-HTTP", "seq", "10", "app", "http", "action", "reset", "log", "true")
	put(t, sc, ds, "fw_policies", "device", "rt-a01", "policy", "PM-SAMPLE", "class", "CM-WEB", "seq", "10", "action", "inspect", "app_policy", "PM-HTTP")
	fs, _ := run(sc, ds, nil)
	same(t, told(fs, "V-344", "V-106"), nil)

	put(t, sc, ds, "fw_class_matches", "device", "rt-a01", "class", "CM-HTTP", "seq", "20", "protocol", "tcp")
	put(t, sc, ds, "fw_class_matches", "device", "rt-a01", "class", "CM-WEB", "seq", "20", "app_match", "request method post")
	put(t, sc, ds, "fw_policies", "device", "rt-a01", "policy", "PM-HTTP", "class", "default", "seq", "20", "app", "http", "action", "drop")
	put(t, sc, ds, "fw_policies", "device", "rt-a01", "policy", "PM-SAMPLE", "class", "default", "seq", "20", "action", "allow", "app_policy", "PM-HTTP")
	fs, _ = run(sc, ds, nil)
	same(t, told(fs, "V-344"), []string{
		"V-344 rt-a01 app_match", "V-344 rt-a01 app_match", "V-344 rt-a01 action", "V-344 rt-a01 action", "V-344 rt-a01 app_policy",
	})
}
