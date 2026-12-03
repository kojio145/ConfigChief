package packs

import (
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/caserule"
	"github.com/kojio145/configchief/internal/pack"
	"github.com/kojio145/configchief/internal/schemas"
	"github.com/kojio145/configchief/internal/tmpl"
)

// basicCase is a change to the sample of a pack, and the bundled rules that
// must then find something (and no other).
type basicCase struct {
	// change maps a line of the sample to the lines it becomes ("" takes it
	// out); "+" adds lines at the end of the top level.
	change map[string]string
	want   []string
}

// The samples of the packs are configurations that keep every bundled rule
// (the values are made up). Each case changes them in one way.
var basicSamples = map[string]struct {
	text  string
	cases []basicCase
}{
	"cisco_ios": {
		text: `hostname rt-a01
service tcp-keepalives-in
service timestamps debug datetime msec
service timestamps log datetime msec localtime show-timezone
service password-encryption
enable secret 9 $9$exampleOnlyHash
username admin privilege 15 secret 9 $9$exampleOnlyHash
no ip source-route
no ip bootp server
no service pad
no service config
no ip http server
ip http secure-server
ip ssh version 2
logging buffered 16384 informational
snmp-server community example-ro RO 98
snmp-server community example-view view v1 RO 98
!
line con 0
 exec-timeout 5 0
 login local
line vty 0 4
 exec-timeout 10 0
 login local
 transport input ssh
line vty 5 15
 transport input none
!
end`,
		cases: []basicCase{
			{map[string]string{"+": "enable password example-plain"}, []string{"B-101"}},
			{map[string]string{"enable secret 9 $9$exampleOnlyHash": ""}, []string{"B-102"}},
			{map[string]string{"+": "username op1 password 0 example-plain"}, []string{"B-103"}},
			{map[string]string{"+": "username op1 privilege 1 password example-plain"}, []string{"B-103"}},
			{map[string]string{"+": "username op1 privilege 1 password 7abc"}, []string{"B-103"}},
			{map[string]string{"+": "username op1 privilege 1 password 7 0822455D0A16"}, []string{"B-104"}},
			{map[string]string{" login local": " password example-plain\n login"}, []string{"B-105"}},
			{map[string]string{" transport input ssh": " transport input ssh\n password 0 example-plain"}, []string{"B-105"}},
			{map[string]string{"service password-encryption": ""}, []string{"B-106"}},
			{map[string]string{" transport input ssh": " transport input all"}, []string{"B-107"}},
			{map[string]string{" transport input ssh": " transport input telnet ssh"}, []string{"B-107"}},
			{map[string]string{" transport input ssh": ""}, []string{"B-107"}},
			{map[string]string{" transport input ssh": " transport input telnet"}, []string{"B-107", "B-108"}},
			{map[string]string{"ip ssh version 2": ""}, []string{"B-109"}},
			{map[string]string{"ip ssh version 2": "ip ssh version 1"}, []string{"B-109"}},
			{map[string]string{" exec-timeout 10 0": " exec-timeout 0 0"}, []string{"B-110"}},
			{map[string]string{" exec-timeout 5 0": " exec-timeout 0"}, []string{"B-110"}},
			{map[string]string{"no ip http server": "ip http server"}, []string{"B-111"}},
			{map[string]string{"+": "service tcp-small-servers\nservice udp-small-servers"}, []string{"B-112", "B-112"}},
			{map[string]string{"+": "ip finger"}, []string{"B-113"}},
			{map[string]string{"no service config": "service config"}, []string{"B-114"}},
			{map[string]string{"no ip source-route": ""}, []string{"B-115"}},
			{map[string]string{"service tcp-keepalives-in": "service tcp-keepalives-out"}, []string{"B-116"}},
			{map[string]string{"logging buffered 16384 informational": "no logging buffered"}, []string{"B-117"}},
			{map[string]string{"service timestamps log datetime msec localtime show-timezone": "service timestamps log uptime"}, []string{"B-118"}},
			{map[string]string{"snmp-server community example-ro RO 98": "snmp-server community example-ro RO"}, []string{"B-119"}},
			{map[string]string{"snmp-server community example-view view v1 RO 98": "snmp-server community example-view view v1 RW"}, []string{"B-119"}},
			{map[string]string{"no ip bootp server": "ip dhcp bootp ignore"}, nil},
			{map[string]string{"no ip bootp server": ""}, []string{"B-120"}},
			{map[string]string{"no service pad": ""}, []string{"B-121"}},
			{map[string]string{" login local": " password 7 0822455D0A16\n login"}, []string{"B-122"}},
		},
	},
	"nec_ix": {
		text: `hostname rt-b01
timezone +09 00
ip access-list ssh-src permit tcp src 192.0.2.0/24 sport any dest any dport eq 22
ssh-server ip enable
ssh-server ip access-list ssh-src
!
interface GigaEthernet0.0
  ip address 198.51.100.2/24
  no shutdown
!
interface Tunnel0.0
  no ip address
  shutdown`,
		cases: []basicCase{
			{map[string]string{"+": "http-server ip enable"}, []string{"B-201"}},
			{map[string]string{"+": "http-server ipv6 enable"}, []string{"B-201"}},
			{map[string]string{"+": "http-server ip access-list web-src"}, nil},
			{map[string]string{"+": "telnet-server ip enable"}, []string{"B-202"}},
			{map[string]string{"  shutdown": "  telnet-server ip enable"}, []string{"B-202"}},
			{map[string]string{"ssh-server ip access-list ssh-src": ""}, []string{"B-203"}},
		},
	},
	"nec_qx": {
		text: `#
 version 7.1.070, Release 1201
#
 sysname sw-a01
#
 ssh server enable
 ssh server acl 2000
#
domain system
 authentication login local
 authentication default radius-scheme rs-a local
 authentication lan-access radius-scheme rs-a none
#
line class vty
 user-role network-operator
#
line aux 0
 authentication-mode password
 idle-timeout 5 0
#
line vty 0 63
 authentication-mode scheme
 idle-timeout 10 0
#
return`,
		cases: []basicCase{
			{map[string]string{" authentication-mode password": ""}, []string{"B-301"}},
			{map[string]string{" authentication-mode scheme": ""}, []string{"B-301"}},
			{map[string]string{" authentication-mode scheme": " authentication-mode none"}, []string{"B-301", "B-302"}},
			{map[string]string{" user-role network-operator": " authentication-mode none"}, []string{"B-302"}},
			{map[string]string{" authentication login local": " authentication login none"}, []string{"B-303"}},
			{map[string]string{" authentication default radius-scheme rs-a local": " authentication default none"}, []string{"B-303"}},
			{map[string]string{" authentication login local": " authentication login local none"}, []string{"B-304"}},
			{map[string]string{" authentication default radius-scheme rs-a local": " authentication default radius-scheme rs-a local none"}, []string{"B-304"}},
			{map[string]string{" ssh server acl 2000": " ssh server acl 2000\n ssh server compatible-ssh1x enable"}, []string{"B-305"}},
			{map[string]string{" ssh server acl 2000": " ssh server acl 2000\n telnet server enable"}, []string{"B-306"}},
		},
	},
}

