package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The list of the cases tells the kind of each case and the day it was last
// written (spec 14.30.5), from the settings and one file of the case.
func TestPlaceTellsKindAndDay(t *testing.T) {
	s, place, _ := placeSession(t)
	if _, err := s.NewCase("rt-a01 の更改", "migration"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if _, err := s.NewCase("rt-b01 の新設", "new"); err != nil {
		t.Fatal(err)
	}
	v := s.Place()
	if len(v.Cases) != 2 {
		t.Fatalf("cases of %s: %+v", place, v.Cases)
	}
	kinds := map[string]string{}
	for _, c := range v.Cases {
		kinds[c.Name] = c.Kind
		st, err := os.Stat(filepath.Join(c.Dir, "project.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		// No book yet: the day the settings were written.
		if want := st.ModTime().Format("2006-01-02"); c.Wrote != want {
			t.Errorf("%s was written %q, want %q", c.Name, c.Wrote, want)
		}
	}
	if kinds["rt-a01 の更改"] != "更改" || kinds["rt-b01 の新設"] != "新規" {
		t.Errorf("kinds: %v", kinds)
	}
}

// A terminal log tells in the list of the files which command's output was
// taken as the configuration (spec 14.30.5); a configuration tells none.
func TestImportTellsLogCommand(t *testing.T) {
	s, _, _ := placeSession(t)
	h, err := s.NewCase("ログの取り込み", "migration")
	if err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(h.Case.Dir, "input", "old")
	plain := "hostname rt-a01\ninterface GigabitEthernet0/0\n ip address 192.0.2.1 255.255.255.0\n!\nend\n"
	logged := "rt-a02#terminal length 0\nrt-a02#show running-config\nBuilding configuration...\n\nCurrent configuration : 120 bytes\n!\nhostname rt-a02\n!\ninterface GigabitEthernet0/0\n ip address 192.0.2.2 255.255.255.0\n!\nend\n\nrt-a02#exit\n"
	for name, text := range map[string]string{"rt-a01.txt": plain, "rt-a02.log": logged} {
		if err := os.WriteFile(filepath.Join(old, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	v, err := s.Import("old")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range v.Files {
		got[filepath.Base(f.Path)] = f.LogCommand
	}
	if got["rt-a01.txt"] != "" {
		t.Errorf("a configuration tells a command: %q", got["rt-a01.txt"])
	}
	if !strings.Contains(got["rt-a02.log"], "show running-config") || !strings.Contains(got["rt-a02.log"], "行目") {
		t.Errorf("the command of the log: %q (files %+v)", got["rt-a02.log"], got)
	}
}
