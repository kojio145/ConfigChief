package ui

import (
	"reflect"
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/book"
)

// linkOldConfig is an old device with a built-in switch (made-up values):
// the interface of VLAN 30 with two access ports, and a routed port whose
// description reads like the sentences the tool writes.
const linkOldConfig = `version 15.1
hostname rt-d01
!
interface GigabitEthernet0/0
 description uplink / VLAN 99 / アクセス VLAN 7
 ip address 192.0.2.1 255.255.255.252
!
interface FastEthernet0
 switchport mode access
 switchport access vlan 30
!
interface FastEthernet1
 switchport mode access
 switchport access vlan 30
!
interface Vlan30
 ip address 198.51.100.1 255.255.255.0
!
line vty 0 4
!
end
`

// The table of the ports gets the ports of the built-in switch from the
// model of the pack and the VLANs of the old interfaces as values (spec
// 14.30.7): no form of a name, no sentence read back.
func TestLinkFacts(t *testing.T) {
	s, _ := newSession(t, map[string]string{"input/old/rt-d01.txt": linkOldConfig})
	if _, err := s.Import("old"); err != nil {
		t.Fatal(err)
	}
	setDevice := func(model string) {
		t.Helper()
		v, err := s.EditSheet("@devices")
		if err != nil {
			t.Fatal(err)
		}
		next := map[string]string{"new_host": "rt-e01", "new_vendor": "nec_ix", "new_model": model}
		was := map[string]string{}
		for i, c := range v.Columns {
			if _, ok := next[c.Key]; ok {
				was[c.Key] = v.Rows[0].Cells[i]
			}
		}
		if _, err := s.EditDraft(book.DraftSheet{Sheet: "@devices", Changed: []book.DraftRow{{Row: v.Rows[0].Row,
			Key: map[string]string{"old_host": "rt-d01"}, Old: was, New: next}}}); err != nil {
			t.Fatal(err)
		}
		if saved, err := s.EditSave(nil); err != nil || !saved.Saved {
			t.Fatalf("saved = %+v, %v", saved, err)
		}
	}

	// Without a model no port is one of a switch, whatever its name.
	setDevice("")
	f, err := s.LinkFacts()
	if err != nil {
		t.Fatal(err)
	}
	noNull(t, "the facts", f)
	if len(f.SwitchPorts) != 0 || len(f.VlanIf) != 0 {
		t.Errorf("without a model: %+v", f)
	}

	ifs, err := s.EditSheet("@ifs")
	if err != nil {
		t.Fatal(err)
	}
	oldIf, now := -1, -1
	for i, c := range ifs.Columns {
		switch c.Key {
		case "old_if":
			oldIf = i
		case "now":
			now = i
		}
	}
	got := map[string]string{}
	for _, r := range ifs.Rows {
		name := r.Cells[oldIf]
		if x, ok := f.Rows[r.Row]; ok {
			got[name] = x.Vlan + "/" + x.Access
		}
		// The sentence of the routed port holds the words a page used to look for.
		if name == "GigabitEthernet0/0" && !strings.Contains(r.Cells[now], " / VLAN 99 / アクセス VLAN 7") {
			t.Errorf("the settings of the routed port: %q", r.Cells[now])
		}
	}
	want := map[string]string{"Vlan30": "30/", "FastEthernet0": "/30", "FastEthernet1": "/30"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rows = %v, want %v", got, want)
	}

	// The model of the pack names the ports of its switch.
	setDevice("ix-1ge-4sw")
	if f, err = s.LinkFacts(); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(f.SwitchPorts["rt-e01"], " "); got != "GigaEthernet1:port1 GigaEthernet1:port2 GigaEthernet1:port3 GigaEthernet1:port4" {
		t.Errorf("switch ports = %q", got)
	}
	if f.VlanIf["rt-e01"] != "GigaEthernet1:1.0" {
		t.Errorf("the example of a VLAN interface = %q", f.VlanIf["rt-e01"])
	}
	setDevice("ix-4ge")
	if f, err = s.LinkFacts(); err != nil || len(f.SwitchPorts) != 0 {
		t.Errorf("a model without a switch: %+v, %v", f, err)
	}
}
