package update

import (
	"os"
	"path/filepath"
	"testing"
)

// The downloaded exe takes the name of the running one, which goes to the
// folder old by the name of its version (no _2); Undo puts both back (spec
// 14.11.1).
func TestSwap(t *testing.T) {
	dir := t.TempDir()
	put := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	readText := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	running := put("ConfigChief.exe", "old")
	down := put("ConfigChief-v1.4.0.exe", "new")
	put("ConfigChief-v1.2.0.exe", "a copy of a person")
	sum, err := FileSHA256(down)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Swap(running, down, "00", "1.3.1"); err == nil {
		t.Error("a file that changed was put in")
	}
	if _, err := Swap(running, "", sum, "1.3.1"); err == nil {
		t.Error("nothing downloaded")
	}
	other := filepath.Join(t.TempDir(), "ConfigChief-v1.4.0.exe")
	if err := os.WriteFile(other, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Swap(running, other, sum, "1.3.1"); err == nil {
		t.Error("a file of another folder was put in")
	}
	if _, err := os.Stat(filepath.Join(dir, OldDir)); err == nil {
		t.Error("the folder old was made by a swap that was not done")
	}
	// A copy of the same version in old is replaced: no _2.
	if err := os.Mkdir(filepath.Join(dir, OldDir), 0o755); err != nil {
		t.Fatal(err)
	}
	put(filepath.Join(OldDir, "ConfigChief-v1.3.1.exe"), "the same version before")
	s, err := Swap(running, down, sum, "1.3.1")
	if err != nil {
		t.Fatal(err)
	}
	if s.Kept != filepath.Join(dir, OldDir, "ConfigChief-v1.3.1.exe") || s.Running != running || readText(running) != "new" || readText(s.Kept) != "old" {
		t.Fatalf("swapped = %+v", s)
	}
	if ents, _ := os.ReadDir(filepath.Join(dir, OldDir)); len(ents) != 1 {
		t.Errorf("old holds %d files", len(ents))
	}
	if readText(filepath.Join(dir, "ConfigChief-v1.2.0.exe")) != "a copy of a person" {
		t.Error("another file of the folder was touched")
	}
	if _, err := os.Stat(down); err == nil {
		t.Error("the downloaded file is still there by its name")
	}
	if err := s.Undo(); err != nil {
		t.Fatal(err)
	}
	if readText(running) != "old" || readText(down) != "new" {
		t.Error("undo")
	}
}

// The running exe named by its version (the downloaded file started as it
// was): the new one keeps its own name, which tells its version, and is the
// one to start; the old one goes to old (spec 14.11.1). Before, the new exe
// took the name of the old version and the old one stayed as _2.
func TestSwapVersionedName(t *testing.T) {
	dir := t.TempDir()
	put := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	running := put("ConfigChief-v1.6.0.exe", "old")
	down := put("ConfigChief-v1.6.2.exe", "new")
	sum, err := FileSHA256(down)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Swap(running, down, sum, "1.6.0")
	if err != nil {
		t.Fatal(err)
	}
	if s.Running != down || s.Kept != filepath.Join(dir, OldDir, "ConfigChief-v1.6.0.exe") {
		t.Fatalf("swapped = %+v", s)
	}
	if b, _ := os.ReadFile(down); string(b) != "new" {
		t.Error("the new exe")
	}
	if _, err := os.Stat(running); err == nil {
		t.Error("the old exe is still beside the new one")
	}
	ents, _ := os.ReadDir(dir)
	var names []string
	for _, e := range ents {
		names = append(names, e.Name())
	}
	if len(names) != 2 {
		t.Errorf("the folder holds %v", names)
	}
	if err := s.Undo(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(running); string(b) != "old" {
		t.Error("undo: the old exe")
	}
	if b, _ := os.ReadFile(down); string(b) != "new" {
		t.Error("undo: the new exe")
	}
}
