package ops

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// testTargetVersion is the version of the software the tests give the new
// NEC IX devices: that of the public documents the pack follows (CRM and FD
// ver.10.11), which has every function of models.yaml "since".
const testTargetVersion = "10.11"

// setTargetVersions writes the version of the software of the device the
// configuration is for ("生成先の OS 版") on every device of that vendor in
// the book.
func setTargetVersions(t *testing.T, e *Env, vendor, version string) {
	t.Helper()
	f, err := excelize.OpenFile(e.Proj.BookPath())
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := f.GetRows("機器")
	if err != nil {
		t.Fatal(err)
	}
	head, vc, sc := -1, -1, -1
	for i, row := range rows {
		for c, v := range row {
			switch v {
			case "メーカー":
				head, vc = i, c
			case "生成先の OS 版":
				sc = c
			}
		}
		if head == i {
			break
		}
	}
	if head < 0 || sc < 0 {
		t.Fatalf("the sheet 機器 has no headings メーカー and 生成先の OS 版")
	}
	for i := head + 1; i < len(rows); i++ {
		if vc < len(rows[i]) && rows[i][vc] == vendor {
			addr, _ := excelize.CoordinatesToCellName(sc+1, i+1)
			if err := f.SetCellValue("機器", addr, version); err != nil {
				t.Fatal(err)
			}
		}
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	if err := e.Proj.WriteBook(buf.Bytes()); err != nil {
		t.Fatal(err)
	}
}

// A router with a candidate BSR and RP and a static RP that wins goes to NEC
// IX (spec 14.34.7; made-up values, the case of TestCrossVendorMulticast2).
// The functions came with Ver.10.4 of the software: on an older version
// they stop (G-615), on 10.4 they are written, and with the version empty
// the device gets one notice (G-616) and is written.
func TestIXTargetVersion(t *testing.T) {
	e := newCase(t, map[string]string{"input/old/rt-m51.txt": siteFile(t, "mcast2", "rt-m51.txt")})
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-m51", "新ホスト名", "ix-m51")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-m51", "新メーカー", "nec_ix")
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	for old, name := range map[string]string{"GigabitEthernet0/0": "GigaEthernet0.0", "GigabitEthernet0/1": "GigaEthernet1.0", "Loopback0": "Loopback0.0"} {
		setCell(t, e, "新旧対照表（ポート）", "旧 IF 名", old, "新 IF 名", name)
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

	// The version is empty: one warning that names the functions of 10.4,
	// and no G-615.
	o, err := e.Generate(GenOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	fs := of(o, "G-616")
	if len(fs) != 1 || fs[0].Severity != "info" || fs[0].Ref.Table != "devices" || fs[0].Ref.Column != "target_os_version" {
		t.Fatalf("G-616 = %+v", fs)
	}
	for _, want := range []string{"版 10.4 から「BSR の候補」「RP の候補」「固定の RP を優先する（rp-override）」", "版 8.4 から"} {
		if !strings.Contains(fs[0].Message, want) {
			t.Errorf("G-616 lacks %q: %s", want, fs[0].Message)
		}
	}
	if len(of(o, "G-615")) != 0 || !strings.Contains(o.Tally.Skipped("G-615")["ix-m51"], "生成先の OS 版が空") {
		t.Errorf("G-615 with no version: %+v, %q", of(o, "G-615"), o.Tally.Skipped("G-615")["ix-m51"])
	}
	if o.Devices[0].State != GenWritten {
		t.Errorf("not written with no version: %s %s", o.Devices[0].State, o.Devices[0].Why)
	}

	// An older version: the three functions of 10.4 stop, the rest is
	// there.
	setTargetVersions(t, e, "nec_ix", "Ver.10.3.12")
	if o, err = e.Generate(GenOptions{}, at); err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, f := range of(o, "G-615") {
		if f.Severity != "error" || !strings.Contains(f.Message, "生成先の OS 版 Ver.10.3.12 には") || !strings.Contains(f.Message, "（版 10.4 から）") {
			t.Errorf("G-615: %+v", f.Finding)
		}
		for _, kv := range f.Evidence {
			if kv.Name == "機能" {
				names[kv.Value] = f.Ref.Table
			}
		}
	}
	want := map[string]string{"BSR の候補": "routing_settings", "RP の候補": "routing_settings", "固定の RP を優先する（rp-override）": "pim_rps"}
	if len(names) != len(want) {
		t.Errorf("G-615 tells of %v, not %v", names, want)
	}
	for n, tb := range want {
		if names[n] != tb {
			t.Errorf("G-615 for %s: table %q, not %q", n, names[n], tb)
		}
	}
	if len(of(o, "G-616")) != 0 || o.Tally.Looked("G-615")["ix-m51"] != 1 {
		t.Errorf("G-616 with a version: %+v", of(o, "G-616"))
	}
	rw := e.rewriteOf(o)
	seen := false
	for _, l := range rw.Lines {
		if strings.HasPrefix(strings.TrimSpace(l.Text), "ip pim bsr-candidate") {
			seen = true
			if l.Kind != RwModel || !strings.Contains(l.Reason, "OS の版") {
				t.Errorf("%q is %s (%s)", l.Text, RewriteWord(l.Kind), l.Reason)
			}
		}
	}
	if !seen {
		t.Error("the line of the BSR is not in the rewriting report")
	}

	// The version the functions came with, and a later one: nothing.
	for _, v := range []string{"10.4", testTargetVersion} {
		setTargetVersions(t, e, "nec_ix", v)
		if o, err = e.Generate(GenOptions{}, at); err != nil {
			t.Fatal(err)
		}
		if fs := append(of(o, "G-615"), of(o, "G-616")...); len(fs) != 0 {
			t.Errorf("version %s: %+v", v, fs)
		}
	}

	// A version with no number cannot be compared.
	setTargetVersions(t, e, "nec_ix", "new")
	if o, err = e.Generate(GenOptions{}, at); err != nil {
		t.Fatal(err)
	}
	if fs := of(o, "G-615"); len(fs) != 1 || !strings.Contains(fs[0].Message, "読めません") {
		t.Errorf("G-615 for a version with no number: %+v", fs)
	}
}
