package ops

import (
	"strings"
	"testing"
)

// eigrpOld is a made-up Cisco router with EIGRP (appendix A 3.28).
const eigrpOld = `hostname rt-g01
!
interface GigabitEthernet0/0
 ip address 192.0.2.1 255.255.255.252
 ip hello-interval eigrp 64496 2
 no shutdown
!
interface GigabitEthernet0/1
 ip address 192.0.2.129 255.255.255.128
 no shutdown
!
router eigrp 64496
 network 192.0.2.0 0.0.0.3
 network 192.0.2.128 0.0.0.127
 passive-interface GigabitEthernet0/1
 redistribute static metric 10000 100 255 1 1500
 eigrp router-id 192.0.2.1
!
ip route 198.51.100.0 255.255.255.0 192.0.2.2
!
end
`

// A Cisco router with EIGRP renewed to NEC IX and to NEC QX (spec 14.33): the
// series have no EIGRP, so with the new model known G-607 tells of the rows
// of each table of EIGRP and says to design again with OSPF or static
// routes, and the rewriting report puts the lines of EIGRP among the
// functions the new model does not have. Without a model the generation
// stops (G-601) with the same advice.
func TestEigrpToNEC(t *testing.T) {
	for _, c := range []struct{ vendor, host, model, port0, port1 string }{
		{"nec_ix", "ix-g01", "ix-2ge-8sw", "GigaEthernet0.0", "GigaEthernet1.0"},
		{"nec_qx", "qx-g01", "qx-24ge-4xge", "Vlan-interface10", "Vlan-interface20"},
	} {
		t.Run(c.vendor, func(t *testing.T) {
			e := newCase(t, map[string]string{"input/old/rt-g01.txt": eigrpOld})
			if _, err := e.RunImport("old", "", at); err != nil {
				t.Fatal(err)
			}
			setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-g01", "新ホスト名", c.host)
			setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-g01", "新メーカー", c.vendor)
			setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-g01", "新機種", c.model)
			if _, err := e.RunImport("old", "", at); err != nil {
				t.Fatal(err)
			}
			setCell(t, e, "新旧対照表（ポート）", "旧 IF 名", "GigabitEthernet0/0", "新 IF 名", c.port0)
			setCell(t, e, "新旧対照表（ポート）", "旧 IF 名", "GigabitEthernet0/1", "新 IF 名", c.port1)
			if _, err := e.MakeBook("old", false, at); err != nil {
				t.Fatal(err)
			}
			o, err := e.Generate(GenOptions{}, at)
			if err != nil {
				t.Fatal(err)
			}
			tables := map[string]bool{}
			for _, f := range o.Items {
				if f.RuleID != "G-607" {
					continue
				}
				tables[f.Ref.Table] = true
				if f.Severity != "error" || !strings.Contains(f.Message, "「EIGRP」がありません") || !strings.Contains(f.Message, "OSPF かスタティックで設計し直してください") {
					t.Errorf("G-607: %+v", f.Finding)
				}
			}
			for _, tb := range []string{"eigrp_processes", "eigrp_interfaces", "eigrp_redistribute"} {
				if !tables[tb] {
					t.Errorf("G-607 does not tell of %s: %v", tb, tables)
				}
			}

			rw := e.rewriteOf(o)
			seen := 0
			for _, l := range rw.Lines {
				text := strings.TrimSpace(l.Text)
				switch {
				case strings.HasPrefix(text, "router eigrp"), strings.HasPrefix(text, "network "),
					strings.HasPrefix(text, "passive-interface"), strings.HasPrefix(text, "redistribute static"),
					strings.HasPrefix(text, "eigrp router-id"), strings.Contains(text, "hello-interval eigrp"):
					seen++
					if l.Kind != RwModel {
						t.Errorf("%q is %s, not %s (%s)", text, RewriteWord(l.Kind), RewriteWord(RwModel), l.Reason)
					}
				case strings.HasPrefix(text, "ip route "):
					if l.Kind == RwModel {
						t.Errorf("%q is told as a function the model does not have", text)
					}
				}
			}
			if seen != 7 {
				t.Errorf("%d lines of EIGRP in the report, want 7", seen)
			}

			// Without the model the template stops and says the same.
			setCell(t, e, "機器", "ホスト名", c.host, "機種", "")
			if o, err = e.Generate(GenOptions{}, at); err != nil {
				t.Fatal(err)
			}
			stop := false
			for _, f := range o.Items {
				if f.RuleID == "G-601" && strings.Contains(f.Message, "EIGRP") && strings.Contains(f.Message, "OSPF かスタティック") {
					stop = true
				}
			}
			if !stop || o.Devices[0].State == GenWritten {
				t.Errorf("without a model: stopped %v, state %s", stop, o.Devices[0].State)
			}
		})
	}
}
