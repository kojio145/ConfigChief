package check_test

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/model"
)

// The fixes of the review of 2026-12-01 (spec 14.30, appendix C).

// only gives the findings of one check.
func only(fs []check.Finding, rule string) []check.Finding {
	var out []check.Finding
	for _, f := range fs {
		if f.RuleID == rule {
			out = append(out, f)
		}
	}
	return out
}

// text is everything a finding shows: its message and its evidence.
func text(f check.Finding) string {
	s := f.Message
	for _, e := range f.Evidence {
		s += "\n" + e.Name + "=" + e.Value
	}
	return s
}

func TestSavedSecret(t *testing.T) {
	for v, want := range map[string]bool{
		"7 dummy7sample4C5D":      true,
		"secret dummySample==":    true,
		"cipher $c$3$dummySample": true,
		"dummy-plain-key":         false,
		"dummy plain pass phrase": false, // more than one space: a plain phrase
		"Dummy phrase":            false, // a kind is small letters or digits
		" 7 dummy":                false,
		"7  dummy":                false,
		"":                        false,
	} {
		if got := check.SavedSecret(v); got != want {
			t.Errorf("SavedSecret(%q) = %v, want %v", v, got, want)
		}
	}
}

// X-404: an algorithm without an SPI or a key is compared as it is (it used
// to panic), and the key is never in what the finding shows.
func TestOSPFv3AuthEmptyCells(t *testing.T) {
	sc := defs(t)
	ds := pair6(t, sc)
	put(t, sc, ds, "ospfv3_processes", "device", "rt-a01", "process_id", "1", "router_id", "192.0.2.1")
	put(t, sc, ds, "ospfv3_processes", "device", "rt-a02", "process_id", "1", "router_id", "192.0.2.2")
	a := put(t, sc, ds, "ospfv3_interfaces", "device", "rt-a01", "process_id", "1", "if_name", "GigabitEthernet0/0", "area", "0", "auth_hash", "sha1")
	b := put(t, sc, ds, "ospfv3_interfaces", "device", "rt-a02", "process_id", "1", "if_name", "GigabitEthernet0/0", "area", "0", "auth_hash", "sha1")
	same(t, told(cross(sc, ds), "X-404", "X-365"), nil)

	// The SPI is empty and the key is there: the key must not be shown as
	// the SPI.
	const key = "dummy0key0sample0never0shown"
	set(a, "auth_key", key)
	fs := only(cross(sc, ds), "X-404")
	if len(fs) != 1 {
		t.Fatalf("X-404: %d findings, want 1", len(fs))
	}
	if strings.Contains(text(fs[0]), key) {
		t.Errorf("the key is in the finding: %s", text(fs[0]))
	}
	// The other key changes the finding: an approval does not stay.
	old := fs[0].Key
	set(a, "auth_key", key+"2")
	if fs = only(cross(sc, ds), "X-404"); len(fs) != 1 || fs[0].Key == old {
		t.Errorf("the key of the finding did not change with the secret")
	}
	// The SPI differs.
	set(a, "auth_key", "")
	set(b, "auth_spi", "256")
	same(t, told(cross(sc, ds), "X-404"), []string{"X-404 rt-a01 auth_hash"})
}

