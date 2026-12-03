package ops

import (
	"strings"
	"testing"
)

// zoneFwOld is a made-up Cisco router with the zone-based firewall and the
// old inspection (appendix A 3.33).
const zoneFwOld = `hostname rt-z11
!
parameter-map type inspect PMAP-SAMPLE
 audit-trail on
class-map type inspect match-any CM-SAMPLE
 match protocol tcp
 match protocol udp
policy-map type inspect PM-IN-OUT
 class type inspect CM-SAMPLE
  inspect PMAP-SAMPLE
 class class-default
  drop log
zone security INSIDE
zone security OUTSIDE
zone-pair security ZP-IN-OUT source INSIDE destination OUTSIDE
 service-policy type inspect PM-IN-OUT
!
ip inspect name FW-SAMPLE tcp
!
interface GigabitEthernet0/0
 ip address 192.0.2.1 255.255.255.252
 zone-member security OUTSIDE
 no shutdown
!
interface GigabitEthernet0/1
 ip address 192.0.2.129 255.255.255.128
 zone-member security INSIDE
 ip inspect FW-SAMPLE in
 no shutdown
!
ip route 198.51.100.0 255.255.255.0 192.0.2.2
!
end
`

// A Cisco router with the zone-based firewall renewed to itself: the same
// lines come back, and nothing is told of the firewall.
func TestZoneFwRoundTrip(t *testing.T) {
	e := newCase(t, map[string]string{"input/old/rt-z11.txt": zoneFwOld})
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-z11", "新ホスト名", "rt-z12")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-z11", "新メーカー", "cisco_ios")
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	setCell(t, e, "新旧対照表（ポート）", "旧 IF 名", "GigabitEthernet0/0", "新 IF 名", "GigabitEthernet0/0/0")
	setCell(t, e, "新旧対照表（ポート）", "旧 IF 名", "GigabitEthernet0/1", "新 IF 名", "GigabitEthernet0/0/1")
	if _, err := e.MakeBook("old", false, at); err != nil {
		t.Fatal(err)
	}
	o, err := e.Generate(GenOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range o.Items {
		if strings.HasPrefix(f.Ref.Table, "fw_") || f.RuleID == "G-601" || f.RuleID == "G-602" || f.RuleID == "G-607" {
			t.Errorf("told: %s %s %s", f.RuleID, f.Ref.Table, f.Message)
		}
	}
	if len(o.Devices) != 1 || o.Devices[0].State != GenWritten {
		t.Fatalf("devices: %+v", o.Devices)
	}
	text := strings.ReplaceAll(read(t, e, o.Devices[0].File), "\r\n", "\n")
	for _, want := range []string{
		"parameter-map type inspect PMAP-SAMPLE\n audit-trail on\n",
		"class-map type inspect match-any CM-SAMPLE\n match protocol tcp\n match protocol udp\n",
		"policy-map type inspect PM-IN-OUT\n class type inspect CM-SAMPLE\n  inspect PMAP-SAMPLE\n class class-default\n  drop log\n",
		"zone security INSIDE\nzone security OUTSIDE\n",
		"zone-pair security ZP-IN-OUT source INSIDE destination OUTSIDE\n service-policy type inspect PM-IN-OUT\n",
		"ip inspect name FW-SAMPLE tcp\n",
		// The interfaces of the zones follow the new names of the ports.
		"interface GigabitEthernet0/0/0\n ip address 192.0.2.1 255.255.255.252\n zone-member security OUTSIDE\n",
		" zone-member security INSIDE\n ip inspect FW-SAMPLE in\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the configuration lacks:\n%s\n---\n%s", want, text)
		}
	}
}

