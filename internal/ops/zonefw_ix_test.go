package ops

import (
	"strings"
	"testing"
)

// zoneFwToIX is a made-up Cisco router with two zones, the traffic from the
// inside inspected, a published server, and ssh to the router from the
// outside (spec 14.34.1, appendix B 12.4.1).
const zoneFwToIX = `hostname rt-z31
!
ip access-list extended ACL-WEB-SRV
 permit tcp any host 198.51.100.10 eq 443
class-map type inspect match-any CM-BASIC
 match protocol tcp
 match protocol udp
 match protocol icmp
class-map type inspect match-all CM-WEB-SRV
 match access-group name ACL-WEB-SRV
class-map type inspect match-any CM-MGMT
 match protocol ssh
policy-map type inspect PM-IN-OUT
 class type inspect CM-BASIC
  inspect
 class class-default
  drop
policy-map type inspect PM-OUT-IN
 class type inspect CM-WEB-SRV
  inspect
 class class-default
  drop log
policy-map type inspect PM-OUT-SELF
 class type inspect CM-MGMT
  pass
 class class-default
  drop
zone security INSIDE
zone security OUTSIDE
zone-pair security ZP-IN-OUT source INSIDE destination OUTSIDE
 service-policy type inspect PM-IN-OUT
zone-pair security ZP-OUT-IN source OUTSIDE destination INSIDE
 service-policy type inspect PM-OUT-IN
zone-pair security ZP-OUT-SELF source OUTSIDE destination self
 service-policy type inspect PM-OUT-SELF
!
interface GigabitEthernet0/0
 ip address 203.0.113.2 255.255.255.252
 zone-member security OUTSIDE
 no shutdown
!
interface GigabitEthernet0/1
 ip address 198.51.100.1 255.255.255.0
 zone-member security INSIDE
 no shutdown
!
ip route 0.0.0.0 0.0.0.0 203.0.113.1
!
end
`

// The router renewed to NEC IX (spec 14.34.1): the zones become the filters
// of the interfaces of one zone and dynamic lists, the replacement is told
// (G-614), nothing stops, and the configuration reads back the same. The
// lines of the firewall are among the lines rewritten by the tool in the
// rewriting report.
func TestZoneFwToIX(t *testing.T) {
	e := newCase(t, map[string]string{"input/old/rt-z31.txt": zoneFwToIX})
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-z31", "新ホスト名", "ix-z31")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-z31", "新メーカー", "nec_ix")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-z31", "新機種", "ix-2ge-8sw")
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	setCell(t, e, "新旧対照表（ポート）", "旧 IF 名", "GigabitEthernet0/0", "新 IF 名", "GigaEthernet0.0")
	setCell(t, e, "新旧対照表（ポート）", "旧 IF 名", "GigabitEthernet0/1", "新 IF 名", "GigaEthernet1.0")
	if _, err := e.MakeBook("old", false, at); err != nil {
		t.Fatal(err)
	}
	o, err := e.Generate(GenOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	told := 0
	for _, f := range o.Items {
		switch f.RuleID {
		case "G-601", "G-602", "G-604", "G-605", "G-607":
			t.Errorf("told: %s %s %s", f.RuleID, f.Ref.Table, f.Message)
		case "G-614":
			if strings.Contains(f.Message, "ゾーンのファイアウォールを、NEC IX の IF ごとのフィルタに置き換えます") {
				told++
			}
		}
	}
	if told != 1 {
		t.Errorf("the replacement is told %d times", told)
	}
	if len(o.Devices) != 1 || o.Devices[0].State != GenWritten {
		t.Fatalf("devices: %+v", o.Devices)
	}
	text := strings.ReplaceAll(read(t, e, o.Devices[0].File), "\r\n", "\n")
	for _, want := range []string{
		"ip access-list zfs1 permit ip src any dest 198.51.100.1/32\n",
		"ip access-list zfa2 permit tcp src any dest any\nip access-list zfa2 permit udp src any dest any\nip access-list zfa2 permit icmp src any dest any\n",
		"ip access-list zfs5 permit tcp src any dest 203.0.113.2/32 dport eq 22\n",
		"ip access-list zfs5 deny ip src any dest 255.255.255.255/32\n",
		"ip access-list dynamic zfi3 access zfa2\nip access-list dynamic zfi4 access ACL-WEB-SRV\n",
		"ip access-list dynamic timer tcp-idle-time 3600\n",
		"interface GigaEthernet0.0\n  ip address 203.0.113.2/30\n  ip filter zfs5 1 in\n  ip filter zf-any 2 in\n",
		"interface GigaEthernet1.0\n  ip address 198.51.100.1/24\n  ip filter zfs1 1 in\n  ip filter zfi3 2 in\n  ip filter zfi4 1 out\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the configuration lacks:\n%s\n---\n%s", want, text)
		}
	}
	for _, not := range []string{"zone", "inspect", "class"} {
		if strings.Contains(text, not) {
			t.Errorf("the configuration has %q:\n%s", not, text)
		}
	}

	rw := e.rewriteOf(o)
	seen := 0
	for _, l := range rw.Lines {
		text := strings.TrimSpace(l.Text)
		switch {
		case strings.HasPrefix(text, "zone"), strings.HasPrefix(text, "class-map type inspect"), strings.HasPrefix(text, "match protocol"),
			strings.HasPrefix(text, "class type inspect"), strings.HasPrefix(text, "service-policy type inspect"):
			seen++
			if l.Kind == RwModel || l.Kind == RwCannot || l.Kind == RwUnread {
				t.Errorf("%q is %s (%s)", text, RewriteWord(l.Kind), l.Reason)
			}
		}
	}
	if seen == 0 {
		t.Error("no line of the firewall in the report")
	}
}
