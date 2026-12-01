package ui

import (
	"strings"
	"testing"
)

// The findings of the mapping are picked and approved together, with no
// reason and no name (spec 14.22.10).
func TestApproveMigrationMany(t *testing.T) {
	s, _ := newSession(t, map[string]string{"input/old/rt-a01.txt": sample(t, "cisco_ios")})
	if _, err := s.Import("old"); err != nil {
		t.Fatal(err)
	}
	m, err := s.Mapping()
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, f := range m.Findings {
		if f.State == "open" {
			keys = append(keys, f.Key)
		}
	}
	if len(keys) == 0 {
		t.Fatal("no finding to approve")
	}
	if _, err := s.ApproveMigrationMany(MigMapping, nil, "", ""); err == nil {
		t.Error("nothing picked was taken")
	}
	// Another screen shows its findings meanwhile (review E2): the mapping
	// still approves from its own list, the first one alone and the rest
	// together.
	if _, err := s.Compare("old", "book"); err != nil {
		t.Fatal(err)
	}
	if msg, err := s.ApproveMigration(MigMapping, keys[0], "", "", ""); err != nil || !strings.Contains(msg, "承認しました") {
		t.Fatalf("approve one after another screen = %q, %v", msg, err)
	}
	if _, err := s.ApproveMigration(MigLogs+"load", keys[0], "", "", ""); err != errGone {
		t.Errorf("a screen that showed nothing has no such finding: %v", err)
	}
	msg, err := s.ApproveMigrationMany(MigMapping, keys, "", "")
	if err != nil || !strings.Contains(msg, "件を承認しました") {
		t.Fatalf("approve = %q, %v", msg, err)
	}
	if m, err = s.Mapping(); err != nil {
		t.Fatal(err)
	}
	for _, f := range m.Findings {
		if f.State == "open" {
			t.Errorf("left open: %+v", f)
		} else if f.Reason != "（理由なし）" {
			t.Errorf("reason shown: %q", f.Reason)
		}
	}
}
