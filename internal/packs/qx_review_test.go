package packs

import (
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/importer"
	"github.com/kojio145/configchief/internal/model"
	"github.com/kojio145/configchief/internal/pack"
	"github.com/kojio145/configchief/internal/render"
	"github.com/kojio145/configchief/internal/schema"
	"github.com/kojio145/configchief/internal/schemas"
)

func qxPack(t *testing.T) (*pack.Pack, *schema.Set) {
	t.Helper()
	sc, err := schemas.Load()
	if err != nil {
		t.Fatal(err)
	}
	fsys, err := FS("nec_qx")
	if err != nil {
		t.Fatal(err)
	}
	p, err := pack.Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	return p, sc
}

func qxImport(t *testing.T, text string) *importer.Result {
	t.Helper()
	p, sc := qxPack(t)
	res, err := importer.Import(p, sc, "sample.txt", text)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// unknownLines returns the trimmed texts of the lines that stayed unknown.
func unknownLines(res *importer.Result) map[string]string {
	out := map[string]string{}
	for _, l := range res.Lines {
		if l.State == importer.Unknown {
			out[strings.TrimSpace(l.Text)] = l.Reason
		}
	}
	return out
}

func rowsOf(res *importer.Result, table string) []*model.Row {
	if t := res.Data.Tables[table]; t != nil {
		return t.Rows
	}
	return nil
}

// A packet filter of a QX-type switch passes what no rule matches, so the
// import says that in full with a rule behind the last one. A list that a
// traffic class, policy-based routing or a routing policy names as well must
// not get that rule (they would match everything): its "packet-filter" line
// is kept as it is under the interface (platform_lines; spec 14.44.3) and
// the list stays as it is. Made-up values.
func TestQXFilterListAlsoUsedElsewhere(t *testing.T) {
	res := qxImport(t, `#
 version 7.1.070, Release 1201
#
 sysname sw-q21
#
traffic classifier c-web operator and
 if-match acl 3000
#
traffic behavior b-web
 remark dscp af21
#
qos policy p-in
 classifier c-web behavior b-web
#
acl basic 2001
 rule 0 permit source 198.51.100.0 0.0.0.255
#
acl advanced 3000
 rule 0 permit tcp destination-port eq www
#
acl advanced 3001
 rule 0 permit ip source 192.0.2.0 0.0.0.255
#
acl advanced 3002
 rule 0 deny ip source 203.0.113.0 0.0.0.255
#
policy-based-route pb-a permit node 10
 if-match acl 3001
 apply next-hop 203.0.113.1
#
route-policy rp-a permit node 10
 if-match ip address acl 2001
#
interface Vlan-interface10
 ip address 192.0.2.1 255.255.255.0
 packet-filter 3000 inbound
 packet-filter 3001 outbound
 ip policy-based-route pb-a
 qos apply policy p-in inbound
#
interface Vlan-interface20
 ip address 198.51.100.1 255.255.255.0
 packet-filter 3002 inbound
 packet-filter 2001 outbound
#
return
`)
	count := map[string]int{}
	for _, r := range rowsOf(res, "acl_entries") {
		count[r.Get("acl")]++
	}
	for acl, want := range map[string]int{"2001": 1, "3000": 1, "3001": 1, "3002": 2} {
		if count[acl] != want {
			t.Errorf("list %s has %d entries, want %d", acl, count[acl], want)
		}
	}
	if unknown := unknownLines(res); len(unknown) != 0 {
		t.Errorf("unknown lines: %v", unknown)
	}
	kept := map[string]string{}
	for _, r := range rowsOf(res, "platform_lines") {
		kept[r.Get("line")] = r.Get("if_name")
	}
	for line, ifn := range map[string]string{"packet-filter 3000 inbound": "Vlan-interface10", "packet-filter 3001 outbound": "Vlan-interface10", "packet-filter 2001 outbound": "Vlan-interface20"} {
		if kept[line] != ifn {
			t.Errorf("%q is not kept as a line of %s; the list is used for something else too (platform_lines %v)", line, ifn, kept)
		}
	}
	if _, ok := kept["packet-filter 3002 inbound"]; ok {
		t.Error("the filter of a list nothing else names was kept as a line")
	}
	for _, r := range rowsOf(res, "interfaces") {
		switch r.Get("name") {
		case "Vlan-interface10":
			if r.Get("acl_in") != "" || r.Get("acl_out") != "" {
				t.Errorf("Vlan-interface10 got filters %q / %q", r.Get("acl_in"), r.Get("acl_out"))
			}
		case "Vlan-interface20":
			if r.Get("acl_in") != "3002" || r.Get("acl_out") != "" {
				t.Errorf("Vlan-interface20 has filters %q / %q", r.Get("acl_in"), r.Get("acl_out"))
			}
		}
	}
}

// A routing policy and a policy for packets may have the same name on the
// device; the table has one name for both. The second one stays unknown
// with its lines, and the first one keeps only its own values.
func TestQXPolicyKindsWithOneName(t *testing.T) {
	res := qxImport(t, `#
 sysname sw-q22
#
acl advanced 3001
 rule 0 permit ip source 192.0.2.0 0.0.0.255
#
policy-based-route same-a permit node 10
 if-match acl 3001
 apply next-hop 203.0.113.1
#
route-policy same-a permit node 10
 apply cost 20
#
route-policy other-a permit node 10
 apply cost 30
#
return
`)
	unknown := unknownLines(res)
	reason, ok := unknown["route-policy same-a permit node 10"]
	if !ok {
		t.Fatal("the routing policy with the name of a policy for packets was taken in")
	}
	if !strings.Contains(reason, "policy-based-route same-a") {
		t.Errorf("reason = %q", reason)
	}
	if _, ok := unknown["apply cost 20"]; !ok {
		t.Error("the line below the refused policy was taken in")
	}
	if len(unknown) != 2 {
		t.Errorf("unknown lines: %v", unknown)
	}
	got := map[string]string{}
	for _, r := range rowsOf(res, "route_policies") {
		got[r.Get("name")] = r.Get("set_metric") + "/" + r.Get("set_next_hop")
	}
	if len(got) != 2 || got["same-a"] != "/203.0.113.1" || got["other-a"] != "30/" {
		t.Errorf("route_policies = %v", got)
	}
}

// Community lists by their number: 1 to 99 is a basic list, 100 to 199 an
// advanced one whose value is a regular expression, also when it looks like
// a community. An advanced list with a name is read whatever its expression.
func TestQXCommunityListNumbers(t *testing.T) {
	res := qxImport(t, `#
 sysname sw-q23
#
 ip community-list 1 permit 64496:1 no-export
 ip community-list 100 permit 64496:1
 ip community-list advanced cl-a permit 64496:2
 ip community-list basic cl-b permit 64496:3
 ip community-list 200 permit 64496:4
#
return
`)
	got := map[string]string{}
	for _, r := range rowsOf(res, "community_lists") {
		got[r.Get("name")] = r.Get("type") + " " + r.Get("communities") + " " + r.Get("regex")
	}
	want := map[string]string{
		"1":    "standard 64496:1,no-export ",
		"100":  "expanded  64496:1",
		"cl-a": "expanded  64496:2",
		"cl-b": "standard 64496:3 ",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("list %s = %q, want %q", k, got[k], v)
		}
	}
	// A number out of both ranges is no community list of the table: the
	// line is kept as it is in platform_lines (spec 14.44.3).
	if unknown := unknownLines(res); len(unknown) != 0 {
		t.Errorf("unknown lines: %v", unknown)
	}
	kept := false
	for _, r := range rowsOf(res, "platform_lines") {
		kept = kept || r.Get("line") == "ip community-list 200 permit 64496:4"
	}
	if !kept {
		t.Errorf("platform_lines = %v", rowsOf(res, "platform_lines"))
	}
}

