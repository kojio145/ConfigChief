package cli

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/packs"
	"github.com/kojio145/configchief/internal/project"
)

// The whole usage: every command with a line of what it does, one way to
// call a value, and three examples at the end.
func TestUsage(t *testing.T) {
	code, out, errOut := do("help")
	if code != 0 || errOut != "" {
		t.Fatalf("help = %d: %s", code, errOut)
	}
	wants(t, "help", out, "使い方:", "<コマンド> --help", "init: 案件フォルダを作ります", "終了コード: 0 = ")
	for _, old := range []string{"usage:", "<dir>", "<hostname>", "<機器>", "<fileA>", "<packdir>", "指紋", "...", "かたまり"} {
		if strings.Contains(out, old) {
			t.Errorf("the usage still says %q", old)
		}
	}
	at := strings.Index(out, "\n例:\n")
	if at < 0 {
		t.Fatalf("no examples:\n%s", out)
	}
	var examples []string
	for _, l := range strings.Split(out[at:], "\n") {
		if f := strings.Fields(l); len(f) > 1 && f[0] == exe {
			examples = append(examples, f[1])
		}
	}
	if strings.Join(examples, " ") != "init import generate" {
		t.Errorf("the examples are of %v", examples)
	}
	// Every command is told of, and what is told of is a command.
	for _, c := range Commands {
		if !strings.HasPrefix(c, "-") && len(helpsOf(c)) == 0 {
			t.Errorf("the usage does not tell of %q", c)
		}
	}
	for _, h := range helps {
		if !IsCommand(strings.Fields(h.name)) || h.about == "" || len(h.forms) == 0 {
			t.Errorf("the help of %q", h.name)
		}
		if !strings.Contains(out, h.name+": "+h.about+"\n") {
			t.Errorf("the usage lacks the line of %q", h.name)
		}
	}
	// With no command at all the usage is the answer, as an error.
	if code, out, errOut := do(); code != 2 || out != "" || !strings.Contains(errOut, "使い方:") {
		t.Errorf("no arguments = %d: %s", code, errOut)
	}
}

// "<command> --help", "-h" and "help <command>" tell of that command alone:
// what it does, how it is written, examples.
func TestCommandHelp(t *testing.T) {
	for _, args := range [][]string{
		{"generate", "--help"}, {"generate", "-h"}, {"help", "generate"}, {"generate", "--project", "nowhere", "--help"},
	} {
		code, out, errOut := do(args...)
		if code != 0 || errOut != "" {
			t.Errorf("%v = %d: %s", args, code, errOut)
		}
		wants(t, fmt.Sprint(args), out,
			"generate: パラメータブックからコンフィグを生成し、チェックします",
			"  ConfigChief.exe generate --project <案件フォルダ> [--device <ホスト名>]\n",
			"説明:\n", "例:\n", `  ConfigChief.exe generate --project "projects\case-a"`+"\n")
		if strings.Contains(out, "ConfigChief.exe init") {
			t.Errorf("%v tells of another command:\n%s", args, out)
		}
	}
	// The two commands of "case", and one of them.
	_, out, _ := do("case", "--help")
	wants(t, "case --help", out, "case export: ", "case import: ")
	_, out, _ = do("help", "case", "import")
	if !strings.Contains(out, "case import: ") || strings.Contains(out, "case export: ") {
		t.Errorf("help case import:\n%s", out)
	}
	if code, _, errOut := do("help", "genrate"); code != 2 || !strings.Contains(errOut, "『generate』ではありませんか") {
		t.Errorf("help of a word that is no command = %d: %s", code, errOut)
	}
}

