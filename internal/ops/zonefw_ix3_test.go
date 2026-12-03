package ops

import (
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/importer"
)

// Three zones or more, and the outside address that is not fixed, renewed to
// NEC IX (spec 14.34.1, appendix B 12.4.1). All the values are made up.

// zoneFw3 is a router with an inside, a DMZ and an outside zone: the inside
// reaches a second network through a router of its own, the DMZ publishes a
// web server, the outside may use ssh to the router.
const zoneFw3 = `hostname rt-z41
!
ip access-list extended ACL-DMZ-WEB
 permit tcp any host 192.0.2.10 eq 443
 permit tcp any host 192.0.2.10 eq 80
class-map type inspect match-any CM-BASIC
 match protocol tcp
 match protocol udp
 match protocol icmp
class-map type inspect match-all CM-DMZ-WEB
 match access-group name ACL-DMZ-WEB
class-map type inspect match-any CM-MGMT
 match protocol ssh
class-map type inspect match-any CM-DNS
 match protocol dns
policy-map type inspect PM-IN-OUT
 class type inspect CM-BASIC
  inspect
 class class-default
  drop
policy-map type inspect PM-IN-DMZ
 class type inspect CM-DMZ-WEB
  inspect
 class type inspect CM-MGMT
  pass
 class class-default
  drop
policy-map type inspect PM-OUT-DMZ
 class type inspect CM-DMZ-WEB
  inspect
 class class-default
  drop
policy-map type inspect PM-DMZ-OUT
 class type inspect CM-DNS
  inspect
 class class-default
  drop
policy-map type inspect PM-OUT-SELF
 class type inspect CM-MGMT
  pass
 class class-default
  drop
zone security INSIDE
zone security DMZ
zone security OUTSIDE
zone-pair security ZP-IN-OUT source INSIDE destination OUTSIDE
 service-policy type inspect PM-IN-OUT
zone-pair security ZP-IN-DMZ source INSIDE destination DMZ
 service-policy type inspect PM-IN-DMZ
zone-pair security ZP-OUT-DMZ source OUTSIDE destination DMZ
 service-policy type inspect PM-OUT-DMZ
zone-pair security ZP-DMZ-OUT source DMZ destination OUTSIDE
 service-policy type inspect PM-DMZ-OUT
zone-pair security ZP-OUT-SELF source OUTSIDE destination self
 service-policy type inspect PM-OUT-SELF
!
interface GigabitEthernet0/0
 ip address 203.0.113.2 255.255.255.252
 zone-member security OUTSIDE
 no shutdown
!
interface GigabitEthernet0/1
 ip address 198.51.100.1 255.255.255.128
 zone-member security INSIDE
 no shutdown
!
interface GigabitEthernet0/2
 ip address 192.0.2.1 255.255.255.0
 zone-member security DMZ
 no shutdown
!
ip route 0.0.0.0 0.0.0.0 203.0.113.1
ip route 198.51.100.128 255.255.255.128 198.51.100.126
!
end
`

// zoneFw4 adds a guest zone that may only go out, and the DMZ is reached
// from the inside without a pair back.
const zoneFw4 = `hostname rt-z42
!
class-map type inspect match-any CM-WEB
 match protocol http
 match protocol https
 match protocol dns
class-map type inspect match-any CM-ALL
 match protocol tcp
 match protocol udp
 match protocol icmp
policy-map type inspect PM-IN-ANY
 class type inspect CM-ALL
  inspect
 class class-default
  drop
policy-map type inspect PM-GUEST-OUT
 class type inspect CM-WEB
  inspect
 class class-default
  drop
policy-map type inspect PM-GUEST-SELF
 class type inspect CM-WEB
  pass
 class class-default
  drop
zone security INSIDE
zone security DMZ
zone security GUEST
zone security OUTSIDE
zone-pair security ZP-IN-OUT source INSIDE destination OUTSIDE
 service-policy type inspect PM-IN-ANY
zone-pair security ZP-IN-DMZ source INSIDE destination DMZ
 service-policy type inspect PM-IN-ANY
zone-pair security ZP-GUEST-OUT source GUEST destination OUTSIDE
 service-policy type inspect PM-GUEST-OUT
zone-pair security ZP-GUEST-SELF source GUEST destination self
 service-policy type inspect PM-GUEST-SELF
!
interface GigabitEthernet0/0
 ip address 203.0.113.6 255.255.255.252
 zone-member security OUTSIDE
 no shutdown
!
interface GigabitEthernet0/1
 ip address 198.51.100.1 255.255.255.0
 zone-member security INSIDE
 no shutdown
!
interface GigabitEthernet0/2
 ip address 192.0.2.1 255.255.255.192
 zone-member security DMZ
 no shutdown
!
interface GigabitEthernet0/3
 ip address 192.0.2.129 255.255.255.192
 zone-member security GUEST
 no shutdown
!
ip route 0.0.0.0 0.0.0.0 203.0.113.5
!
end
`

