package check_test

import "testing"

// The checks of appendix A 3.37 for 802.1X in the new form: V-380 and V-381.
func TestValuesDot1xNew(t *testing.T) {
	sc := defs(t)
	ds := good(t, sc)
	put(t, sc, ds, "devices", "hostname", "sw-d05", "vendor", "cisco_ios")
	// Nothing to tell.
	put(t, sc, ds, "auth_policy_rules", "device", "sw-d05", "policy", "SAMPLE-OK", "event", "session-started", "class_seq", "10", "class", "always", "action_seq", "10", "action", "authenticate", "method", "dot1x", "retries", "2", "retry_time", "0")
	put(t, sc, ds, "auth_class_conditions", "device", "sw-d05", "class", "SAMPLE-OK", "seq", "10", "kind", "method", "method", "mab")
	put(t, sc, ds, "switchports", "device", "sw-d05", "if_name", "GigabitEthernet1/0/1", "auth_policy", "SAMPLE-OK", "auth_port_control", "auto", "auth_periodic", "true")
	// V-380: an action without its method, a restart without its time,
	// retries alone; a condition without its value.
	put(t, sc, ds, "auth_policy_rules", "device", "sw-d05", "policy", "SAMPLE-BAD", "event", "session-started", "class_seq", "10", "class", "always", "action_seq", "10", "action", "terminate")
	put(t, sc, ds, "auth_policy_rules", "device", "sw-d05", "policy", "SAMPLE-BAD", "event", "session-started", "class_seq", "10", "class", "always", "action_seq", "20", "action", "restart")
	put(t, sc, ds, "auth_policy_rules", "device", "sw-d05", "policy", "SAMPLE-BAD", "event", "session-started", "class_seq", "10", "class", "always", "action_seq", "30", "action", "authenticate", "method", "mab", "retries", "2")
	put(t, sc, ds, "auth_class_conditions", "device", "sw-d05", "class", "SAMPLE-BAD", "seq", "10", "kind", "result_type")
	// V-381: a value of the old form on a port with a policy.
	put(t, sc, ds, "switchports", "device", "sw-d05", "if_name", "GigabitEthernet1/0/2", "auth_policy", "SAMPLE-OK", "auth_dead_vlan", "30")

	fs, tally := run(sc, ds, nil)
	same(t, told(fs, "V-38"), []string{
		"V-380 sw-d05 ",
		"V-380 sw-d05 ",
		"V-380 sw-d05 ",
		"V-380 sw-d05 ",
		"V-381 sw-d05 ",
	})
	for _, id := range []string{"V-380", "V-381"} {
		if !tally.Ran(id) {
			t.Errorf("%s did not run", id)
		}
	}
}