// Arguments that are wrong: the reason first, then how that command alone is
// written, then where the rest is. The exit code is 2 and nothing is done.
func TestWrongArguments(t *testing.T) {
	const noProject = "。--project を付けましたか"
	for _, c := range []struct {
		args []string
		why  string // the first line
		form string // a line of the usage that follows
	}{
		{[]string{"generate", "case-a"}, "『case-a』は何の値か分かりません。--project を付けましたか", "generate --project <案件フォルダ> [--device <ホスト名>]"},
		{[]string{"generate", "--project", "case-a", "rt-a01"}, "『rt-a01』は何の値か分かりません（値の前に、--to のような指定の名前を書きます）", "generate --project"},
		{[]string{"generate", "--bogus"}, "--bogus という指定はありません", "generate --project"},
		{[]string{"generate", "--project"}, "--project の後に値がありません", "generate --project"},
		{[]string{"generate", "-project", "case-a"}, "-project という指定はありません（指定の名前は --project のように、- を 2 つ付けて書きます）", "generate --project"},
		{[]string{"generate"}, "--project <案件フォルダ> を指定してください", "generate --project"},
		{[]string{"check", "--project", "case-a", "--device", "rt-a01"}, "--device という指定はありません", "check --project <案件フォルダ>"},
		{[]string{"import", "case-a"}, "『case-a』は何の値か分かりません" + noProject, "import --project <案件フォルダ> [--source old|new]"},
		{[]string{"init"}, "案件フォルダを書いてください", "init <案件フォルダ> --sample"},
		{[]string{"init", "case-a", "case-b"}, "『case-b』は何の値か分かりません（", "init <案件フォルダ> [--name <案件名>]"},
		{[]string{"init", "case-a", "--sample", "--name", "x"}, "--sample は、--name・--kind・--from と一緒には使えません", "init <案件フォルダ> --sample"},
		{[]string{"book", "--project", "case-a", "--new", "--replace"}, "--new は、--from・--replace と一緒には使えません", "book --project <案件フォルダ> --new"},
		{[]string{"compare", "--project", "case-a", "--a", "old"}, "--a と --b を指定してください（old・new・book のどれか）", "compare --project"},
		{[]string{"clone", "--project", "case-a", "--from", "rt-a01"}, "--from <複製する元のホスト名> と --to <新しいホスト名> を指定してください", "clone --project"},
		{[]string{"approve", "--project", "case-a", "x"}, "『x』は何の値か分かりません（", "approve --project <案件フォルダ> --finding <指摘 ID>"},
		{[]string{"judge", "x"}, "『x』は何の値か分かりません" + noProject, "judge --project"},
		{[]string{"customer", "--project", "case-a", "--sheet", "s"}, "--sheet は、--draft と一緒に使います", "customer --project <案件フォルダ> --draft"},
		{[]string{"customer", "--project", "case-a", "--draft", "a.xlsx", "--apply", "abcdef"}, "--draft・--apply・--apply-rule は、どれか 1 つだけ書きます", "customer --project"},
		{[]string{"fill", "--project", "case-a"}, "--list・--template・--draft のどれか 1 つを書いてください", "fill --project <案件フォルダ> --list"},
		{[]string{"case"}, "case の後に export か import を書いてください", "case import <ファイル> --to <親フォルダ>"},
		{[]string{"case", "exprt", "--project", "case-a"}, "『case exprt』というコマンドはありません。case の後は export か import です", "case export --project"},
		{[]string{"case", "export", "--project", "case-a"}, "--out <書き出すファイル> を指定してください", "case export --project"},
		{[]string{"case", "import", "--to", "projects"}, "書き出したファイル（.ccase）を書いてください", "case import <ファイル>"},
		{[]string{"case", "import", "a.ccase"}, "--to <案件を広げる親フォルダ> を指定してください", "case import <ファイル>"},
		{[]string{"export", "--project", "case-a"}, "--what を指定してください（sheet・peer・unhandled・delivery のどれか）", "export --project <案件フォルダ> --what sheet|peer"},
		{[]string{"export", "--project", "case-a", "--what", "zip"}, "--what に『zip』は書けません（sheet・peer・unhandled・delivery のどれか）", "export --project"},
		{[]string{"export", "--project", "case-a", "--what", "sheet", "--secrets", "hide"}, "--secrets に『hide』は書けません（show か mask）", "export --project"},
		{[]string{"export", "--project", "case-a", "--what", "sheet", "--revision", "2"}, "--revision・--summary・--by・--allow-unverified は、--what delivery と一緒に使います", "export --project"},
		{[]string{"export", "--project", "case-a", "--what", "delivery", "--source", "old"}, "--source は、--what unhandled と一緒に使います", "export --project"},
		{[]string{"export", "--project", "case-a", "--what", "unhandled", "--source", "logs"}, "--source に『logs』は書けません（old か new）", "export --project"},
		{[]string{"export", "--project", "case-a", "--what", "unhandled", "--secrets", "mask"}, "--secrets は、--what unhandled では使えません", "export --project"},
		{[]string{"logs", "case-a"}, "『case-a』は何の値か分かりません" + noProject, "logs --project <案件フォルダ>"},
		{[]string{"verify", "--all"}, "--all という指定はありません", "verify --project <案件フォルダ>"},
		{[]string{"sites", "case-a"}, "『case-a』は何の値か分かりません" + noProject, "sites --project"},
		{[]string{"diff", "a.txt"}, "比べるファイルを 2 つ書いてください", "diff <ファイルA> <ファイルB>"},
		{[]string{"diff", "a.txt", "b.txt", "c.txt"}, "『c.txt』は何の値か分かりません（", "diff --tree <ファイルA> <ファイルB>"},
		{[]string{"diff", "--tree", "a.txt"}, "比べるファイルを 2 つ書いてください", "diff --tree"},
		{[]string{"diff", "--tree", "--project", "case-a", "--a", "old"}, "--a と --b を指定してください（old・new・logs・generated か、フォルダ）", "diff --tree --project"},
		{[]string{"pack"}, "pack の後に test か columns を書いてください", "pack test <パックのフォルダ>"},
		{[]string{"pack", "test"}, "パックのフォルダを書いてください", "pack test <パックのフォルダ> [--lines] [--dump]"},
		{[]string{"pack", "test", "my_pack", "--line"}, "--line という指定はありません", "pack test"},
		{[]string{"pack", "columns"}, "パックのフォルダを書いてください", "pack columns <パックのフォルダ>"},
		{[]string{"version", "now"}, "『now』は何の値か分かりません（version には何も付けません）", "version"},
	} {
		code, out, errOut := do(c.args...)
		if code != 2 || out != "" {
			t.Errorf("%v = %d, stdout %q", c.args, code, out)
		}
		lines := strings.Split(strings.TrimRight(errOut, "\n"), "\n")
		if !strings.HasPrefix(lines[0], c.why) {
			t.Errorf("%v: the reason is %q, not %q", c.args, lines[0], c.why)
		}
		if len(lines) < 4 || lines[1] != "使い方:" || !strings.Contains(errOut, "  ConfigChief.exe "+c.form) {
			t.Errorf("%v: no usage of the command (%q):\n%s", c.args, c.form, errOut)
		}
		name := commandName(c.args)
		for _, l := range lines[2 : len(lines)-1] {
			if !strings.HasPrefix(l, "  ConfigChief.exe "+name) {
				t.Errorf("%v: a line that is not of %q: %q", c.args, name, l)
			}
		}
		if last := lines[len(lines)-1]; !strings.HasSuffix(last, "すべてのコマンドは ConfigChief.exe help") || !strings.Contains(last, name+" --help") {
			t.Errorf("%v: the last line is %q", c.args, last)
		}
		if len(lines) > 7 {
			t.Errorf("%v: %d lines:\n%s", c.args, len(lines), errOut)
		}
	}
	// Nothing was made on the way.
	for _, name := range []string{"case-a", "case-b", "a.ccase", "projects"} {
		if _, err := os.Stat(name); err == nil {
			t.Errorf("%s was made", name)
		}
	}
}