// zoneFwPPPoE3 is the three zones with the outside on PPPoE: the address of
// the outside is negotiated.
const zoneFwPPPoE3 = `hostname rt-z43
!
class-map type inspect match-any CM-BASIC
 match protocol tcp
 match protocol udp
 match protocol icmp
class-map type inspect match-any CM-MGMT
 match protocol ssh
policy-map type inspect PM-IN-OUT
 class type inspect CM-BASIC
  inspect
 class class-default
  drop
policy-map type inspect PM-OUT-SELF
 class type inspect CM-MGMT
  pass
 class class-default
  drop
zone security INSIDE
zone security DMZ
zone security OUTSIDE
zone-pair security ZP-IN-OUT source INSIDE destination OUTSIDE
 service-policy type inspect PM-IN-OUT
zone-pair security ZP-IN-DMZ source INSIDE destination DMZ
 service-policy type inspect PM-IN-OUT
zone-pair security ZP-DMZ-OUT source DMZ destination OUTSIDE
 service-policy type inspect PM-IN-OUT
zone-pair security ZP-OUT-SELF source OUTSIDE destination self
 service-policy type inspect PM-OUT-SELF
!
interface GigabitEthernet0/0
 no ip address
 pppoe enable group global
 pppoe-client dial-pool-number 1
 no shutdown
!
interface GigabitEthernet0/1
 ip address 198.51.100.1 255.255.255.0
 zone-member security INSIDE
 no shutdown
!
interface GigabitEthernet0/2
 ip address 192.0.2.1 255.255.255.0
 zone-member security DMZ
 no shutdown
!
interface Dialer1
 ip address negotiated
 ip mtu 1454
 encapsulation ppp
 dialer pool 1
 ppp chap hostname sample-user@example.net
 ppp chap password 0 sample-ppp-secret
 zone-member security OUTSIDE
!
ip route 0.0.0.0 0.0.0.0 Dialer1
!
end
`

// zoneFwPPPoE2 is two zones with the outside on PPPoE and ssh to the router
// from the outside: before, the traffic to the negotiated address passed by
// the "rest passes" list of the outside.
const zoneFwPPPoE2 = `hostname rt-z44
!
class-map type inspect match-any CM-BASIC
 match protocol tcp
 match protocol udp
 match protocol icmp
class-map type inspect match-any CM-MGMT
 match protocol ssh
policy-map type inspect PM-IN-OUT
 class type inspect CM-BASIC
  inspect
 class class-default
  drop
policy-map type inspect PM-OUT-SELF
 class type inspect CM-MGMT
  pass
 class class-default
  drop
zone security INSIDE
zone security OUTSIDE
zone-pair security ZP-IN-OUT source INSIDE destination OUTSIDE
 service-policy type inspect PM-IN-OUT
zone-pair security ZP-OUT-SELF source OUTSIDE destination self
 service-policy type inspect PM-OUT-SELF
!
interface GigabitEthernet0/0
 no ip address
 pppoe enable group global
 pppoe-client dial-pool-number 1
 no shutdown
!
interface GigabitEthernet0/1
 ip address 198.51.100.1 255.255.255.0
 zone-member security INSIDE
 no shutdown
!
interface Dialer1
 ip address negotiated
 ip mtu 1454
 encapsulation ppp
 dialer pool 1
 ppp chap hostname sample-user@example.net
 ppp chap password 0 sample-ppp-secret
 zone-member security OUTSIDE
!
ip route 0.0.0.0 0.0.0.0 Dialer1
!
end
`

