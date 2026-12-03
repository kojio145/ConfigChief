package check_test

import "testing"

// The checks of appendix A 3.29: V-300 and V-301.
func TestValuesMgmt(t *testing.T) {
	sc := defs(t)
	ds := good(t, sc)
	// Nothing to tell: a group of a server that is there, a method that
	// names the group, a list of logins the remote access names.
	put(t, sc, ds, "devices", "hostname", "rt-a03", "vendor", "cisco_ios", "aaa", "true")
	put(t, sc, ds, "aaa_servers", "device", "rt-a03", "protocol", "tacacs", "name", "TAC-SAMPLE-1", "address", "192.0.2.11")
	put(t, sc, ds, "aaa_server_groups", "device", "rt-a03", "protocol", "tacacs", "name", "TAC-SAMPLE", "servers", "TAC-SAMPLE-1")
	put(t, sc, ds, "aaa_methods", "device", "rt-a03", "kind", "authentication", "service", "login", "list", "LIST-SAMPLE", "methods", "group:TAC-SAMPLE,local")
	put(t, sc, ds, "remote_access", "device", "rt-a03", "protocols", "ssh", "auth", "aaa", "auth_list", "LIST-SAMPLE")
	// V-300: a group that is not there; a server that is not there; a
	// console list without its logins.
	put(t, sc, ds, "devices", "hostname", "rt-a04", "vendor", "cisco_ios", "aaa", "true", "console_auth_list", "LIST-SAMPLE-NONE")
	put(t, sc, ds, "aaa_methods", "device", "rt-a04", "kind", "authentication", "service", "login", "list", "default", "methods", "group:TAC-NONE")
	put(t, sc, ds, "aaa_server_groups", "device", "rt-a04", "protocol", "radius", "name", "RAD-SAMPLE", "servers", "RAD-NONE")
	// V-301: methods without AAA; a record on authorization; commands
	// without a level; a rate limit's exception alone; a list without aaa.
	put(t, sc, ds, "devices", "hostname", "rt-a05", "vendor", "cisco_ios", "log_rate_limit_except", "errors")
	put(t, sc, ds, "aaa_methods", "device", "rt-a05", "kind", "authorization", "service", "commands", "list", "default", "methods", "local", "record", "start_stop")
	put(t, sc, ds, "remote_access", "device", "rt-a05", "protocols", "ssh", "auth", "local", "auth_list", "LIST-SAMPLE")

	fs, tally := run(sc, ds, nil)
	same(t, told(fs, "V-30"), []string{
		"V-300 rt-a04 methods",
		"V-300 rt-a04 servers",
		"V-300 rt-a04 console_auth_list",
		"V-300 rt-a05 auth_list",
		"V-301 rt-a05 log_rate_limit_except",
		"V-301 rt-a05 kind",
		"V-301 rt-a05 record",
		"V-301 rt-a05 level",
		"V-301 rt-a05 auth_list",
	})
	for _, id := range []string{"V-300", "V-301"} {
		if !tally.Ran(id) {
			t.Errorf("%s did not run", id)
		}
	}
}