// Route targets without a word go both ways.
func TestQXRouteTargetWithoutWord(t *testing.T) {
	res := qxImport(t, `#
 sysname sw-q24
#
ip vpn-instance vpn-a
 route-distinguisher 64496:1
 vpn-target 64496:1 64496:2
 vpn-target 64496:3 import-extcommunity
 vpn-target 64496:4 export-extcommunity
#
return
`)
	rows := rowsOf(res, "vrfs")
	if len(rows) != 1 {
		t.Fatalf("%d rows", len(rows))
	}
	if got := rows[0].Get("rt_import"); got != "64496:1,64496:2,64496:3" {
		t.Errorf("rt_import = %q", got)
	}
	if got := rows[0].Get("rt_export"); got != "64496:4,64496:1,64496:2" {
		t.Errorf("rt_export = %q", got)
	}
	if u := unknownLines(res); len(u) != 0 {
		t.Errorf("unknown lines: %v", u)
	}
}

// The generation before Version 7 has no IPv4 unicast address family: a
// peer with its AS number exchanges routes, and only "ignore" switches it
// off. In Version 7 a peer without "enable" in the address family is off.
func TestQXBGPPeerOfTheOldGeneration(t *testing.T) {
	body := `#
 sysname sw-q25
#
bgp 64496
 peer 192.0.2.2 as-number 64497
 peer 192.0.2.3 as-number 64498
 peer 192.0.2.3 ignore
#
return
`
	for _, c := range []struct {
		version string
		want    map[string]string
	}{
		{"#\n version 5.1.1\n", map[string]string{"192.0.2.2": "", "192.0.2.3": "false"}},
		{"#\n version 7.1.070, Release 1201\n", map[string]string{"192.0.2.2": "false", "192.0.2.3": "false"}},
	} {
		res := qxImport(t, c.version+body)
		for _, r := range rowsOf(res, "bgp_neighbors") {
			if got := r.Get("enabled"); got != c.want[r.Get("neighbor")] {
				t.Errorf("%s: peer %s enabled = %q, want %q", strings.TrimSpace(c.version), r.Get("neighbor"), got, c.want[r.Get("neighbor")])
			}
		}
		if u := unknownLines(res); len(u) != 0 {
			t.Errorf("%s: unknown lines: %v", strings.TrimSpace(c.version), u)
		}
	}
}