// zoneFwIXRun renews the router to NEC IX and gives the findings and, when
// written, the configuration.
func zoneFwIXRun(t *testing.T, oldHost, cfg, model string, ifs map[string]string) (*GenerateOutcome, string) {
	t.Helper()
	e := newCase(t, map[string]string{"input/old/" + oldHost + ".txt": cfg})
	in, err := e.RunImport("old", "", at)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range in.Source.Files {
		if f.Result == nil {
			t.Fatalf("%s was not imported: %s", f.Path, f.Err)
		}
		for _, l := range f.Result.Lines {
			if l.State == importer.Unknown {
				t.Errorf("a line of the Cisco configuration was not read: %s", l.Text)
			}
		}
	}
	newHost := "ix" + strings.TrimPrefix(oldHost, "rt")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", oldHost, "新ホスト名", newHost)
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", oldHost, "新メーカー", "nec_ix")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", oldHost, "新機種", model)
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	for old, name := range ifs {
		setCell(t, e, "新旧対照表（ポート）", "旧 IF 名", old, "新 IF 名", name)
	}
	if _, err := e.MakeBook("old", false, at); err != nil {
		t.Fatal(err)
	}
	o, err := e.Generate(GenOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Devices) != 1 {
		t.Fatalf("devices: %+v", o.Devices)
	}
	if o.Devices[0].State != GenWritten {
		return o, ""
	}
	return o, strings.ReplaceAll(read(t, e, o.Devices[0].File), "\r\n", "\n")
}

// zoneFwReadBack reads the configuration NEC IX gets with the pack of NEC IX:
// every line is read.
func zoneFwReadBack(t *testing.T, host, text string) {
	t.Helper()
	e := newCase(t, map[string]string{"input/old/" + host + ".txt": text})
	in, err := e.RunImport("old", "", at)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range in.Source.Files {
		if f.Result == nil {
			t.Fatalf("%s was not read back: %s", f.Path, f.Err)
		}
		for _, l := range f.Result.Lines {
			if l.State == importer.Unknown {
				t.Errorf("a line of the NEC IX configuration was not read back: %s", l.Text)
			}
		}
	}
}

// zoneFwWritten says that nothing stopped and returns the things told.
func zoneFwWritten(t *testing.T, o *GenerateOutcome, text string) string {
	t.Helper()
	var told []string
	for _, f := range o.Items {
		switch f.RuleID {
		case "G-601", "G-602", "G-604", "G-605", "G-607":
			t.Errorf("told: %s %s %s", f.RuleID, f.Ref.Table, f.Message)
		case "G-614":
			told = append(told, f.Message)
		}
	}
	if text == "" {
		t.Fatalf("not written: %s", o.Devices[0].State)
	}
	for _, not := range []string{"zone", "inspect", "class"} {
		if strings.Contains(text, not) {
			t.Errorf("the configuration has %q:\n%s", not, text)
		}
	}
	return strings.Join(told, "\n")
}

func wantLines(t *testing.T, text string, want []string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("the configuration lacks:\n%s\n---\n%s", w, text)
		}
	}
}

