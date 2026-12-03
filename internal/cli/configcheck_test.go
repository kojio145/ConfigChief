package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// check-configs checks input/new without a book (spec 14.35): exit code 1
// while an error or a warning is left, 2 for wrong arguments and for a base
// that cannot be used.
func TestCheckConfigs(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sample-case")
	if code, _, errOut := do("init", dir, "--kind", "new"); code != 0 {
		t.Fatalf("init = %d: %s", code, errOut)
	}
	for _, n := range []string{"rt-a01", "rt-a02", "ix-a01"} {
		data, err := os.ReadFile(filepath.Join("..", "ops", "testdata", "newcheck", n+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(dir, "input", "new", n+".txt"), string(data))
	}
	// The bundled rules are left out: the counts below are of the rest.
	cfg, err := os.ReadFile(filepath.Join(dir, "project.yaml"))
	if err != nil || !strings.Contains(string(cfg), "disable: []") {
		t.Fatalf("project.yaml: %v", err)
	}
	put(t, filepath.Join(dir, "project.yaml"), strings.Replace(string(cfg), "disable: []", `disable: ["B-*"]`, 1))

	code, out, errOut := do("check-configs", "--project", dir)
	if code != 1 || errOut != "" {
		t.Fatalf("check-configs = %d: %s%s", code, out, errOut)
	}
	wants(t, "check-configs", out, "新規コンフィグのチェック: 3 台（不合格 1 台・要確認 0 台・合格 2 台）",
		"基準 パラメータブック: 使っていません（", "不合格 rt-a01（input/new/rt-a01.txt）: 読めない行 ▲1、値 ✕1、対向 ✕1", "指摘: 未承認のエラー 2、未承認の警告 1")
	if strings.Contains(out, "rt-a02（") {
		t.Errorf("a device that passed is listed:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "parameters.xlsx")); err == nil {
		t.Error("a book was written")
	}
	log, _ := os.ReadFile(filepath.Join(dir, "state", "log.txt"))
	if !strings.Contains(string(log), "check-configs: 3 台") {
		t.Errorf("the log:\n%s", log)
	}

	// One device that passes: nothing is left.
	if code, out, errOut := do("check-configs", "--project", dir, "--device", "rt-a02", "--base", "none"); code != 0 || !strings.Contains(out, "1 台（不合格 0 台・要確認 0 台・合格 1 台）") {
		t.Errorf("--device rt-a02 = %d: %s%s", code, out, errOut)
	}
	// A base that is not there, a device that is not there: 2.
	if code, _, errOut := do("check-configs", "--project", dir, "--base", "book"); code != 2 || !strings.Contains(errOut, "基準「パラメータブック」（book）は使えません") {
		t.Errorf("--base book = %d: %s", code, errOut)
	}
	if code, _, errOut := do("check-configs", "--project", dir, "--device", "rt-z99"); code != 2 || !strings.Contains(errOut, "rt-z99") {
		t.Errorf("--device rt-z99 = %d: %s", code, errOut)
	}
	// Wrong arguments: the reason and the usage of the command.
	for args, why := range map[string]string{
		"--base paper":                 "--base に『paper』は書けません",
		"--base none,book":             "--base の none は、ほかの基準と一緒には書けません",
		"--rules-template --base book": "--rules-template は、--base・--device と一緒には使えません",
		"extra":                        "『extra』は何の値か分かりません",
	} {
		a := append([]string{"check-configs", "--project", dir}, strings.Fields(args)...)
		code, out, errOut := do(a...)
		if code != 2 || out != "" || !strings.HasPrefix(errOut, why) || !strings.Contains(errOut, "ConfigChief.exe check-configs --project <案件フォルダ> --rules-template") {
			t.Errorf("%s = %d: %s", args, code, errOut)
		}
	}
	if code, out, _ := do("check-configs", "--help"); code != 0 || !strings.Contains(out, "check-configs: input/new の新規コンフィグを") || !strings.Contains(out, "--base は突き合わせる基準") {
		t.Errorf("--help = %d:\n%s", code, out)
	}
}
