package fill

import (
	"strconv"
	"strings"
	"testing"
)

func mustSample(t *testing.T, text string, src *Sources) *Bound {
	t.Helper()
	tp, err := ParseSample("s", text)
	if err != nil {
		t.Fatal(err)
	}
	b, errs := Bind(tp, src)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	return b
}

func items(its []Item) string {
	var out []string
	for _, it := range its {
		s := strings.Join(append(append([]string{}, it.Path...), it.Text), " > ")
		if it.Line > 0 {
			s += " @" + strconv.Itoa(it.Line)
		}
		out = append(out, s)
	}
	return strings.Join(out, "\n")
}

func TestSampleParse(t *testing.T) {
	// In a sample, {{*}} and {{**}} are read, spaces inside the braces or
	// not, and kept in one form.
	b := mustSample(t, "hostname {{ * }}\ninterface {{*}}\n description {{ ** }}\n", &Sources{})
	o, err := b.Fill("rt-a01")
	if err != nil {
		t.Fatal(err)
	}
	if got := o.Text(false); got != "hostname {{*}}\ninterface {{*}}\n description {{**}}\n" {
		t.Fatalf("got\n%s", got)
	}
	for i, l := range o.Lines {
		if !l.Wild {
			t.Errorf("line %d is not marked", i+1)
		}
	}
	// A sample needs no name: its file name tells its devices.
	if b.Lists != nil || b.UsesBook {
		t.Fatalf("names: %+v", b)
	}
	for _, c := range []struct{ text, want string }{
		{"description {{**}} x\n", "1 行目: {{**}} は行の残り全部に当たります"},
		{"a {{**}} {{*}}\n", "{{**}} は行の残り全部"},
		{"a {{***}}\n", "読めません"},
		{"ip address {{wan_ip}\n", "読めません"},
	} {
		if _, err := ParseSample("s", c.text); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: %v", c.text, err)
		}
	}
	// A template of fill/ that holds them is wrong as before.
	for _, text := range []string{"hostname {{*}}\n", "description {{**}}\n"} {
		_, err := Parse("t", text)
		if err == nil || !strings.Contains(err.Error(), "見本コンフィグ（samples/）でだけ書けます") {
			t.Errorf("%q: %v", text, err)
		}
	}
	// A template needs a name as before; a sample with {{x.y}} and no book
	// is wrong.
	tp, _ := ParseSample("s", "hostname {{devices.hostname}}\n")
	if _, errs := Bind(tp, &Sources{}); len(errs) != 1 || !strings.Contains(errs[0].Error(), "パラメータブックがありません") {
		t.Errorf("no book: %v", errs)
	}
}

func TestMatchSampleCisco(t *testing.T) {
	p := loadPack(t, "cisco_ios")
	b := mustSample(t, `hostname {{*}}
{{! the WAN side}}
interface GigabitEthernet0/0
 description {{**}}
 ip address {{wan_ip}}
 no ip proxy-arp
interface {{*}}
 no ip redirects
{{#if desc}}
banner motd ^C
{{desc}}
^C
{{/if}}
{{#sync}}
ip access-list standard MGMT
 permit 198.51.100.0 0.0.0.255
{{/sync}}
{{#sync ip route}}
{{#each routes}}
ip route {{dst}} {{nh}}
{{/each}}
{{/sync}}
ntp server {{*}}
service timestamps log datetime msec
`, &Sources{Lists: []*List{sites(), routes()}})
	o, err := b.Fill("rt-a01")
	if err != nil {
		t.Fatal(err)
	}
	cfg := `hostname rt-a01
!
interface GigabitEthernet0/0
 description to the center
 ip address 192.0.2.1/30
 no ip redirects
!
interface GigabitEthernet0/1
 ip address 198.51.100.1 255.255.255.0
!
interface Loopback0
 ip address 203.0.113.1 255.255.255.255
 no ip redirects
!
banner motd ^C
branch a01
^C
ip access-list standard MGMT
 permit 198.51.100.0 0.0.0.255
 permit 203.0.113.0 0.0.0.255
!
ip route 203.0.113.0 255.255.255.0 192.0.2.2
ip route 0.0.0.0 0.0.0.0 192.0.2.2
ntp server 192.0.2.123
end
`
	d, err := MatchSample(o, cfg, p)
	if err != nil {
		t.Fatal(err)
	}
	// Missing: proxy-arp on the WAN side, the second route, the time
	// stamps. "interface {{*}}" takes Loopback0 (it has "no ip redirects";
	// GigabitEthernet0/0 is taken by its own line first).
	want := "interface GigabitEthernet0/0 > no ip proxy-arp\n" +
		"ip route 203.0.113.128 255.255.255.128 192.0.2.2\n" +
		"service timestamps log datetime msec"
	if got := items(d.Missing); got != want {
		t.Errorf("missing:\n%s", got)
	}
	// Extra: the line of the list of MGMT, and the route that is not in the
	// sample (in {{#sync ip route}}); "end" and the other lines outside the
	// marks are not.
	want = "ip access-list standard MGMT > permit 203.0.113.0 0.0.0.255 @20\n" +
		"ip route 0.0.0.0 0.0.0.0 192.0.2.2 @23"
	if got := items(d.Extra); got != want {
		t.Errorf("extra:\n%s", got)
	}
	// rt-a02 has no description: no banner in its sample. The parent with a
	// wild place is missing with the lines below it, when no line matches.
	o, err = b.Fill("rt-a02")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(o.Text(false), "banner") {
		t.Fatalf("rt-a02:\n%s", o.Text(false))
	}
	d, err = MatchSample(o, "hostname rt-a02\ninterface GigabitEthernet0/0\n description x\n ip address 192.0.2.5/30\n no ip proxy-arp\nip access-list standard MGMT\n permit 198.51.100.0 0.0.0.255\nip route 203.0.113.0 255.255.255.0 192.0.2.6\nntp server 192.0.2.123\nservice timestamps log datetime msec\n", p)
	if err != nil {
		t.Fatal(err)
	}
	if got := items(d.Missing); got != "interface {{*}}\ninterface {{*}} > no ip redirects" {
		t.Errorf("rt-a02 missing:\n%s", got)
	}
	if len(d.Extra) != 0 {
		t.Errorf("rt-a02 extra:\n%s", items(d.Extra))
	}
	// A wild place takes one word: "hostname {{*}}" does not match two.
	d, _ = MatchSample(o, "hostname rt a02\n", p)
	if !strings.HasPrefix(items(d.Missing), "hostname {{*}}\n") {
		t.Errorf("two words:\n%s", items(d.Missing))
	}
	// {{**}} takes one character or more.
	b2 := mustSample(t, "interface GigabitEthernet0/0\n description {{**}}\n", &Sources{})
	o2, _ := b2.Fill("rt-a01")
	d, _ = MatchSample(o2, "interface GigabitEthernet0/0\n description\n", p)
	if items(d.Missing) != "interface GigabitEthernet0/0 > description {{**}}" {
		t.Errorf("empty rest:\n%s", items(d.Missing))
	}
	d, _ = MatchSample(o2, "interface GigabitEthernet0/0\n description   two  words here\n", p)
	if len(d.Missing) != 0 {
		t.Errorf("rest:\n%s", items(d.Missing))
	}
}

