package check_test

import (
	"testing"

	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/model"
)

// V-293 to V-295 and X-408 to X-410: EIGRP (appendix A 3.28).
func TestEIGRP(t *testing.T) {
	sc := defs(t)
	ds := good(t, sc)
	// Two routers on the link of the sample pair, one AS, the same key:
	// nothing to tell.
	pa := put(t, sc, ds, "eigrp_processes", "device", "rt-a01", "family", "ipv4", "as_number", "64496")
	put(t, sc, ds, "eigrp_processes", "device", "rt-a02", "family", "ipv4", "as_number", "64496", "passive_default", "true")
	a := put(t, sc, ds, "eigrp_interfaces", "device", "rt-a01", "family", "ipv4", "if_name", "GigabitEthernet0/0", "auth_mode", "md5", "auth_key", "example-eigrp-key", "hello", "5", "hold", "15")
	b := put(t, sc, ds, "eigrp_interfaces", "device", "rt-a02", "family", "ipv4", "if_name", "GigabitEthernet0/0", "auth_mode", "md5", "auth_key", "example-eigrp-key", "passive", "false")
	put(t, sc, ds, "eigrp_redistribute", "device", "rt-a01", "family", "ipv4", "source", "static",
		"metric_bandwidth", "10000", "metric_delay", "100", "metric_reliability", "255", "metric_load", "1", "metric_mtu", "1500")
	both := func() []check.Finding {
		fs, _ := run(sc, ds, nil)
		return append(fs, cross(sc, ds)...)
	}
	ids := []string{"V-293", "V-294", "V-295", "X-408", "X-409", "X-410"}
	fs, tally := run(sc, ds, nil)
	xt := check.NewTally()
	fs = append(fs, check.Cross(check.Input{Schema: sc, Data: ds}, xt)...)
	same(t, told(fs, ids...), nil)
	for _, id := range ids {
		if (id[0] == 'V' && !tally.Ran(id)) || (id[0] == 'X' && !xt.Ran(id)) {
			t.Errorf("%s did not run", id)
		}
	}

	// X-408: another AS on one side. X-409: another key. X-410: the far
	// side passive by default.
	set(pa, "as_number", "64497")
	set(b, "auth_key", "example-other-key")
	set(b, "passive", "")
	fs = both()
	same(t, told(fs, "X-408", "X-409", "X-410"), []string{
		"X-408 rt-a01 if_name", "X-409 rt-a01 auth_key", "X-410 rt-a02 passive",
		"X-408 rt-a02 if_name", "X-409 rt-a02 auth_key",
	})

	// X-409: a key on one side only, then other key numbers.
	set(pa, "as_number", "64496")
	set(b, "passive", "false")
	set(b, "auth_key", "")
	set(b, "auth_mode", "")
	fs = both()
	same(t, told(fs, "X-408", "X-409", "X-410"), []string{"X-409 rt-a01 auth_key", "X-409 rt-a02 auth_key"})
	set(b, "auth_key", "example-eigrp-key")
	set(b, "auth_mode", "md5")
	set(b, "auth_key_id", "2")
	fs = both()
	same(t, told(fs, "X-408", "X-409", "X-410"), []string{"X-409 rt-a01 auth_key_id", "X-409 rt-a02 auth_key_id"})
	set(b, "auth_key_id", "")

	// V-295: the hold time is not longer than the hello.
	set(a, "hold", "5")
	fs = both()
	same(t, told(fs, "V-295"), []string{"V-295 rt-a01 hold"})
	set(a, "hold", "15")

	// V-293: rows without their EIGRP (no IPv6 one, another VRF). V-294: a
	// key without a mode, half a metric, one distance, a stub that sends
	// nothing and something, a column of IPv4 on IPv6, a number of a source
	// that has none, the AS number of itself as the source.
	put(t, sc, ds, "eigrp_interfaces", "device", "rt-a01", "family", "ipv6", "if_name", "GigabitEthernet0/0", "filter_in_acl", "10")
	put(t, sc, ds, "eigrp_redistribute", "device", "rt-a02", "family", "ipv4", "vrf", "VRF-SAMPLE", "source", "connected")
	put(t, sc, ds, "eigrp_interfaces", "device", "rt-a01", "family", "ipv4", "if_name", "GigabitEthernet0/1", "auth_key", "example-eigrp-key")
	put(t, sc, ds, "eigrp_redistribute", "device", "rt-a01", "family", "ipv4", "source", "ospf", "process_id", "1", "metric_bandwidth", "10000")
	put(t, sc, ds, "eigrp_redistribute", "device", "rt-a01", "family", "ipv4", "source", "connected", "process_id", "1")
	put(t, sc, ds, "eigrp_redistribute", "device", "rt-a01", "family", "ipv4", "source", "eigrp", "process_id", "64496")
	set(pa, "distance_internal", "80")
	pa.Append("stub", "receive_only", model.Origin{})
	pa.Append("stub", "connected", model.Origin{})
	put(t, sc, ds, "eigrp_processes", "device", "rt-a02", "family", "ipv6", "as_number", "64496", "auto_summary", "true")
	fs = both()
	same(t, told(fs, "V-293", "V-294", "V-295"), []string{
		"V-294 rt-a01 distance_external", "V-294 rt-a01 stub",
		"V-294 rt-a02 auto_summary",
		"V-293 rt-a01 family", "V-294 rt-a01 filter_in_acl",
		"V-294 rt-a01 auth_mode",
		"V-294 rt-a01 metric_delay",
		"V-294 rt-a01 process_id",
		"V-294 rt-a01 process_id",
		"V-293 rt-a02 family",
	})
}