// A first word that is no command: one line, with the command it is near to.
func TestUnknownCommand(t *testing.T) {
	for word, want := range map[string]string{
		"chek":     "『chek』というコマンドはありません。『check』ではありませんか。一覧は ConfigChief.exe help\n",
		"imprt":    "『imprt』というコマンドはありません。『import』ではありませんか。一覧は ConfigChief.exe help\n",
		"Generate": "『Generate』というコマンドはありません。『generate』ではありませんか。一覧は ConfigChief.exe help\n",
		"--halp":   "『--halp』というコマンドはありません。『help』ではありませんか。一覧は ConfigChief.exe help\n",
		"deploy":   "『deploy』というコマンドはありません。一覧は ConfigChief.exe help\n",
		"foo":      "『foo』というコマンドはありません。一覧は ConfigChief.exe help\n",
	} {
		if code, out, errOut := do(word, "--project", "case-a"); code != 2 || out != "" || errOut != want {
			t.Errorf("%s = %d: %q", word, code, errOut)
		}
	}
}

// The hint of the next command can be pasted as it is: a path with a space
// is in quotes.
func TestNextCommandQuoted(t *testing.T) {
	plain := filepath.Join(t.TempDir(), "case-a")
	spaced := filepath.Join(t.TempDir(), "case a")
	_, out, _ := do("init", plain)
	wants(t, "init", out, "次に: ConfigChief.exe import --project "+plain+"\n")
	_, out, _ = do("init", spaced)
	wants(t, "init with a space", out, `次に: ConfigChief.exe import --project "`+spaced+`"`+"\n")
	_, out, _ = do("init", filepath.Join(t.TempDir(), "sample case"), "--sample")
	wants(t, "init --sample", out, `次に: ConfigChief.exe import --project "`)
	// Two files of one host name: the way to choose one.
	text := sample(t, "cisco_ios")
	put(t, filepath.Join(spaced, "input", "old", "a.txt"), text)
	put(t, filepath.Join(spaced, "input", "old", "b.txt"), text)
	_, out, _ = do("import", "--project", spaced)
	wants(t, "import", out, `選ぶには: ConfigChief.exe import --project "`+spaced+`" --source old --use <ファイル>`)
	for path, want := range map[string]string{`C:\work\case-a`: `C:\work\case-a`, `C:\work\a&b`: `"C:\work\a&b"`, `C:\work\東京 更改`: `"C:\work\東京 更改"`} {
		if got := quoted(path); got != want {
			t.Errorf("quoted(%s) = %s", path, got)
		}
	}
}

