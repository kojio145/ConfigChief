package pack

import (
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/kojio145/configchief/internal/schemas"
)

// withRules gives the folder of the pack of testdata/lint with a rules.yaml.
func withRules(t *testing.T, rules string) fs.FS {
	t.Helper()
	m := fstest.MapFS{}
	base := os.DirFS("testdata/lint")
	err := fs.WalkDir(base, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(base, name)
		m[name] = &fstest.MapFile{Data: data}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	m["rules.yaml"] = &fstest.MapFile{Data: []byte(rules)}
	return m
}

func basicProblems(t *testing.T, rules string) []string {
	t.Helper()
	sc, err := schemas.Load()
	if err != nil {
		t.Fatal(err)
	}
	p, err := Load(withRules(t, rules))
	if err != nil {
		t.Fatalf("pack: %v", err)
	}
	if string(p.BasicRules) != rules {
		t.Fatalf("rules.yaml is not kept: %q", p.BasicRules)
	}
	var out []string
	for _, s := range Lint(p, sc).Problems {
		if strings.HasPrefix(s, "rules.yaml") {
			out = append(out, s)
		}
	}
	return out
}

// rules.yaml (appendix C 4.7) is kept as it was read, and the check of the
// pack tells what is wrong with it.
func TestBasicRulesLint(t *testing.T) {
	ok := `rules:
  - id: B-901
    title: SSH の版 2
    severity: warning
    devices: "vendor:lint_pack"
    require_line: '^ip ssh version 2$'
    note: 'A public guide, chapter 1.'
`
	// "lint_pack" stands for the ID of the pack of testdata/lint.
	p, _ := lintOf(t, "testdata/lint")
	ok = strings.ReplaceAll(ok, "lint_pack", p.ID)
	if got := basicProblems(t, ok); len(got) != 0 {
		t.Errorf("a right rules.yaml: %q", got)
	}
	if p.BasicRules != nil {
		t.Errorf("a pack without rules.yaml has %q", p.BasicRules)
	}

	bad := strings.ReplaceAll(`rules:
  - id: B-911
    title: 正規表現が読めない
    severity: warning
    devices: "vendor:lint_pack"
    forbid_line: '^ip ssh ('
    note: 'A public guide.'
  - id: B-912
    title: 根拠がない
    severity: warning
    devices: "vendor:lint_pack"
    require_line: '^service password-encryption$'
  - id: B-913
    title: ほかの機器に当てている
    severity: warning
    devices: "*"
    require_line: '^service password-encryption$'
    note: 'A public guide.'
  - id: B-914
    title: 表のルール
    severity: warning
    devices: "vendor:lint_pack"
    expr: "row.name != ''"
    table: interfaces
    note: 'A public guide.'
  - id: B-915
    title: 知らない項目
    severity: warning
    devices: "vendor:lint_pack"
    require_line: '^hostname '
    source: 'A public guide.'
  - id: B-916
    title: 重さがない
    devices: "vendor:lint_pack"
    require_line: '^hostname '
    note: 'A public guide.'
`, "lint_pack", p.ID)
	got := strings.Join(basicProblems(t, bad), "\n")
	for _, want := range []string{"行目: 「source」という名前の設定はありません", "rules.yaml"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	// Without the unknown field, every other fault is named.
	bad = strings.Replace(bad, "    source: 'A public guide.'\n", "    note: 'A public guide.'\n", 1)
	got = strings.Join(basicProblems(t, bad), "\n")
	for _, want := range []string{
		"B-911: forbid_line の正規表現を読めません",
		"B-912: note に、根拠の公開資料",
		"B-913: devices は「vendor:" + p.ID + "」だけを書きます",
		"B-914: 同梱の基本ルールは、行のルール",
		"B-916: severity が要ります",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "B-915") {
		t.Errorf("a right rule is named:\n%s", got)
	}
}

// A rule of a pack must have an ID of the bundled rules.
func TestBasicRulesID(t *testing.T) {
	p, _ := lintOf(t, "testdata/lint")
	got := strings.Join(basicProblems(t, `rules:
  - id: P-001
    title: 案件の形の ID
    severity: warning
    devices: "vendor:`+p.ID+`"
    require_line: '^hostname '
    note: 'A public guide.'
`), "\n")
	if !strings.Contains(got, "P-001") {
		t.Errorf("an ID not of the bundled rules is not named: %q", got)
	}
}