// qxRender imports a text with the Cisco pack and writes it with the QX
// pack: what the templates and adapt.yaml do with data of another vendor.
func qxRenderFromCisco(t *testing.T, text string) (string, []string) {
	t.Helper()
	p, sc := qxPack(t)
	fsys, err := FS("cisco_ios")
	if err != nil {
		t.Fatal(err)
	}
	from, err := pack.Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	res, err := importer.Import(from, sc, "sample.txt", text)
	if err != nil {
		t.Fatal(err)
	}
	r := render.New(p, sc, nil)
	o, findings := r.Render(res.Data, res.Device, map[string]any{"name": "test"})
	var errs []string
	for _, f := range findings {
		if f.Severity == "error" {
			errs = append(errs, f.RuleID+": "+f.Message)
		}
	}
	return o.Text, errs
}

// Writing for a QX-type switch adds a rule that drops the rest to a list
// on an interface. A list that a traffic class names as well must not get
// it (the class takes every rule, permit or deny): the run stops and says
// so. A list only the interface names gets the rule.
func TestQXFilterListSharedWithQoSStops(t *testing.T) {
	head := `hostname sw-c21
!
ip access-list extended al-web
 permit tcp any any eq 80
!
`
	tail := `interface GigabitEthernet1/0/1
 no switchport
 ip address 192.0.2.1 255.255.255.0
 ip access-group al-web in
!
end
`
	text, errs := qxRenderFromCisco(t, head+tail)
	if len(errs) != 0 {
		t.Fatalf("a list only the interface names: %v", errs)
	}
	if !strings.Contains(text, " rule 15 deny ip\n") {
		t.Errorf("no rule that drops the rest:\n%s", text)
	}
	_, errs = qxRenderFromCisco(t, head+`class-map match-all cm-web
 match access-group name al-web
!
policy-map pm-in
 class cm-web
  set dscp af21
!
`+tail)
	found := false
	for _, e := range errs {
		if strings.Contains(e, "ACL al-web") && strings.Contains(e, "QoS") {
			found = true
		}
	}
	if !found {
		t.Errorf("the run did not stop for the shared list: %v", errs)
	}
	// The same for a list that policy-based routing names as well.
	_, errs = qxRenderFromCisco(t, head+`route-map rm-pbr permit 10
 match ip address al-web
 set ip next-hop 203.0.113.1
!
`+strings.Replace(tail, " ip access-group al-web in\n", " ip access-group al-web in\n ip policy route-map rm-pbr\n", 1))
	found = false
	for _, e := range errs {
		if strings.Contains(e, "ACL al-web") && strings.Contains(e, "ポリシールーティング") {
			found = true
		}
	}
	if !found {
		t.Errorf("the run did not stop for the list of the policy-based routing: %v", errs)
	}
}