// The same router renewed to NEC QX (spec 14.34.1): the series has no
// firewall of zones and no such inspection, so with the new model known
// G-607 tells of the rows of each of the eight tables and says to design
// again with the filters of the device, and the rewriting report puts the
// lines of the firewall among the functions the new model does not have.
// Without a model the generation stops (G-601) with the same advice. Nothing
// of the firewall is written. (NEC IX: zonefw_ix_test.go.)
func TestZoneFwToNEC(t *testing.T) {
	for _, c := range []struct{ vendor, host, model, port0, port1, hint string }{
		{"nec_qx", "qx-z11", "qx-24ge-4xge", "Vlan-interface10", "Vlan-interface20", "パケットフィルタで設計し直す"},
	} {
		t.Run(c.vendor, func(t *testing.T) {
			e := newCase(t, map[string]string{"input/old/rt-z11.txt": zoneFwOld})
			if _, err := e.RunImport("old", "", at); err != nil {
				t.Fatal(err)
			}
			setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-z11", "新ホスト名", c.host)
			setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-z11", "新メーカー", c.vendor)
			setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-z11", "新機種", c.model)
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
				if f.RuleID != "G-607" || !strings.HasPrefix(f.Ref.Table, "fw_") {
					continue
				}
				tables[f.Ref.Table] = true
				name := "「ゾーンのファイアウォール」がありません"
				if strings.HasPrefix(f.Ref.Table, "fw_inspect_") {
					name = "「古い検査（CBAC）」がありません"
				}
				if f.Severity != "error" || !strings.Contains(f.Message, name) || !strings.Contains(f.Message, c.hint) || !strings.Contains(f.Message, "ツールは書き換えません") {
					t.Errorf("G-607: %+v", f.Finding)
				}
			}
			for _, tb := range []string{"fw_zones", "fw_zone_pairs", "fw_classes", "fw_class_matches", "fw_policies", "fw_parameters", "fw_inspect_rules", "fw_inspect_bindings"} {
				if !tables[tb] {
					t.Errorf("G-607 does not tell of %s: %v", tb, tables)
				}
			}

			rw := e.rewriteOf(o)
			seen := 0
			for _, l := range rw.Lines {
				text := strings.TrimSpace(l.Text)
				switch {
				case strings.HasPrefix(text, "zone"), strings.HasPrefix(text, "parameter-map type inspect"),
					strings.HasPrefix(text, "class-map type inspect"), strings.HasPrefix(text, "match protocol"),
					strings.HasPrefix(text, "class type inspect"), strings.HasPrefix(text, "class class-default"),
					strings.HasPrefix(text, "inspect"), strings.HasPrefix(text, "drop"), strings.HasPrefix(text, "audit-trail"),
					strings.HasPrefix(text, "service-policy type inspect"), strings.HasPrefix(text, "ip inspect"):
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
			// 17 lines of the firewall; the policy map is a line that only
			// holds the lines under it.
			if seen != 17 {
				t.Errorf("%d lines of the firewall in the report, want 17", seen)
			}

			// Without the model the template stops and says the same.
			setCell(t, e, "機器", "ホスト名", c.host, "機種", "")
			if o, err = e.Generate(GenOptions{}, at); err != nil {
				t.Fatal(err)
			}
			stop := false
			for _, f := range o.Items {
				if f.RuleID == "G-601" && strings.Contains(f.Message, "ゾーンのファイアウォール") && strings.Contains(f.Message, c.hint) {
					stop = true
				}
			}
			if !stop || o.Devices[0].State == GenWritten {
				t.Errorf("without a model: stopped %v, state %s", stop, o.Devices[0].State)
			}
		})
	}
}

// The same router renewed to NEC IX: the old inspection on the way into an
// interface cannot be turned into a dynamic list (its replies come in on
// another interface), so the replacement stops and says why (G-601), and
// the configuration is not a whole one.
func TestZoneFwToIXStops(t *testing.T) {
	e := newCase(t, map[string]string{"input/old/rt-z11.txt": zoneFwOld})
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-z11", "新ホスト名", "ix-z11")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-z11", "新メーカー", "nec_ix")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-z11", "新機種", "ix-2ge-8sw")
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
	stop := false
	for _, f := range o.Items {
		if f.RuleID == "G-607" && strings.HasPrefix(f.Ref.Table, "fw_") {
			t.Errorf("G-607: %s", f.Message)
		}
		if f.RuleID == "G-601" && strings.Contains(f.Message, "NEC IX のフィルタに置き換えられません") && strings.Contains(f.Message, "ip inspect FW-SAMPLE in") {
			stop = true
		}
	}
	if !stop || o.Devices[0].State == GenWritten {
		t.Errorf("stopped %v, state %s", stop, o.Devices[0].State)
	}
}