// Three zones: the way in of each zone tells the zones apart by the
// destination, the way out of a zone with inspected pairs to it opens the
// replies, and the configuration reads back.
func TestZoneFw3ToIX(t *testing.T) {
	o, text := zoneFwIXRun(t, "rt-z41", zoneFw3, "ix-4ge", map[string]string{
		"GigabitEthernet0/0": "GigaEthernet0.0", "GigabitEthernet0/1": "GigaEthernet2.0", "GigabitEthernet0/2": "GigaEthernet3.0"})
	told := zoneFwWritten(t, o, text)
	for _, w := range []string{
		"ゾーンのファイアウォールを、NEC IX の IF ごとのフィルタに置き換えます（ゾーンが 3 つ: DMZ・INSIDE・OUTSIDE）",
		"DMZ = 192.0.2.0/24、INSIDE = 198.51.100.0/25・198.51.100.128/25、OUTSIDE = 203.0.113.0/30、ほかの宛先 = OUTSIDE",
		"ゾーン OUTSIDE から入って、どのゾーンのネットワークでも機器のアドレスでもない宛先へ出る通信",
	} {
		if !strings.Contains(told, w) {
			t.Errorf("not told: %q\n%s", w, told)
		}
	}
	wantLines(t, text, []string{
		// INSIDE -> DMZ: the web server inspected, ssh passed, the rest of
		// the DMZ dropped; INSIDE -> OUTSIDE for what is in no zone.
		"permit tcp src any dest 192.0.2.10/32 dport eq 443\n",
		"permit tcp src any dest 192.0.2.0/24 dport eq 22\n",
		"deny ip src any dest 192.0.2.0/24\n",
		"permit ip src any dest 198.51.100.0/25\n",
		// the dynamic lists of the way out
		"ip access-list dynamic ",
		"ip access-list dynamic timer tcp-idle-time 3600\n",
	})
	// Each interface: the way in has the list to the device and what leaves
	// the zone; the outside and the DMZ (inspected pairs to them) have a way
	// out ending with zf-any; the inside (no inspected pair to it) has none.
	for _, n := range []string{"GigaEthernet0.0", "GigaEthernet2.0", "GigaEthernet3.0"} {
		blk := ifBlock(text, n)
		if !strings.Contains(blk, " 1 in\n") || !strings.Contains(blk, " 2 in\n") {
			t.Errorf("%s: no filters on the way in:\n%s", n, blk)
		}
		out := strings.Contains(blk, "ip filter zf-any")
		if out != (n != "GigaEthernet2.0") {
			t.Errorf("%s: the way out %v:\n%s", n, out, blk)
		}
	}
	zoneFwReadBack(t, "ix-z41", text)
}

// ifBlock is the lines of an interface in a configuration of NEC IX.
func ifBlock(text, name string) string {
	i := strings.Index(text, "interface "+name+"\n")
	if i < 0 {
		return ""
	}
	rest := text[i+len("interface "+name+"\n"):]
	var b strings.Builder
	for _, l := range strings.SplitAfter(rest, "\n") {
		if !strings.HasPrefix(l, "  ") {
			break
		}
		b.WriteString(l)
	}
	return b.String()
}

// Four zones.
func TestZoneFw4ToIX(t *testing.T) {
	o, text := zoneFwIXRun(t, "rt-z42", zoneFw4, "ix-4ge", map[string]string{
		"GigabitEthernet0/0": "GigaEthernet0.0", "GigabitEthernet0/1": "GigaEthernet1.0", "GigabitEthernet0/2": "GigaEthernet2.0", "GigabitEthernet0/3": "GigaEthernet3.0"})
	told := zoneFwWritten(t, o, text)
	if !strings.Contains(told, "（ゾーンが 4 つ: DMZ・GUEST・INSIDE・OUTSIDE）") {
		t.Errorf("not told:\n%s", told)
	}
	wantLines(t, text, []string{
		// GUEST may go out with the web only, and reach no other zone.
		"deny ip src any dest 198.51.100.0/24\n",
		"permit tcp src any dest any dport eq 443\n",
	})
	zoneFwReadBack(t, "ix-z42", text)
}