// A routing policy of a QX-type switch names a list by its number only: a
// list with a name stops the run instead of writing a line the device
// refuses.
func TestQXRoutePolicyNamedList(t *testing.T) {
	_, errs := qxRenderFromCisco(t, `hostname sw-c22
!
ip access-list standard al-routes
 permit 192.0.2.0 0.0.0.255
!
route-map rm-a permit 10
 match ip address al-routes
!
end
`)
	found := false
	for _, e := range errs {
		if strings.Contains(e, "al-routes") && strings.Contains(e, "2000〜3999") {
			found = true
		}
	}
	if !found {
		t.Errorf("no stop for the named list: %v", errs)
	}
}

// The table has one VPN instance for all the name servers. A server in
// another instance than the ones before it (or outside any, after one that
// is inside) is not written back into their instance: it is kept as it is
// in platform_lines (spec 14.44.3).
func TestQXNameServersOfTwoInstances(t *testing.T) {
	for _, c := range []struct {
		lines, servers, vrf, kept string
	}{
		{" dns server 192.0.2.53\n dns server 192.0.2.54 vpn-instance vpn-a\n", "192.0.2.53", "", "dns server 192.0.2.54 vpn-instance vpn-a"},
		{" dns server 192.0.2.54 vpn-instance vpn-a\n dns server 192.0.2.53\n", "192.0.2.54", "vpn-a", "dns server 192.0.2.53"},
		{" dns server 192.0.2.54 vpn-instance vpn-a\n dns server 192.0.2.55 vpn-instance vpn-b\n", "192.0.2.54", "vpn-a", "dns server 192.0.2.55 vpn-instance vpn-b"},
		{" dns server 192.0.2.54 vpn-instance vpn-a\n dns server 192.0.2.55 vpn-instance vpn-a\n", "192.0.2.54,192.0.2.55", "vpn-a", ""},
	} {
		res := qxImport(t, "#\n sysname sw-q26\n#\n"+c.lines+"#\nreturn\n")
		d := rowsOf(res, "devices")[0]
		if d.Get("name_servers") != c.servers || d.Get("name_servers_vrf") != c.vrf {
			t.Errorf("%q: servers %q in %q, want %q in %q", c.lines, d.Get("name_servers"), d.Get("name_servers_vrf"), c.servers, c.vrf)
		}
		if u := unknownLines(res); len(u) != 0 {
			t.Errorf("%q: unknown lines: %v", c.lines, u)
		}
		kept := ""
		for _, r := range rowsOf(res, "platform_lines") {
			kept += r.Get("line")
		}
		if kept != c.kept {
			t.Errorf("%q: platform_lines %q, want %q", c.lines, kept, c.kept)
		}
	}
}