func TestMatchSampleWildParentBestBlock(t *testing.T) {
	p := loadPack(t, "cisco_ios")
	// Two blocks with wild parents: each takes the block that misses the
	// fewest lines, and no block is taken twice.
	b := mustSample(t, "interface {{*}}\n switchport mode access\n spanning-tree portfast\ninterface {{*}}\n switchport mode trunk\n{{#sync}}\nline vty 0 4\n transport input ssh\n{{/sync}}\n", &Sources{})
	o, _ := b.Fill("sw-a01")
	cfg := "interface GigabitEthernet1/0/1\n switchport mode trunk\n switchport trunk allowed vlan 10,20\ninterface GigabitEthernet1/0/2\n switchport mode access\n spanning-tree portfast\nline vty 0 4\n transport input ssh telnet\n exec-timeout 5 0\n"
	d, err := MatchSample(o, cfg, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Missing) != 1 || items(d.Missing) != "line vty 0 4 > transport input ssh" {
		t.Errorf("missing:\n%s", items(d.Missing))
	}
	if got := items(d.Extra); got != "line vty 0 4 > transport input ssh telnet @8\nline vty 0 4 > exec-timeout 5 0 @9" {
		t.Errorf("extra:\n%s", got)
	}
}

func TestMatchSampleIX(t *testing.T) {
	p := loadPack(t, "nec_ix")
	b := mustSample(t, `hostname {{*}}
ip route default {{*}}
{{#sync}}
interface GigaEthernet0.0
  ip address {{wan_ip}}
  no shutdown
{{/sync}}
ip access-list {{*}} permit ip src {{**}}
`, &Sources{Lists: []*List{sites()}})
	o, err := b.Fill("rt-a01")
	if err != nil {
		t.Fatal(err)
	}
	cfg := `! a comment
hostname ix-a01
ip route default GigaEthernet0.1
!
interface GigaEthernet0.0
  ip address 192.0.2.1/30
  ip mtu 1454
  no shutdown
!
ip access-list acl-in permit ip src 198.51.100.0/24 dest any
`
	d, err := MatchSample(o, cfg, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Missing) != 0 {
		t.Errorf("missing:\n%s", items(d.Missing))
	}
	if got := items(d.Extra); got != "interface GigaEthernet0.0 > ip mtu 1454 @7" {
		t.Errorf("extra:\n%s", got)
	}
	// rt-a03 has no WAN address: the sample is not for it.
	if _, err := b.Fill("rt-a03"); err == nil || !strings.Contains(err.Error(), "「wan_ip」の値が空です") {
		t.Errorf("rt-a03: %v", err)
	}
}

func TestMatchSampleQX(t *testing.T) {
	p := loadPack(t, "nec_qx")
	b := mustSample(t, `#
 sysname {{*}}
#
{{#each interfaces}}
interface {{name}}
 description {{**}}
 port access vlan {{*}}
#
{{/each}}
{{#sync}}
local-user {{*}} class manage
 service-type ssh
#
{{/sync}}
`, &Sources{Book: book()})
	o, err := b.Fill("rt-a01")
	if err != nil {
		t.Fatal(err)
	}
	cfg := `#
 version 7.1.070, Release 1201
#
 sysname sw-q01
#
interface GigabitEthernet0/0
 description uplink
 port access vlan 10
#
interface GigabitEthernet0/1
 port access vlan 20
#
local-user admin class manage
 service-type ssh telnet
#
`
	d, err := MatchSample(o, cfg, p)
	if err != nil {
		t.Fatal(err)
	}
	want := "interface GigabitEthernet0/1 > description {{**}}\n" +
		"local-user {{*}} class manage > service-type ssh"
	if got := items(d.Missing); got != want {
		t.Errorf("missing:\n%s", got)
	}
	if got := items(d.Extra); got != "local-user admin class manage > service-type ssh telnet @14" {
		t.Errorf("extra:\n%s", got)
	}
	// rt-a02 is in the book with no interfaces; rt-a03 is not in the book.
	if _, err := b.Fill("rt-a03"); err == nil || !strings.Contains(err.Error(), "パラメータブックにこの機器がありません") {
		t.Errorf("rt-a03: %v", err)
	}
}
