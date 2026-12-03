package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// "pack test" names what is wrong with rules.yaml, the rules bundled with
// the pack (appendix C 4.7), and fails.
func TestPackTestBasicRules(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"pack.yaml", "lexicon.yaml", "defaults.yaml", "import/10_rules.yaml"} {
		data, err := os.ReadFile(filepath.Join("..", "pack", "testdata", "lint", filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(dir, filepath.FromSlash(name)), string(data))
	}
	put(t, filepath.Join(dir, "rules.yaml"), "rules:\n  - id: B-901\n    title: 読めない正規表現\n    severity: warning\n    forbid_line: '^ip ('\n    note: 'A public guide.'\n")
	code, out, _ := do("pack", "test", dir)
	if code != 1 {
		t.Errorf("code %d", code)
	}
	wants(t, "pack test", out, "誤り: rules.yaml の B-901: forbid_line の正規表現を読めません")
	if strings.Count(out, "rules.yaml の B-901") != 1 {
		t.Errorf("the faults of rules.yaml:\n%s", out)
	}
}