// A secret in the form a device saved is not compared letter by letter: the
// same text is the same secret, another text cannot be told (X-365), and
// nothing is passed in silence.
func TestCrossSavedSecrets(t *testing.T) {
	sc := defs(t)
	const s1, s2 = "7 dummy7sample0A1B", "7 dummy7sample2C3D"
	build := func(a, b string) *model.Dataset {
		ds := pairBase(t, sc)
		for _, d := range []struct{ host, peer, key string }{{"rt-a01", "192.0.2.2", a}, {"rt-a02", "192.0.2.1", b}} {
			put(t, sc, ds, "bgp_processes", "device", d.host, "vrf", "", "asn", "64496")
			put(t, sc, ds, "bgp_neighbors", "device", d.host, "vrf", "", "neighbor", d.peer, "remote_as", "64496", "password", d.key)
			put(t, sc, ds, "ospf_processes", "device", d.host, "process_id", "1")
			put(t, sc, ds, "ospf_interfaces", "device", d.host, "process_id", "1", "if_name", "GigabitEthernet0/0", "area", "0", "auth_type", "md5", "auth_key_id", "1", "auth_key", d.key)
			put(t, sc, ds, "fhrp", "device", d.host, "if_name", "GigabitEthernet0/1", "protocol", "vrrp", "group", "1", "virtual_ip", "198.51.100.1",
				"priority", map[string]string{"rt-a01": "110", "rt-a02": "100"}[d.host], "auth_type", "simple", "auth_key", d.key)
			put(t, sc, ds, "rip_processes", "device", d.host, "family", "ipv4", "version", "2")
			put(t, sc, ds, "rip_interfaces", "device", d.host, "family", "ipv4", "if_name", "GigabitEthernet0/0", "auth_mode", "md5", "auth_key", d.key)
			put(t, sc, ds, "l2tpv3", "device", d.host, "if_name", "GigabitEthernet0/1", "peer_address", map[string]string{"rt-a01": "203.0.113.2", "rt-a02": "203.0.113.1"}[d.host],
				"vc_id", "101", "local_if", "Loopback0", "signaling", "dynamic", "password", d.key)
		}
		return ds
	}
	// The same saved text on both ends: nothing to tell.
	if fs := cross(sc, build(s1, s1)); len(fs) != 0 {
		t.Errorf("the same saved secret: %v", told(fs, "X-"))
	}
	// Two saved texts: every pair is told as not comparable, none as an
	// error. The pairs of a device are one finding (spec 14.31.3).
	fs := cross(sc, build(s1, s2))
	same(t, told(fs, "X-"), []string{
		"X-365 rt-a01 password", // BGP, OSPF, VRRP, RIP from rt-a01 and L2TPv3
		"X-365 rt-a02 auth_key", // RIP, from rt-a02
	})
	if f := only(fs, "X-365")[0]; len(f.Evidence) != 5 || !strings.Contains(f.Message, "5 組") {
		t.Errorf("X-365 of rt-a01: %d pairs in the evidence, want 5: %s", len(f.Evidence), text(f))
	} else {
		for _, what := range []string{"BGP のパスワード", "OSPF の認証の鍵", "グループ 1 の認証の鍵", "RIP の認証の鍵", "L2 延伸のトンネルのパスワード"} {
			if !strings.Contains(text(f), what) {
				t.Errorf("X-365 of rt-a01 does not name %s: %s", what, text(f))
			}
		}
	}
	seen := map[string]bool{}
	for _, f := range fs {
		if seen[f.Key] {
			t.Errorf("two findings with one key: %s %s", f.RuleID, f.Message)
		}
		seen[f.Key] = true
		if strings.Contains(text(f), "dummy7sample") {
			t.Errorf("a secret is in the finding: %s", text(f))
		}
	}
	// Plain secrets that differ are still errors.
	same(t, told(cross(sc, build("dummy-key-one", "dummy-key-two")), "X-"), []string{
		"X-323 rt-a01 password",
		"X-334 rt-a01 auth_key",
		"X-344 rt-a01 auth_key",
		"X-364 rt-a01 auth_key",
		"X-364 rt-a02 auth_key",
		"X-373 rt-a01 password",
	})
	// A plain phrase with spaces is compared, not taken for a saved form.
	same(t, told(cross(sc, build("dummy phrase number one", "dummy phrase number two")), "X-323", "X-365"), []string{"X-323 rt-a01 password"})
}

// BGP over IPv6 and the key of IPsec: the saved form is told as X-365.
func TestCrossSavedSecretsMore(t *testing.T) {
	sc := defs(t)
	ds := pair6(t, sc)
	put(t, sc, ds, "bgp_processes", "device", "rt-a01", "asn", "64496")
	put(t, sc, ds, "bgp_processes", "device", "rt-a02", "asn", "64497")
	put(t, sc, ds, "bgp_ipv6_neighbors", "device", "rt-a01", "neighbor", "2001:db8:0:1::2", "remote_as", "64497", "password", "7 dummy7sample0A1B")
	b := put(t, sc, ds, "bgp_ipv6_neighbors", "device", "rt-a02", "neighbor", "2001:db8:0:1::1", "remote_as", "64496", "password", "7 dummy7sample2C3D")
	same(t, told(cross(sc, ds), "X-399", "X-365"), []string{"X-365 rt-a01 password"})
	set(b, "password", "7 dummy7sample0A1B")
	same(t, told(cross(sc, ds), "X-399", "X-365"), nil)

	ds = vpnBase(t, sc)
	other := append([]string{}, ike...)
	other[3] = "secret dummySampleKey=="
	put(t, sc, ds, "ipsec_tunnels", append([]string{"device", "rt-a01", "name", "CMAP-SAMPLE/10", "style", "policy", "local_if", "GigabitEthernet0/0", "peer_address", "203.0.113.21"}, ike...)...)
	put(t, sc, ds, "ipsec_tunnels", append([]string{"device", "ix-a02", "name", "vpn-sample", "style", "policy", "local_if", "GigaEthernet0.0", "peer_address", "203.0.113.9"}, other...)...)
	put(t, sc, ds, "ipsec_selectors", "device", "rt-a01", "tunnel", "CMAP-SAMPLE/10", "seq", "10", "local_net", "198.51.100.0/24", "remote_net", "192.0.2.0/25")
	put(t, sc, ds, "ipsec_selectors", "device", "ix-a02", "tunnel", "vpn-sample", "seq", "10", "local_net", "192.0.2.0/25", "remote_net", "198.51.100.0/24")
	fs := cross(sc, ds)
	same(t, told(fs, "X-305", "X-365"), []string{"X-365 rt-a01 psk"})
	for _, f := range fs {
		if strings.Contains(text(f), "dummySampleKey") || strings.Contains(text(f), "dummy-psk-sample") {
			t.Errorf("a key is in the finding: %s", text(f))
		}
	}
}

