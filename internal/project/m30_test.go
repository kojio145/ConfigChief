package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A state file that is there and holds nothing reads as "none", and the case
// says so (spec 14.31.7).
func TestEmptyStateFilesAreTold(t *testing.T) {
	dir := t.TempDir()
	p, err := Init(dir, "sample", "")
	if err != nil {
		t.Fatal(err)
	}
	if notes := p.EmptyState(); len(notes) != 0 {
		t.Fatalf("a new case: %q", notes)
	}
	os.MkdirAll(filepath.Join(dir, "state"), 0o755)
	for _, f := range []string{"approvals.yaml", "draft.yaml"} {
		if err := os.WriteFile(filepath.Join(dir, "state", f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Blanks alone are nothing too.
	os.WriteFile(filepath.Join(dir, "state", "judgments.yaml"), []byte("\r\n \n"), 0o644)
	// A file with something in it is not told.
	if err := p.SaveListFiles([]ListFile{{File: "input/customer/a.xlsx", SHA256: "00", At: "2026-01-02"}}); err != nil {
		t.Fatal(err)
	}
	notes := p.EmptyState()
	if len(notes) != 3 {
		t.Fatalf("notes = %q", notes)
	}
	for i, want := range []string{"state/approvals.yaml が空（中身が 0 バイト）です。承認は、ないものとして読みました", "state/judgments.yaml が空", "state/draft.yaml が空（中身が 0 バイト）です。表の編集の下書きは、"} {
		if !strings.Contains(notes[i], want) {
			t.Errorf("note %d = %q, want %q", i, notes[i], want)
		}
	}
	// They still read as none.
	if list, err := p.Approvals(); err != nil || len(list) != 0 {
		t.Errorf("approvals = %v %v", list, err)
	}
	// What the tool writes is never empty: an empty list is not told.
	if err := p.SaveApprovals(nil); err != nil {
		t.Fatal(err)
	}
	if notes := p.EmptyState(); len(notes) != 2 {
		t.Errorf("after a save: %q", notes)
	}
}