func basicRulesOf(t *testing.T, id string) (*pack.Pack, []*caserule.Rule) {
	t.Helper()
	sc, err := schemas.Load()
	if err != nil {
		t.Fatal(err)
	}
	fsys, err := FS(id)
	if err != nil {
		t.Fatal(err)
	}
	p, err := pack.Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if p.BasicRules == nil {
		t.Fatalf("%s has no rules.yaml", id)
	}
	rules, problems := caserule.ParseBasic("rules.yaml", p.BasicRules, sc, tmpl.New(tmpl.Options{}))
	for _, s := range problems {
		t.Errorf("rules.yaml: %s", s)
	}
	return p, rules
}

// runBasic gives the IDs of the findings of the rules on a text, sorted.
func runBasic(p *pack.Pack, rules []*caserule.Rule, text string) []string {
	lines := strings.Split(text, "\n")
	t := caserule.Text{
		Lines: lines,
		Shown: func(n int) string { return lines[n-1] },
		Comment: func(body string) bool {
			for _, pre := range p.Options.CommentPrefixes {
				if strings.HasPrefix(body, pre) {
					return true
				}
			}
			return false
		},
	}
	var ids []string
	for _, r := range rules {
		for range r.Lines("rt-x01", t) {
			ids = append(ids, r.ID)
		}
	}
	sort.Strings(ids)
	return ids
}

// Every bundled rule finds what it is for in the vendor's form of the lines,
// and nothing in a configuration that keeps the advice; each rule has a
// case.
func TestBasicRulesFind(t *testing.T) {
	for _, id := range IDs() {
		t.Run(id, func(t *testing.T) {
			p, rules := basicRulesOf(t, id)
			s, ok := basicSamples[id]
			if !ok {
				t.Fatalf("no sample for %s", id)
			}
			if got := runBasic(p, rules, s.text); len(got) != 0 {
				t.Errorf("the sample: %v", got)
			}
			tried := map[string]bool{}
			for i, c := range s.cases {
				text := s.text + "\n"
				for from, to := range c.change {
					if from == "+" {
						// At the top level, after the first line.
						lines := strings.Split(text, "\n")
						text = strings.Join(lines[:1], "\n") + "\n" + to + "\n" + strings.Join(lines[1:], "\n")
						continue
					}
					if !strings.Contains(text, from+"\n") {
						t.Fatalf("case %d: no line %q in the sample", i+1, from)
					}
					if to == "" {
						text = strings.Replace(text, from+"\n", "", 1)
					} else {
						text = strings.Replace(text, from+"\n", to+"\n", 1)
					}
				}
				got := runBasic(p, rules, text)
				if !reflect.DeepEqual(got, c.want) && !(len(got) == 0 && len(c.want) == 0) {
					t.Errorf("case %d (%v): found %v, want %v", i+1, c.change, got, c.want)
				}
				for _, w := range c.want {
					tried[w] = true
				}
			}
			for _, r := range rules {
				if !tried[r.ID] {
					t.Errorf("%s has no case", r.ID)
				}
			}
		})
	}
}

// The bundled rules keep the form appendix C 4.7 asks for: IDs of the
// range of the pack, for the pack's devices only, rules of lines only.
func TestBasicRulesForm(t *testing.T) {
	prefix := map[string]string{"cisco_ios": "B-1", "nec_ix": "B-2", "nec_qx": "B-3"}
	for _, id := range IDs() {
		_, rules := basicRulesOf(t, id)
		if len(rules) == 0 {
			t.Errorf("%s: no rule", id)
		}
		for _, r := range rules {
			if !strings.HasPrefix(r.ID, prefix[id]) || len(r.ID) != 5 {
				t.Errorf("%s: id %s is not of %sxx", id, r.ID, prefix[id])
			}
			if !reflect.DeepEqual(r.Devices, []string{"vendor:" + id}) {
				t.Errorf("%s %s: devices %v", id, r.ID, r.Devices)
			}
			if !r.OfLines() {
				t.Errorf("%s %s: not a rule of lines", id, r.ID)
			}
		}
	}
}