// "case export" does not write over a file that is there unless told to.
func TestCaseExportKeepsFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "case")
	if code, _, errOut := do("init", dir); code != 0 {
		t.Fatalf("init = %d: %s", code, errOut)
	}
	file := filepath.Join(t.TempDir(), "kept.ccase")
	put(t, file, "what was there")
	// With or without the ending, in whatever case of letters.
	for _, name := range []string{file, strings.TrimSuffix(file, ".ccase")} {
		code, out, errOut := do("case", "export", "--project", dir, "--out", name)
		if code != 2 || out != "" || errOut != file+" はすでにあります（--force で上書き）\n" {
			t.Errorf("export over a file = %d: %s%s", code, out, errOut)
		}
	}
	if data, _ := os.ReadFile(file); string(data) != "what was there" {
		t.Errorf("the file was written over: %q", data)
	}
	if code, out, errOut := do("case", "export", "--project", dir, "--out", file, "--force"); code != 0 || !strings.Contains(out, "に書き出しました") {
		t.Errorf("export --force = %d: %s%s", code, out, errOut)
	}
	if data, _ := os.ReadFile(file); string(data) == "what was there" || len(data) == 0 {
		t.Errorf("--force did not write the file")
	}
	// No file of the writing is left beside it.
	if list, _ := os.ReadDir(filepath.Dir(file)); len(list) != 1 {
		t.Errorf("%d files beside the written one", len(list))
	}
	// A folder that is not there, and a folder given for the file.
	if code, _, errOut := do("case", "export", "--project", dir, "--out", filepath.Join(filepath.Dir(file), "nowhere", "x")); code != 2 || !strings.Contains(errOut, "がありません。先にフォルダを作ってください") {
		t.Errorf("export into no folder = %d: %s", code, errOut)
	}
	sub := filepath.Join(filepath.Dir(file), "sub.ccase")
	os.Mkdir(sub, 0o755)
	if code, _, errOut := do("case", "export", "--project", dir, "--out", sub, "--force"); code != 2 || !strings.Contains(errOut, "はフォルダです") {
		t.Errorf("export onto a folder = %d: %s", code, errOut)
	}
	if code, _, errOut := do("case", "import", filepath.Join(filepath.Dir(file), "none.ccase"), "--to", t.TempDir()); code != 2 || !strings.Contains(errOut, "none.ccase を読めません（ありません）") {
		t.Errorf("import of no file = %d: %s", code, errOut)
	}
}