// Three routers on one subnet with three keys: one finding for each two,
// each with its own key, and a key that changes with the secret.
func TestCrossSecretKeysApart(t *testing.T) {
	sc := defs(t)
	ds := pairBase(t, sc)
	put(t, sc, ds, "devices", "hostname", "rt-a03", "vendor", "cisco_ios")
	put(t, sc, ds, "interfaces", "device", "rt-a03", "name", "GigabitEthernet0/1", "kind", "physical", "ipv4", "198.51.100.4/24")
	var rows []*model.Row
	for i, d := range []string{"rt-a01", "rt-a02", "rt-a03"} {
		put(t, sc, ds, "ospf_processes", "device", d, "process_id", "1")
		rows = append(rows, put(t, sc, ds, "ospf_interfaces", "device", d, "process_id", "1", "if_name", "GigabitEthernet0/1", "area", "0",
			"auth_type", "simple", "auth_key", "dummy-ospf-key-"+string(rune('a'+i))))
	}
	fs := only(cross(sc, ds), "X-334")
	if len(fs) != 3 {
		t.Fatalf("X-334: %d findings, want 3", len(fs))
	}
	keys := map[string]bool{}
	for _, f := range fs {
		keys[f.Key] = true
	}
	if len(keys) != 3 {
		t.Errorf("X-334: %d keys for 3 findings (approving one would approve another)", len(keys))
	}
	set(rows[2], "auth_key", "dummy-ospf-key-z")
	for _, f := range only(cross(sc, ds), "X-334") {
		if strings.Contains(text(f), "rt-a03") && keys[f.Key] {
			t.Errorf("the key of the finding stayed although the secret changed: %s", f.Message)
		}
	}
}

// V-227 can say two things of one cell: they are two findings.
func TestDHCPv6DelegationKeysApart(t *testing.T) {
	sc := defs(t)
	ds := pair6(t, sc)
	put(t, sc, ds, "ipv6_interfaces", "device", "rt-a01", "if_name", "GigabitEthernet0/1", "ra", "send", "dhcp_server", "lan-sample", "dhcp_pd_from", "pd-sample")
	fs, _ := run(sc, ds, nil)
	fs = only(fs, "V-227")
	if len(fs) != 2 {
		t.Fatalf("V-227: %d findings, want 2", len(fs))
	}
	if fs[0].Key == fs[1].Key {
		t.Errorf("two findings of V-227 have one key: %q and %q", fs[0].Message, fs[1].Message)
	}
}

// X-307: a side that waits for any peer and names no traffic has nothing to
// mirror.
func TestCrossIPsecAnyWithoutSelectors(t *testing.T) {
	sc := defs(t)
	ds := vpnBase(t, sc)
	put(t, sc, ds, "ipsec_tunnels", append([]string{"device", "rt-a01", "name", "CMAP-SAMPLE/10", "style", "policy", "local_if", "GigabitEthernet0/0", "peer_address", "any"}, ike...)...)
	put(t, sc, ds, "ipsec_tunnels", append([]string{"device", "ix-a02", "name", "vpn-sample", "style", "policy", "local_if", "GigaEthernet0.0", "peer_address", "203.0.113.9"}, ike...)...)
	put(t, sc, ds, "ipsec_selectors", "device", "ix-a02", "tunnel", "vpn-sample", "seq", "10", "local_net", "192.0.2.0/25", "remote_net", "198.51.100.0/24")
	same(t, told(cross(sc, ds), "X-307"), nil)
	// With traffic named on the side of "any", the two are compared again.
	put(t, sc, ds, "ipsec_selectors", "device", "rt-a01", "tunnel", "CMAP-SAMPLE/10", "seq", "10", "local_net", "198.51.100.0/24", "remote_net", "192.0.2.128/25")
	if got := told(cross(sc, ds), "X-307"); len(got) != 1 {
		t.Errorf("X-307 with selectors that do not mirror: %v", got)
	}
}

