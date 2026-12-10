package ops

import (
	"strings"
	"testing"
)

// A NEC QX switch with a limit of the output of a port, PoE and OSPF goes
// to NEC QX again (spec 14.34.8; made-up values). The series of the device
// is written in "生成先のシリーズ": QX-S4200G has no output limit and no
// OSPF (G-607), QX-S5100G has both, QX-S5600G has no PoE; a name the pack
// does not know stops; and with the series empty the device gets one notice
// (G-617) and is written.
func TestQXTargetSeries(t *testing.T) {
	e := newCase(t, map[string]string{"input/old/sw-q71.txt": siteFile(t, "qx", "sw-q71.txt")})
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "sw-q71", "新ホスト名", "sw-q72")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "sw-q71", "新メーカー", "nec_qx")
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	if _, err := e.MakeBook("old", false, at); err != nil {
		t.Fatal(err)
	}
	of := func(o *GenerateOutcome, id string) []Judged {
		var out []Judged
		for _, f := range o.Items {
			if f.RuleID == id {
				out = append(out, f)
			}
		}
		return out
	}
	evidence := func(f Judged, name string) string {
		for _, kv := range f.Evidence {
			if kv.Name == name {
				return kv.Value
			}
		}
		return ""
	}
	setSeries := func(v string) {
		t.Helper()
		setCell(t, e, "機器", "ホスト名", "sw-q72", "生成先のシリーズ", v)
	}

	// The series is empty: one notice that names, by series, what each does
	// not have; no G-607 (the model is not known either).
	o, err := e.Generate(GenOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	fs := of(o, "G-617")
	if len(fs) != 1 || fs[0].Severity != "info" || fs[0].Ref.Table != "devices" || fs[0].Ref.Column != "target_series" {
		t.Fatalf("G-617 = %+v", fs)
	}
	for _, want := range []string{"QX-S5600G に無い「PoE」", "QX-S5300G に無い「PoE」「OSPF」", "QX-S4200G に無い「IF 全体の出力の帯域の上限」「OSPF」"} {
		if !strings.Contains(fs[0].Message, want) {
			t.Errorf("G-617 lacks %q: %s", want, fs[0].Message)
		}
	}
	if strings.Contains(fs[0].Message, "QX-S5100G") {
		t.Errorf("G-617 names QX-S5100G, which has all of them: %s", fs[0].Message)
	}
	if len(of(o, "G-607")) != 0 {
		t.Errorf("G-607 with no series: %+v", of(o, "G-607"))
	}
	if o.Devices[0].State != GenWritten {
		t.Errorf("not written with no series: %s %s", o.Devices[0].State, o.Devices[0].Why)
	}

	// QX-S4200G: the output limit and OSPF stop, PoE is there.
	setSeries("QX-S4200G")
	if o, err = e.Generate(GenOptions{}, at); err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, f := range of(o, "G-607") {
		if f.Severity != "error" || !strings.Contains(f.Message, "シリーズ QX-S4200G には") || evidence(f, "シリーズ") != "QX-S4200G" {
			t.Errorf("G-607: %+v", f.Finding)
		}
		names[evidence(f, "機能")] = f.Ref.Table
	}
	if names["IF 全体の出力の帯域の上限"] != "qos_bindings" || names["OSPF"] == "" || names["PoE"] != "" {
		t.Errorf("G-607 for QX-S4200G tells of %v", names)
	}
	if len(of(o, "G-617")) != 0 || !strings.Contains(o.Tally.Skipped("G-617")["sw-q72"], "そのシリーズに無い機能") {
		t.Errorf("G-617 with a series: %+v, %q", of(o, "G-617"), o.Tally.Skipped("G-617")["sw-q72"])
	}
	rw := e.rewriteOf(o)
	seen := false
	for _, l := range rw.Lines {
		if strings.HasPrefix(strings.TrimSpace(l.Text), "qos lr outbound") {
			seen = true
			if l.Kind != RwModel {
				t.Errorf("%q is %s (%s)", l.Text, RewriteWord(l.Kind), l.Reason)
			}
		}
	}
	if !seen {
		t.Error("the line of the output limit is not in the rewriting report")
	}

	// QX-S5100G (in small letters): it has all three.
	setSeries("qx-s5100g")
	if o, err = e.Generate(GenOptions{}, at); err != nil {
		t.Fatal(err)
	}
	if fs := append(of(o, "G-607"), of(o, "G-617")...); len(fs) != 0 {
		t.Errorf("QX-S5100G: %+v", fs)
	}

	// The title of the series names it too: QX-S5600G has no PoE.
	setSeries("QX-S5600G シリーズ")
	if o, err = e.Generate(GenOptions{}, at); err != nil {
		t.Fatal(err)
	}
	if fs := of(o, "G-607"); len(fs) != 1 || evidence(fs[0], "機能") != "PoE" || fs[0].Ref.Table != "switchports" {
		t.Errorf("G-607 for QX-S5600G: %+v", fs)
	}

	// A series the pack does not know stops at the cell.
	setSeries("QX-S0000")
	if o, err = e.Generate(GenOptions{}, at); err != nil {
		t.Fatal(err)
	}
	if fs := of(o, "G-607"); len(fs) != 1 || fs[0].Ref.Column != "target_series" || !strings.Contains(fs[0].Message, "シリーズにありません") {
		t.Errorf("G-607 for an unknown series: %+v", fs)
	}
}