// A case used by a newer ConfigChief is only read (spec 14.8.3, 14.30.2):
// "import" does not write the book, and no other command that writes runs.
func TestNewerCaseIsOnlyRead(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "case")
	if code, _, errOut := do("init", dir); code != 0 {
		t.Fatalf("init = %d: %s", code, errOut)
	}
	put(t, filepath.Join(dir, "input", "old", "rt-a01.txt"), sample(t, "cisco_ios"))
	put(t, filepath.Join(dir, "fill", "wan.txt"), "interface GigabitEthernet0/0\n")
	put(t, filepath.Join(dir, project.ToolFile), "version: 9.0.0\n")
	was := Version
	Version = "1.2.0"
	defer func() { Version = was }()
	before := tree(t, dir)
	for _, args := range [][]string{
		{"import"}, {"import", "--use", "rt-a01.txt"}, {"import", "--source", "new"}, {"import", "--pack", "cisco_ios"},
		{"book"}, {"book", "--new"}, {"clone", "--from", "rt-a01", "--to", "rt-a02"}, {"generate"}, {"generate", "--delta", "old"}, {"check"},
		{"approve", "--remove", "a-0001"}, {"judge", "--group", "abcd", "--verdict", "hold", "--by", "admin"},
		{"customer"}, {"customer", "--draft", "a.xlsx"}, {"customer", "--apply", "abcdef"},
		{"fill", "--draft", "rt-a01.txt", "--device", "rt-a01"},
		{"export", "--what", "delivery", "--revision", "2"},
	} {
		args = append([]string{args[0], "--project", dir}, args[1:]...)
		code, out, errOut := do(args...)
		if code != 2 || !strings.Contains(errOut, "v9.0.0 で使われています") {
			t.Errorf("%v = %d: %s%s", args[2:], code, out, errOut)
		}
	}
	if after := tree(t, dir); after != before {
		t.Errorf("the case was written:\n%s\nbefore:\n%s", after, before)
	}
	// What only reads runs: nothing but out/ and the log is written.
	for _, args := range [][]string{{"judge"}, {"judge", "--all"}, {"fill", "--list"}, {"fill", "--template", "wan"}, {"sites", "--source", "old"}, {"compare", "--a", "old", "--b", "old"}, {"export", "--what", "unhandled"}} {
		args = append([]string{args[0], "--project", dir}, args[1:]...)
		if code, out, errOut := do(args...); strings.Contains(errOut, "v9.0.0") {
			t.Errorf("%v does not run = %d: %s%s", args, code, out, errOut)
		}
	}
	var changed []string
	for _, l := range strings.Split(tree(t, dir), "\n") {
		if !strings.Contains(before, l+"\n") && !strings.HasPrefix(l, "out/") && !strings.HasPrefix(l, "state/log.txt ") {
			changed = append(changed, l)
		}
	}
	if len(changed) > 0 {
		t.Errorf("a command that only reads wrote: %q", changed)
	}
}

