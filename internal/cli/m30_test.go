package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/project"
)

// A case that is only read gets no line in state/log.txt from a command
// either, as in the window (spec 14.31.7).
func TestCaseOnlyReadKeepsItsLog(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "case")
	if code, _, errOut := do("init", dir); code != 0 {
		t.Fatalf("init = %d: %s", code, errOut)
	}
	put(t, filepath.Join(dir, "input", "old", "rt-a01.txt"), sample(t, "cisco_ios"))
	put(t, filepath.Join(dir, "fill", "wan.txt"), "hostname {{hostname}}\n")
	was := Version
	Version = "1.2.0"
	defer func() { Version = was }()
	// A case this version may write: the commands that read write the log.
	for _, args := range [][]string{{"compare", "--a", "old", "--b", "old"}, {"export", "--what", "unhandled"}} {
		do(append([]string{args[0], "--project", dir}, args[1:]...)...)
	}
	logged := false
	for _, l := range strings.Split(tree(t, dir), "\n") {
		logged = logged || strings.HasPrefix(l, "state/log.txt ")
	}
	if !logged {
		t.Skip("no command that only reads writes the log any more")
	}
	put(t, filepath.Join(dir, project.ToolFile), "version: 9.0.0\n")
	before := tree(t, dir)
	for _, args := range [][]string{{"judge"}, {"judge", "--all"}, {"fill", "--list"}, {"fill", "--template", "wan"}, {"sites", "--source", "old"}, {"compare", "--a", "old", "--b", "old"}, {"export", "--what", "unhandled"}} {
		args = append([]string{args[0], "--project", dir}, args[1:]...)
		if code, out, errOut := do(args...); strings.Contains(errOut, "v9.0.0") {
			t.Errorf("%v does not run = %d: %s%s", args, code, out, errOut)
		}
	}
	for _, l := range strings.Split(tree(t, dir), "\n") {
		if !strings.Contains(before, l+"\n") && !strings.HasPrefix(l, "out/") {
			t.Errorf("a command that only reads wrote: %s", l)
		}
	}
}

// A state file of 0 bytes is told by every command that opens the case.
func TestEmptyStateFileIsTold(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "case")
	if code, _, errOut := do("init", dir); code != 0 {
		t.Fatalf("init = %d: %s", code, errOut)
	}
	put(t, filepath.Join(dir, "state", "approvals.yaml"), "")
	_, out, _ := do("judge", "--project", dir)
	if !strings.Contains(out, "注意: state/approvals.yaml が空（中身が 0 バイト）です。承認は、ないものとして読みました") {
		t.Errorf("out = %s", out)
	}
}
