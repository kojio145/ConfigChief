package ops

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/check"
)

// What the bundled packs say of their devices reaches the checks of a real
// generation (spec 14.31.3): the port of a built-in switch whose access VLAN
// is a number of the device only is not compared with its other end, and
// told so (X-389, for information); a list with a deny line that is a
// condition of QoS on a device that matches by such lines too is warned of
// (V-292). The secrets of one device that cannot be compared are one finding
// with every pair in its evidence (X-365).
func TestTraitsOfThePacksReachTheChecks(t *testing.T) {
	router := func(host string, side int, more string) string {
		var b strings.Builder
		fmt.Fprintf(&b, "hostname %s\n!\n", host)
		for i := 0; i < 8; i++ {
			fmt.Fprintf(&b, "interface GigabitEthernet0/%d\n ip address 198.51.100.%d 255.255.255.252\n ip ospf 1 area 0\n ip ospf authentication message-digest\n ip ospf message-digest-key 1 md5 7 dummy7sample%d%dA1B2C3\n!\n", i, i*4+side, side, i)
		}
		return b.String() + more + "router ospf 1\n!\nend\n"
	}
	e := newCase(t, map[string]string{
		"input/new/rt-ka01.txt": router("rt-ka01", 1, "vlan 10\n name sample-users\n!\ninterface GigabitEthernet0/1/0\n switchport mode access\n switchport access vlan 10\n!\n"),
		"input/new/rt-ka02.txt": router("rt-ka02", 2, ""),
		"input/new/rt-kb01.txt": "hostname rt-kb01\n!\ndevice GigaEthernet2\n  vlan-group 2 port 1\n!\ninterface GigaEthernet0.0\n  ip address 203.0.113.2/30\n  no shutdown\n!\ninterface GigaEthernet2:2.0\n  ip address 192.0.2.1/25\n  no shutdown\n!\n",
		"input/new/sw-kc01.txt": "#\n sysname sw-kc01\n#\nacl advanced 3000\n rule 0 deny ip source 192.0.2.128 0.0.0.127\n rule 5 permit ip source 192.0.2.0 0.0.0.127\n#\ntraffic classifier sample-data operator and\n if-match acl 3000\n#\ntraffic behavior sample-mark\n remark dscp af11\n#\nqos policy sample-in\n classifier sample-data behavior sample-mark\n#\ninterface GigabitEthernet1/0/1\n port link-mode bridge\n qos apply policy sample-in inbound\n#\nreturn\n",
	})
	if _, err := e.RunImport("new", "", at); err != nil {
		t.Fatal(err)
	}
	if _, err := e.MakeBook("new", false, at); err != nil {
		t.Fatal(err)
	}
	// The cable between the access port of VLAN 10 and the port of the
	// built-in switch, which is in group 2.
	setCell(t, e, "インタフェース", "IF 名", "GigabitEthernet0/1/0", "対向機器", "rt-kb01")
	setCell(t, e, "インタフェース", "IF 名", "GigabitEthernet0/1/0", "対向 IF", "GigaEthernet2:port1")
	o, err := e.Generate(GenOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string][]int{}
	for i, f := range o.Items {
		by[f.RuleID] = append(by[f.RuleID], i)
	}
	if len(by["X-384"]) != 0 {
		t.Errorf("the numbers were compared (X-384): %s", o.Items[by["X-384"][0]].Message)
	}
	if len(by["X-389"]) != 1 {
		t.Fatalf("X-389: %d findings, want 1", len(by["X-389"]))
	}
	if f := o.Items[by["X-389"][0]]; f.Severity != check.Info || f.Device != "rt-ka01" || !strings.Contains(f.Message, "rt-kb01") || !strings.Contains(f.Message, "機器の中だけの番号") {
		t.Errorf("X-389: %s %s: %s", f.Severity, f.Device, f.Message)
	}
	if len(by["V-292"]) != 1 {
		t.Fatalf("V-292: %d findings, want 1", len(by["V-292"]))
	}
	if f := o.Items[by["V-292"][0]]; f.Severity != check.Warning || f.Device != "sw-kc01" || !strings.Contains(f.Message, "ACL「3000」") || !strings.Contains(f.Message, "deny の行が 1 行") {
		t.Errorf("V-292: %s %s: %s", f.Severity, f.Device, f.Message)
	}
	if len(by["X-365"]) != 1 {
		t.Fatalf("X-365: %d findings, want 1 for the device", len(by["X-365"]))
	}
	if f := o.Items[by["X-365"][0]]; f.Device != "rt-ka01" || len(f.Evidence) != 8 || !strings.Contains(f.Message, "8 組") {
		t.Errorf("X-365: %s, %d lines of evidence: %s", f.Device, len(f.Evidence), f.Message)
	}
}

