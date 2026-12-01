package fsx

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteAtomic(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.yaml")
	if err := os.WriteFile(p, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteAtomic(p, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(p)
	if string(got) != "new" {
		t.Fatalf("got %q", got)
	}
	left, _ := os.ReadDir(dir)
	if len(left) != 1 {
		t.Fatalf("temporary files left: %d entries", len(left))
	}
	// A folder that is not there: an error, and nothing made.
	if err := WriteAtomic(filepath.Join(dir, "none", "b.yaml"), []byte("x"), 0o644); err == nil {
		t.Fatal("no error for a folder that is not there")
	}
}

func TestWhy(t *testing.T) {
	if Why(nil) != "" {
		t.Fatal("nil")
	}
	_, err := os.ReadFile(filepath.Join(t.TempDir(), "none.txt"))
	if got := Why(err); got != Missing {
		t.Fatalf("missing: %q", got)
	}
	if got := Why(errors.New("plain")); got != "plain" {
		t.Fatalf("plain: %q", got)
	}
	if InUse(err) {
		t.Fatal("a missing file is not in use")
	}
}