// Three zones with the outside on PPPoE: what comes in from the outside to
// no other zone and no address of the device goes by OUTSIDE->self.
func TestZoneFwPPPoE3ToIX(t *testing.T) {
	o, text := zoneFwIXRun(t, "rt-z43", zoneFwPPPoE3, "ix-4ge", map[string]string{
		"GigabitEthernet0/0": "GigaEthernet0.0", "Dialer1": "GigaEthernet0.1", "GigabitEthernet0/1": "GigaEthernet2.0", "GigabitEthernet0/2": "GigaEthernet3.0"})
	told := zoneFwWritten(t, o, text)
	for _, w := range []string{
		"IF GigaEthernet0.1 のアドレスが決まっていない",
		"組 ZP-OUT-SELF で絞ります",
	} {
		if !strings.Contains(told, w) {
			t.Errorf("not told: %q\n%s", w, told)
		}
	}
	blk := ifBlock(text, "GigaEthernet0.1")
	if !strings.Contains(blk, " 2 in\n") {
		t.Errorf("the outside has no list for what leaves it:\n%s", blk)
	}
	zoneFwReadBack(t, "ix-z43", text)
}

// Two zones with the outside on PPPoE: the outside no longer passes all
// the rest; what goes to the negotiated address goes by OUTSIDE->self.
func TestZoneFwPPPoE2ToIX(t *testing.T) {
	o, text := zoneFwIXRun(t, "rt-z44", zoneFwPPPoE2, "ix-2ge-8sw", map[string]string{
		"GigabitEthernet0/0": "GigaEthernet0.0", "Dialer1": "GigaEthernet0.1", "GigabitEthernet0/1": "GigaEthernet1.0"})
	told := zoneFwWritten(t, o, text)
	if !strings.Contains(told, "機器あての組 ZP-OUT-SELF で絞ります") {
		t.Errorf("not told:\n%s", told)
	}
	blk := ifBlock(text, "GigaEthernet0.1")
	if strings.Contains(blk, "zf-any") || !strings.Contains(blk, " 2 in\n") {
		t.Errorf("the outside:\n%s", blk)
	}
	wantLines(t, text, []string{"permit ip src any dest 198.51.100.0/24\n", "permit tcp src any dest any dport eq 22\n"})
	zoneFwReadBack(t, "ix-z44", text)
}

// What would let more pass than Cisco stops (G-601), with the reason.
func TestZoneFw3ToIXStops(t *testing.T) {
	for _, c := range []struct{ name, cfg, why string }{
		{"overlap", strings.Replace(zoneFw3, "ip route 198.51.100.128 255.255.255.128 198.51.100.126", "ip route 192.0.2.128 255.255.255.128 198.51.100.126", 1), "ゾーンのネットワークが重なっています"},
		{"self narrower", strings.Replace(zoneFwPPPoE3, "zone-pair security ZP-OUT-SELF", "zone-pair security ZP-IN-SELF source INSIDE destination self\n service-policy type inspect PM-OUT-SELF\nzone-pair security ZP-OUT-SELF", 1), "機器あての組 ZP-IN-SELF でなく組 ZP-IN-OUT で絞ることになり"},
		{"learned", strings.Replace(zoneFw3, "ip route 198.51.100.128 255.255.255.128 198.51.100.126\n", "router ospf 1\n network 192.0.2.0 0.0.0.255 area 0\n", 1), "経路制御で宛先を学ぶ"},
	} {
		t.Run(c.name, func(t *testing.T) {
			host := "rt-z41"
			ifs := map[string]string{"GigabitEthernet0/0": "GigaEthernet0.0", "GigabitEthernet0/1": "GigaEthernet2.0", "GigabitEthernet0/2": "GigaEthernet3.0"}
			if strings.Contains(c.cfg, "Dialer1") {
				host = "rt-z43"
				ifs["Dialer1"] = "GigaEthernet0.1"
			}
			o, _ := zoneFwIXRun(t, host, c.cfg, "ix-4ge", ifs)
			stop := false
			for _, f := range o.Items {
				if f.RuleID == "G-601" && strings.Contains(f.Message, "NEC IX のフィルタに置き換えられません") && strings.Contains(f.Message, c.why) {
					stop = true
				}
			}
			if !stop || o.Devices[0].State == GenWritten {
				var all []string
				for _, f := range o.Items {
					all = append(all, f.RuleID+" "+f.Message)
				}
				t.Errorf("stopped %v, state %s:\n%s", stop, o.Devices[0].State, strings.Join(all, "\n"))
			}
		})
	}
}
