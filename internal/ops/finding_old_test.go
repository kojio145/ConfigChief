package ops

import (
	"strings"
	"testing"
)

// A finding of a template or of a step of adapt.yaml names its row (spec
// 14.52), the lines of the old configuration the row goes back to are
// found, and a check of the device again tells it gone once the value is
// put right. Made-up values (the Cisco sample to NEC IX).
func TestFindingOldAndRecheck(t *testing.T) {
	e := crossCase(t)
	setCell(t, e, "ユーザ", "ユーザ名", "admin", "パスワードの形", "encrypted")
	o, err := e.Generate(GenOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	var hit *Judged
	for i := range o.Items {
		f := &o.Items[i]
		if f.RuleID == "G-601" && f.Ref.Table == "users" && strings.Contains(f.Ref.Key, "admin") {
			hit = f
		}
	}
	if hit == nil {
		for _, f := range o.Items {
			t.Logf("%s %s %+v %s", f.RuleID, f.Device, f.Ref, f.Message)
		}
		t.Fatal("no G-601 on the row of the user admin")
	}
	if hit.At == "" || !strings.HasPrefix(hit.At, "ユーザ!") {
		t.Errorf("cell %q", hit.At)
	}
	old := e.FindingOld(o, hit.Finding)
	if old == nil || old.File != "input/old/rt-c01.txt" {
		t.Fatalf("old lines: %+v", old)
	}
	found := false
	for _, l := range old.Lines {
		found = found || strings.HasPrefix(l.Text, "username admin")
	}
	if !found {
		t.Errorf("old lines: %+v", old.Lines)
	}

	r, err := e.Recheck("ix-c01", at)
	if err != nil {
		t.Fatal(err)
	}
	if !has601(r, "admin") {
		t.Error("the recheck before the value is put right does not tell it")
	}
	setCell(t, e, "ユーザ", "ユーザ名", "admin", "パスワードの形", "plain")
	if r, err = e.Recheck("ix-c01", at); err != nil {
		t.Fatal(err)
	}
	if has601(r, "admin") {
		t.Error("the recheck after the value is put right still tells it")
	}
}

func has601(o *GenerateOutcome, user string) bool {
	for _, f := range o.Items {
		if f.RuleID == "G-601" && f.Ref.Table == "users" && strings.Contains(f.Ref.Key, user) {
			return true
		}
	}
	return false
}