// V-257: the words in capitals are read; a word that is neither a number
// nor all/none is told, not taken for "no VLAN".
func TestAllowedVLANWords(t *testing.T) {
	sc := defs(t)
	for v, want := range map[string]int{"ALL": 0, "None": 0, "all": 0, "10|20-30": 0, "10,20": 0, "add|10": 1, "10|except": 1, "all|10": 1, "ALL|10": 1,
		"add": 1, "10-x": 1, "any": 1} {
		ds := good(t, sc)
		put(t, sc, ds, "interfaces", "device", "rt-a02", "name", "GigabitEthernet0/3", "enabled", "true", "description", "sample trunk")
		put(t, sc, ds, "switchports", "device", "rt-a02", "if_name", "GigabitEthernet0/3", "mode", "trunk", "allowed_vlans", v)
		fs, _ := run(sc, ds, nil)
		if got := len(only(fs, "V-257")); got != want {
			t.Errorf("allowed VLANs %q: %d findings of V-257, want %d", v, got, want)
		}
	}
}

// BGP between two loopbacks without a source interface on either side: the
// rows are there (not X-322); what is missing is the source (X-324).
func TestCrossBGPLoopbacksWithoutSource(t *testing.T) {
	sc := defs(t)
	ds := pairBase(t, sc)
	put(t, sc, ds, "bgp_processes", "device", "rt-a01", "vrf", "", "asn", "64496")
	put(t, sc, ds, "bgp_processes", "device", "rt-a02", "vrf", "", "asn", "64496")
	put(t, sc, ds, "bgp_neighbors", "device", "rt-a01", "vrf", "", "neighbor", "203.0.113.2", "remote_as", "64496")
	put(t, sc, ds, "bgp_neighbors", "device", "rt-a02", "vrf", "", "neighbor", "203.0.113.1", "remote_as", "64496")
	fs := cross(sc, ds)
	same(t, told(fs, "X-32"), []string{"X-324 rt-a01 update_source", "X-324 rt-a02 update_source"})
	for _, f := range only(fs, "X-324") {
		if !strings.Contains(f.Message, "送信元 IF の指定がありません") {
			t.Errorf("X-324: %s", f.Message)
		}
	}
	// A row that points at the link is no pair of a row that points at a
	// loopback.
	ds = pairBase(t, sc)
	put(t, sc, ds, "bgp_processes", "device", "rt-a01", "vrf", "", "asn", "64496")
	put(t, sc, ds, "bgp_processes", "device", "rt-a02", "vrf", "", "asn", "64496")
	put(t, sc, ds, "bgp_neighbors", "device", "rt-a01", "vrf", "", "neighbor", "203.0.113.2", "remote_as", "64496")
	put(t, sc, ds, "bgp_neighbors", "device", "rt-a02", "vrf", "", "neighbor", "192.0.2.1", "remote_as", "64496")
	same(t, told(cross(sc, ds), "X-322"), []string{"X-322 rt-a01 neighbor", "X-322 rt-a02 neighbor"})
}

// X-351 looks at every address of an interface, not at the first only.
func TestCrossSubnetsSecondary(t *testing.T) {
	sc := defs(t)
	ds := pairBase(t, sc)
	put(t, sc, ds, "interfaces", "device", "rt-a01", "name", "GigabitEthernet0/2", "kind", "physical", "ipv4", "198.18.0.1/24", "ipv4_secondary", "198.18.4.1/24")
	put(t, sc, ds, "interfaces", "device", "rt-a02", "name", "GigabitEthernet0/2", "kind", "physical", "ipv4", "198.18.0.2/24", "ipv4_secondary", "198.18.4.2/25")
	same(t, told(cross(sc, ds), "X-351"), []string{"X-351 rt-a01 ipv4"})
}

