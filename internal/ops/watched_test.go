package ops

import (
	"strings"
	"testing"
)

// A line monitor whose watched interface is not carried over ("-" in
// 新旧対照表（ポート）) gets a free port of the new model when the device is
// generated, told as G-618 with the value to use (spec 14.53). Made-up
// values.
func TestWatchedPicked(t *testing.T) {
	e := watchedCase(t, "ix-2ge-8sw")
	o, err := e.Generate(GenOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	var hit *Judged
	for i := range o.Items {
		f := &o.Items[i]
		if f.RuleID == "G-606" {
			t.Errorf("G-606 is still there: %s", f.Message)
		}
		if f.RuleID == "G-618" {
			hit = f
		}
	}
	if hit == nil {
		t.Fatal("no G-618")
	}
	if !hit.HasValue || hit.Value != "GigaEthernet1.0" || hit.Ref.Table != "tracks" || hit.Ref.Column != "target" || !strings.HasPrefix(hit.At, "回線監視!") {
		t.Errorf("finding: %+v", hit.Finding)
	}
	if !strings.Contains(hit.Message, "GigabitEthernet0/2") {
		t.Errorf("message: %s", hit.Message)
	}
	text := ""
	for _, d := range o.Devices {
		if d.Output != nil {
			text += d.Output.Text
		}
	}
	if !strings.Contains(text, "event 10 interface-down GigaEthernet1.0") {
		t.Errorf("the configuration does not watch the port picked:\n%s", text)
	}

	// Written into the book, as the button of the balloon does: no G-618.
	setCell(t, e, "回線監視", "番号・名前", "1", "監視先", "GigaEthernet1.0")
	if o, err = e.Generate(GenOptions{CheckOnly: true, Dry: true}, at); err != nil {
		t.Fatal(err)
	}
	for _, f := range o.Items {
		if f.RuleID == "G-618" || f.RuleID == "G-606" {
			t.Errorf("%s after the value is written: %s", f.RuleID, f.Message)
		}
	}
}

// A model with no free port: G-606 stays, and says why.
func TestWatchedNoFreePort(t *testing.T) {
	e := watchedCase(t, "ix-1ge-4sw")
	o, err := e.Generate(GenOptions{CheckOnly: true, Dry: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range o.Items {
		if f.RuleID == "G-618" {
			t.Errorf("G-618: %s", f.Message)
		}
		if f.RuleID == "G-606" && f.Ref.Table == "tracks" {
			found = true
			if !strings.Contains(f.Message, "空いているポートもない") {
				t.Errorf("G-606: %s", f.Message)
			}
		}
	}
	if !found {
		t.Error("no G-606 on the line monitor")
	}
}

// watchedCase is a Cisco router to NEC IX whose line monitor watches a
// port that 新旧対照表（ポート） does not carry over.
func watchedCase(t *testing.T, newModel string) *Env {
	t.Helper()
	old := `version 15.9
service timestamps debug datetime msec
hostname rt-w01
!
track 1 interface GigabitEthernet0/2 line-protocol
!
interface GigabitEthernet0/0
 ip address 203.0.113.2 255.255.255.252
!
interface GigabitEthernet0/1
 ip address 192.0.2.2 255.255.255.0
 standby 10 ip 192.0.2.1
 standby 10 track 1 decrement 20
!
interface GigabitEthernet0/2
 ip address 198.51.100.1 255.255.255.0
!
end
`
	e := newCase(t, map[string]string{"input/old/rt-w01.txt": old})
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-w01", "新ホスト名", "ix-w01")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-w01", "新メーカー", "nec_ix")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-w01", "新機種", newModel)
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	for o, n := range map[string]string{
		"GigabitEthernet0/0": "GigaEthernet0.0",
		"GigabitEthernet0/1": "GigaEthernet2.0",
		"GigabitEthernet0/2": "-",
	} {
		setCell(t, e, "新旧対照表（ポート）", "旧 IF 名", o, "新 IF 名", n)
	}
	if _, err := e.MakeBook("old", false, at); err != nil {
		t.Fatal(err)
	}
	return e
}