// A device with a setting the pack of its vendor cannot put into its own
// way of writing (the fail of a step of adapt.yaml): its configuration is
// among those not made to the end, not among the configurations to hand
// over, and the finding tells the table, the row and the reason without the
// expression of the pack (appendix B 5.7).
func TestDeviceThatCannotBeAdaptedIsNotHandedOver(t *testing.T) {
	e := newCase(t, map[string]string{
		"input/new/rt-kb01.txt": "hostname rt-kb01\n!\ndevice GigaEthernet2\n  vlan-group 2 port 1\n!\ninterface GigaEthernet0.0\n  ip address 203.0.113.2/30\n  no shutdown\n!\ninterface GigaEthernet2:2.0\n  ip address 192.0.2.1/25\n  no shutdown\n!\n",
	})
	if _, err := e.RunImport("new", "", at); err != nil {
		t.Fatal(err)
	}
	if _, err := e.MakeBook("new", false, at); err != nil {
		t.Fatal(err)
	}
	// A trunk of its native VLAN alone on port 2: its group would be group 2,
	// whose interface is there already.
	addRow(t, e, "インタフェース", map[string]string{"機器": "rt-kb01", "IF 名": "GigaEthernet2:port2"})
	addRow(t, e, "スイッチポート", map[string]string{"機器": "rt-kb01", "IF 名": "GigaEthernet2:port2", "モード": "trunk", "許可 VLAN": "1", "ネイティブ VLAN": "1"})
	o, err := e.Generate(GenOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Devices) != 1 || o.Devices[0].State != GenFailed || !strings.Contains(o.Devices[0].File, "configs/_failed/") {
		t.Fatalf("the device: %+v", o.Devices)
	}
	var told []string
	for _, f := range o.Items {
		if f.RuleID == "G-601" {
			told = append(told, f.Message)
		}
	}
	adapted := false
	for _, m := range told {
		adapted = adapted || strings.HasPrefix(m, "パック nec_ix の置き換え: シート「スイッチポート」の行（")
	}
	if !adapted || strings.Contains(strings.Join(told, ""), "{{") {
		t.Errorf("G-601: %q", told)
	}
}

// A sheet with nothing on it has no rows and a list of columns that is
// empty, not missing: the page that draws the box of the columns reads the
// list (it stopped on a list that was not there; spec 14.31.1).
func TestExcelSheetWithNothingOnIt(t *testing.T) {
	path := excelOf(t, t.TempDir(), "sites.xlsx", map[string][][]string{"設定": {{"rt-a01"}, {"hostname rt-a01"}}, "空": {}}, []string{"設定", "空"})
	for _, header := range []int{0, 1, NoHeader} {
		b, err := ReadExcel(path, "空", header)
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}
		if b.Rows != 0 || b.Columns == nil || len(b.Columns) != 0 || !strings.Contains(string(data), `"columns":[]`) {
			t.Errorf("header %d: rows %d, columns %#v: %s", header, b.Rows, b.Columns, data)
		}
	}
}
