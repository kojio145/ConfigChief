package project

import (
	"errors"
	"os"
	"strings"
	"syscall"
	"testing"
)

// "Close Excel" is said only for a book another program holds open; a book
// that cannot be written for another reason is told with that reason (spec
// 14.30.6).
func TestWriteBookSaysWhy(t *testing.T) {
	dir := t.TempDir()
	p, err := Init(dir, "case", "new")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.WriteBook([]byte("first")); err != nil {
		t.Fatal(err)
	}

	// Read-only: not a matter of Excel.
	if err := os.Chmod(p.BookPath(), 0o444); err != nil {
		t.Fatal(err)
	}
	err = p.WriteBook([]byte("second"))
	if err == nil || errors.Is(err, ErrBookOpen) || strings.Contains(err.Error(), "Excel で開いているので") || !strings.Contains(err.Error(), "読み取り専用") {
		t.Errorf("a read-only book: %v", err)
	}
	if err := p.BookWritable(); err == nil || errors.Is(err, ErrBookOpen) {
		t.Errorf("BookWritable of a read-only book: %v", err)
	}
	if err := os.Chmod(p.BookPath(), 0o644); err != nil {
		t.Fatal(err)
	}

	// Held open as Excel holds it: others may read, not write.
	name, err := syscall.UTF16PtrFromString(p.BookPath())
	if err != nil {
		t.Fatal(err)
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = p.WriteBook([]byte("third"))
	werr := p.BookWritable()
	syscall.CloseHandle(h)
	// The page waits for Excel on these words (frontend: EXCEL_OPEN).
	if !errors.Is(err, ErrBookOpen) || !strings.Contains(err.Error(), "Excel で閉じてから、もう一度押してください") || !strings.Contains(err.Error(), "を Excel で開いているので、書けません") {
		t.Errorf("a book held open: %v", err)
	}
	if !errors.Is(werr, ErrBookOpen) {
		t.Errorf("BookWritable of a book held open: %v", werr)
	}
	if data, _ := os.ReadFile(p.BookPath()); string(data) != "first" {
		t.Errorf("the book stays as it was: %q", data)
	}
	if err := p.WriteBook([]byte("fourth")); err != nil {
		t.Errorf("let go: %v", err)
	}
	entries, _ := os.ReadDir(dir)
	for _, ent := range entries {
		if strings.HasSuffix(ent.Name(), ".tmp") {
			t.Errorf("a temporary file is left: %s", ent.Name())
		}
	}
}

// The files of state/ are written through a temporary file: none is left,
// and what was there is replaced whole (spec 14.30.4).
func TestStateWrittenWhole(t *testing.T) {
	p, err := Init(t.TempDir(), "case", "new")
	if err != nil {
		t.Fatal(err)
	}
	for _, reason := range []string{"first", "second"} {
		if err := p.SaveApprovals([]Approval{{ID: "a-0001", Finding: "f", Reason: reason}}); err != nil {
			t.Fatal(err)
		}
	}
	list, err := p.Approvals()
	if err != nil || len(list) != 1 || list[0].Reason != "second" {
		t.Fatalf("%+v %v", list, err)
	}
	entries, _ := os.ReadDir(p.Path("state"))
	if len(entries) != 1 || entries[0].Name() != "approvals.yaml" {
		t.Errorf("state holds %v", entries)
	}
}