// The two ends of a cable are compared also when the end that comes first
// wrote the device of the other end only.
func TestCrossL2OneSideNamesDeviceOnly(t *testing.T) {
	sc := defs(t)
	ds, _ := l2Base(t, sc)
	put(t, sc, ds, "interfaces", "device", "sw-a01", "name", "GigabitEthernet1/0/1", "kind", "physical", "peer_device", "sw-a02", "speed", "1000")
	put(t, sc, ds, "interfaces", "device", "sw-a02", "name", "GigabitEthernet1/0/1", "kind", "physical", "peer_device", "sw-a01", "peer_if", "GigabitEthernet1/0/1", "speed", "100")
	same(t, told(cross(sc, ds), "X-387"), []string{"X-387 sw-a02 speed"})
}

// The words of the findings (spec 14.30.6, review 4-D).
func TestFindingWords(t *testing.T) {
	sc := defs(t)
	ds := good(t, sc)
	// V-101: an empty required cell. V-201: an overlap. V-106: a name close
	// to one that is there, and one that differs in a digit only.
	put(t, sc, ds, "interfaces", "device", "rt-a01", "name", "GigabitEthernet0/2", "enabled", "true", "description", "sample overlap", "ipv4", "198.51.100.129/25")
	put(t, sc, ds, "ntp_servers", "device", "rt-a01", "server", "192.0.2.124", "source_if", "loopback0")
	put(t, sc, ds, "ntp_servers", "device", "rt-a01", "server", "192.0.2.125", "source_if", "GigabitEtherent0/1")
	put(t, sc, ds, "ntp_servers", "device", "rt-a01", "server", "192.0.2.126", "source_if", "GigabitEthernet0/9")
	put(t, sc, ds, "bgp_neighbors", "device", "rt-a02", "vrf", "", "neighbor", "192.0.2.1")
	fs, _ := run(sc, ds, nil)
	var all []string
	for _, f := range fs {
		all = append(all, f.RuleID+" "+f.Message)
	}
	msgs := strings.Join(all, "\n")
	for _, want := range []string{
		"アドレス 198.51.100.129/25 が、GigabitEthernet0/1 のサブネットと重なっています",
		"「Loopback0」ではありませんか",
		"「GigabitEthernet0/1」ではありませんか",
		"が空です（必須）",
	} {
		if !strings.Contains(msgs, want) {
			t.Errorf("no finding says %q in:\n%s", want, msgs)
		}
	}
	for _, f := range only(fs, "V-106") {
		if strings.Contains(f.Message, "GigabitEthernet0/9") && strings.Contains(f.Message, "ではありませんか") {
			t.Errorf("another port is offered as a slip: %s", f.Message)
		}
	}
	for _, bad := range []string{"は必須です", "（不一致）"} {
		if strings.Contains(msgs, bad) {
			t.Errorf("a finding still says %q", bad)
		}
	}
}

// V-109 lists the packs that were loaded; the tool itself names no vendor.
func TestUnknownVendorListsPacks(t *testing.T) {
	sc := defs(t)
	ds := good(t, sc)
	put(t, sc, ds, "devices", "hostname", "rt-a03", "vendor", "sample_os")
	in := check.Input{Schema: sc, Data: ds, HasPack: func(id string) bool { return id == "cisco_ios" }, PackIDs: []string{"pack_a", "pack_b"}}
	fs := only(check.Values(in, check.NewTally()), "V-109")
	if len(fs) != 1 || !strings.Contains(fs[0].Message, "pack_a・pack_b") {
		t.Errorf("V-109: %v", fs)
	}
}

// The texts of the tool name no vendor, and a fix is short (spec 14.30.6,
// 14.30.7).
func TestRuleTextsNameNoVendor(t *testing.T) {
	vendor := regexp.MustCompile(`(?i)cisco|nec|catalyst|\bix\b|\bqx\b|juniper|yamaha`)
	for _, r := range check.AllRules() {
		if n := utf8.RuneCountInString(r.Fix); n > 150 {
			t.Errorf("%s: the fix has %d letters (150 at most): %s", r.ID, n, r.Fix)
		}
		for _, s := range []string{r.Title, r.Fix} {
			if m := vendor.FindString(s); m != "" {
				t.Errorf("%s names a vendor (%s): %s", r.ID, m, s)
			}
		}
		if strings.Contains(r.Fix, "全部") || strings.Contains(r.Fix, "構いません") {
			t.Errorf("%s: words of the fix (すべて, かまいません): %s", r.ID, r.Fix)
		}
	}
}

func TestKindTitles(t *testing.T) {
	for k, want := range map[string]string{"L": "検証機のログ", "R": "投入後の確認"} {
		if got := check.KindTitle(k); got != want {
			t.Errorf("KindTitle(%s) = %s, want %s", k, got, want)
		}
	}
}
