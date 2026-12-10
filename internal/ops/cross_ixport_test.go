package ops

import (
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/convert"
	"github.com/kojio145/configchief/internal/model"
)

// A small router with built-in switch ports, a WAN port with PPPoE and one
// VLAN goes to NEC IX (spec 14.46; made-up values): the WAN port is the
// port of the new device ("device"), the PPPoE interface its first
// subinterface, the only VLAN the base interface of the switch (no VLAN
// group). The configuration that comes out reads back as the book.
func TestPortAndBaseInterfaceToIX(t *testing.T) {
	e := newCase(t, map[string]string{"input/old/rt-m03.txt": siteFile(t, "model", "rt-m03.txt")})
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-m03", "新ホスト名", "ix-m03")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-m03", "新メーカー", "nec_ix")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-m03", "新機種", "ix-1ge-4sw")
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	_, bk, err := e.readBook()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"GigabitEthernet0": "GigaEthernet1:port1", "GigabitEthernet1": "GigaEthernet1:port2", "GigabitEthernet2": "GigaEthernet1:port3", "GigabitEthernet3": "GigaEthernet1:port4",
		"GigabitEthernet8": "GigaEthernet0", "Dialer1": "GigaEthernet0.1", "Vlan1": "GigaEthernet1.0", "Loopback0": "Loopback0.0",
	}
	if len(bk.Ifs) != len(want) {
		t.Errorf("新旧対照表（ポート） has %d rows, not %d", len(bk.Ifs), len(want))
	}
	for _, m := range bk.Ifs {
		if m.NewIf != want[m.OldIf] || m.Basis != convert.BasisShape("ix-1ge-4sw") {
			t.Errorf("新旧対照表（ポート）: %s → %q (%s), not %q", m.OldIf, m.NewIf, m.Basis, want[m.OldIf])
		}
	}
	b, err := e.MakeBook("old", false, at)
	if err != nil {
		t.Fatal(err)
	}
	setTargetVersions(t, e, "nec_ix", testTargetVersion)
	if a := b.Applied; len(a.Undecided)+len(a.Cleared)+len(a.Clashes)+len(a.Shared)+len(b.Problems) != 0 {
		t.Fatalf("the mapping: %+v, problems %v", a, b.Problems)
	}
	// The port without settings of an interface is one row.
	_, bk, err = e.readBook()
	if err != nil {
		t.Fatal(err)
	}
	if r := bk.Data.Tables["interfaces"].Find([]model.KV{{Name: "device", Value: "ix-m03"}, {Name: "name", Value: "GigaEthernet0.0"}}); r != nil {
		t.Errorf("a row of the base interface was made: %v", r.KeyText())
	}

	o, err := e.Generate(GenOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range unsettled(o) {
		if !strings.HasPrefix(l, "G-614 ") {
			t.Errorf("left to a person: %s", l)
		}
	}
	if o.Devices[0].State != GenWritten {
		t.Fatalf("not written: %s %s", o.Devices[0].State, o.Devices[0].Why)
	}
	got := strings.ReplaceAll(read(t, e, o.Devices[0].File), "\r\n", "\n")
	for _, block := range []string{
		"interface GigaEthernet0.1\n  ip address ipcp\n",
		"  ppp binding ",
		"interface GigaEthernet1.0\n  ip address 192.0.2.1/24\n  no shutdown\n!\n",
	} {
		if !strings.Contains(got, block) {
			t.Errorf("the configuration lacks %q:\n%s", block, got)
		}
	}
	for _, line := range []string{"vlan-group", "device GigaEthernet1", "interface GigaEthernet1:", "interface GigaEthernet0.0"} {
		if strings.Contains(got, line) {
			t.Errorf("the configuration has %q:\n%s", line, got)
		}
	}

	// The device shows the configuration: the book and the new side agree.
	if err := writeTestFile(e.Proj.Path("input/new/ix-m03.txt"), []byte(got), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := e.RunImport("new", "", at); err != nil {
		t.Fatal(err)
	}
	c, err := e.Compare("book", "new", at)
	if err != nil {
		t.Fatal(err)
	}
	only := map[string]bool{}
	for _, x := range c.Result.Cells {
		only[x.Column] = true
	}
	if r := c.Result; len(r.OnlyA)+len(r.OnlyB) != 0 || len(r.Cells) != 2 || !only["model"] || !only["target_os_version"] {
		t.Errorf("the book and the new configuration: only A %+v, only B %+v, cells %+v", r.OnlyA, r.OnlyB, r.Cells)
		for _, x := range c.Result.Cells {
			t.Logf("cell %s %s", x.Table, x.Column)
		}
	}
}
