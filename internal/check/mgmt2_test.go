package check_test

import "testing"

// The checks of appendix A 3.34: V-350 to V-356.
func TestValuesMgmtRest(t *testing.T) {
	sc := defs(t)
	ds := good(t, sc)
	// Nothing to tell: a group with its view, a schedule with its commands,
	// the settings in their sets.
	put(t, sc, ds, "devices", "hostname", "rt-g03", "vendor", "cisco_ios")
	put(t, sc, ds, "snmp_views", "device", "rt-g03", "name", "VIEW-SAMPLE", "oid", "iso", "mode", "included")
	put(t, sc, ds, "snmp_groups", "device", "rt-g03", "name", "GRP-SAMPLE", "version", "3", "security_level", "priv", "read_view", "VIEW-SAMPLE")
	put(t, sc, ds, "kron_policies", "device", "rt-g03", "name", "PL-SAMPLE", "seq", "1", "command", "show version")
	put(t, sc, ds, "kron_occurrences", "device", "rt-g03", "name", "OCC-SAMPLE", "schedule", "at 3:00", "repeat", "recurring", "policies", "PL-SAMPLE")
	put(t, sc, ds, "mgmt_settings", "device", "rt-g03", "login_block_seconds", "120", "login_block_attempts", "3", "login_block_within", "60")
	put(t, sc, ds, "users", "device", "rt-g03", "name", "sample-none", "nopassword", "true")
	// What is told.
	put(t, sc, ds, "devices", "hostname", "rt-g04", "vendor", "cisco_ios")
	put(t, sc, ds, "snmp_groups", "device", "rt-g04", "name", "GRP-SAMPLE", "version", "2c", "security_level", "auth", "read_view", "VIEW-NONE")
	put(t, sc, ds, "mgmt_settings", "device", "rt-g04", "login_block_seconds", "120", "https_trustpoint", "TP-NONE")
	put(t, sc, ds, "system_settings", "device", "rt-g04", "scheduler_interrupt_time", "20000")
	put(t, sc, ds, "cpu_thresholds", "device", "rt-g04", "type", "total", "rising", "80", "rising_interval", "5", "falling", "40")
	put(t, sc, ds, "terminal_lines", "device", "rt-g04", "line", "vty", "auth", "local")
	put(t, sc, ds, "pki_trustpoints", "device", "rt-g04", "name", "TP-SAMPLE", "enrollment", "terminal", "enrollment_url", "http://192.0.2.90")
	put(t, sc, ds, "users", "device", "rt-g04", "name", "sample-user", "secret", "dummySampleValue1", "nopassword", "true")
	put(t, sc, ds, "users", "device", "rt-g04", "name", "sample-nobody")
	put(t, sc, ds, "kron_occurrences", "device", "rt-g04", "name", "OCC-SAMPLE", "schedule", "at 3:00", "repeat", "recurring", "policies", "PL-NONE")

	fs, tally := run(sc, ds, nil)
	same(t, told(fs, "V-35"), []string{
		"V-350 rt-g04 ",
		"V-351 rt-g04 ",
		"V-352 rt-g04 ",
		"V-352 rt-g04 ",
		"V-353 rt-g04 ",
		"V-354 rt-g04 ",
		"V-355 rt-g04 ",
		"V-356 rt-g04 https_trustpoint",
		"V-356 rt-g04 policies",
		"V-356 rt-g04 read_view",
	})
	if !tally.Ran("V-356") {
		t.Error("V-356 did not run")
	}
	// A user without a password, and without the mark that it has none.
	n := 0
	for _, f := range fs {
		if f.RuleID == "V-101" && f.Device == "rt-g04" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("V-101 for rt-g04: %d, want 1", n)
	}
}