// tree lists the files of a folder with their sizes.
func tree(t *testing.T, dir string) string {
	t.Helper()
	var list []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() == "inuse.lock" {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		list = append(list, fmt.Sprintf("%s %d", filepath.ToSlash(rel), info.Size()))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(list)
	return strings.Join(list, "\n") + "\n"
}

// "import" tells in one line which command of a terminal log it read.
func TestImportTellsLogCommand(t *testing.T) {
	fsys, err := packs.FS("cisco_ios")
	if err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile(fsys, "tests/import/log/input.txt")
	if err != nil {
		t.Fatal(err)
	}
	log := strings.ReplaceAll(string(data), "\r\n", "\n")
	at := 0
	for i, l := range strings.Split(log, "\n") {
		if strings.HasSuffix(l, "#show running-config") {
			at = i + 1
		}
	}
	if at == 0 {
		t.Fatal("the log of the pack has no show running-config")
	}
	dir := filepath.Join(t.TempDir(), "case")
	do("init", dir)
	put(t, filepath.Join(dir, "input", "old", "one.log"), log)
	_, out, errOut := do("import", "--project", dir)
	wants(t, "import of a log", out+errOut, fmt.Sprintf("    one.log: %d 行目の show running-config の出力を使いました\n", at))
	if strings.Contains(out, "端末ログとして読みました") {
		t.Errorf("the log is told of twice:\n%s", out)
	}
	// A configuration as a whole has no such line.
	put(t, filepath.Join(dir, "input", "new", "rt-a01.txt"), sample(t, "cisco_ios"))
	if _, out, _ = do("import", "--project", dir, "--source", "new"); strings.Contains(out, "の出力を使いました") {
		t.Errorf("a configuration is told of as a log:\n%s", out)
	}
	// Shown twice: the last one is used, and the line says so.
	lines := strings.Count(strings.TrimRight(log, "\n"), "\n") + 1
	put(t, filepath.Join(dir, "input", "old", "one.log"), strings.TrimRight(log, "\n")+"\n"+log)
	_, out, errOut = do("import", "--project", dir)
	wants(t, "import of a log with two", out+errOut,
		fmt.Sprintf("    one.log: %d 行目の show running-config の出力を使いました（設定を表示するコマンドは 2 回あり、その最後のものです）\n", lines+at))
}

// "fill --draft" lists the variables by name, the same each time.
func TestFillDraftOrder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "case")
	do("init", dir)
	put(t, filepath.Join(dir, "input", "old", "rt-a01.txt"), sample(t, "cisco_ios"))
	put(t, filepath.Join(dir, "input", "customer", "sites.csv"), "host,dns2,loopback,dns1,domain\nrt-a01,192.0.2.54,192.0.2.1,192.0.2.53,example.com\n")
	put(t, filepath.Join(dir, "vars", "sites.yaml"), "version: 1\nfile: sites.csv\nheader_row: 1\ndevice: {column: host}\nvars:\n  - {name: dns2, column: dns2}\n  - {name: loopback, column: loopback}\n  - {name: dns1, column: dns1}\n  - {name: domain, column: domain}\n")
	var first string
	for i := 0; i < 5; i++ {
		code, out, errOut := do("fill", "--project", dir, "--draft", "rt-a01.txt", "--device", "rt-a01", "--name", fmt.Sprintf("d%d", i))
		if code == 2 {
			t.Fatalf("draft = %d: %s", code, errOut)
		}
		var vars []string
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(l, "  {{") {
				vars = append(vars, l[4:strings.Index(l, "}}")])
			}
		}
		if len(vars) < 2 {
			t.Skipf("the draft has %d variables: the order cannot be seen", len(vars))
		}
		if !sort.StringsAreSorted(vars) {
			t.Fatalf("the variables are not by name: %q", vars)
		}
		if i == 0 {
			first = strings.Join(vars, "\n")
		} else if strings.Join(vars, "\n") != first {
			t.Fatalf("another list on run %d", i)
		}
	}
}

// The names of the two checks of the logs are the ones the screens use
// (spec 14.30.6), and "verify" tells what it read a log as.
func TestLogCheckTitles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "case")
	do("init", dir, "--kind", "new")
	cfg := "hostname rt-d01\n!\ninterface GigabitEthernet0/1\n description sample lan\n ip address 198.51.100.1 255.255.255.0\n!\nip route 0.0.0.0 0.0.0.0 198.51.100.254\n!\nend\n"
	put(t, filepath.Join(dir, "input", "new", "rt-d01.txt"), cfg)
	if code, _, errOut := do("book", "--project", dir, "--from", "new"); code == 2 {
		t.Fatalf("book = %d: %s", code, errOut)
	}
	log := "rt-d01#show running-config\n" + cfg + "rt-d01#show clock\n12:00:00.000 JST Mon Jan 5 2026\nrt-d01#show running-config\n" + cfg + "rt-d01#\n"
	put(t, filepath.Join(dir, "input", "logs", "rt-d01.log"), log)
	code, out, errOut := do("logs", "--project", dir)
	if code == 2 || !strings.HasPrefix(out, "検証機のログのチェック\n") {
		t.Errorf("logs = %d: %s%s", code, out, errOut)
	}
	code, out, errOut = do("verify", "--project", dir)
	if code == 2 || !strings.HasPrefix(out, "投入後の確認（投入後の設定とパラメータブック）\n") {
		t.Errorf("verify = %d: %s%s", code, out, errOut)
	}
	wants(t, "verify", out, "rt-d01.log: rt-d01（cisco_ios）を比べました\n    注意: 設定を表示するコマンドが 2 回あります")
	for _, old := range []string{"投入ログ", "反映確認"} {
		if strings.Contains(out, old) {
			t.Errorf("verify still says %q", old)
		}
	}
	// A log that shows the configuration once: one line tells which command
	// was read.
	put(t, filepath.Join(dir, "input", "logs", "rt-d01.log"), "rt-d01#show clock\n12:00:00.000 JST Mon Jan 5 2026\nrt-d01#show running-config\n"+cfg+"rt-d01#\n")
	_, out, _ = do("verify", "--project", dir)
	wants(t, "verify", out, "rt-d01.log: rt-d01（cisco_ios）を比べました\n    3 行目の show running-config の出力を使いました")
}
