// Package cli is the command line of ConfigChief (spec 15): it makes a case
// folder, imports configurations, makes the parameter book, compares,
// generates and checks, keeps the judgments of unhandled lines, and tests a
// vendor pack. The program of the window runs it when it is started with a
// command (see main.go of the root package).
package cli

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/kojio145/configchief/internal/errlog"
	"github.com/kojio145/configchief/internal/pack"
	"github.com/kojio145/configchief/internal/packtest"
	"github.com/kojio145/configchief/internal/project"
	"github.com/kojio145/configchief/internal/schemas"
)

// Version is the version the commands tell; the program sets it.
var Version = "0.0.0-dev"

// Commands are the first words that make an invocation a command. Anything
// else given to the program of the window is a case folder to open.
var Commands = []string{"version", "--version", "help", "--help", "-h", "init", "import", "book", "clone", "compare", "generate", "check", "check-configs",
	"approve", "judge", "customer", "fill", "case", "sites", "logs", "verify", "export", "diff", "pack"}

// IsCommand tells whether the arguments of the program are a command.
func IsCommand(args []string) bool {
	if len(args) == 0 {
		return false
	}
	for _, c := range Commands {
		if args[0] == c {
			return true
		}
	}
	return false
}

// Run gives the exit code: 0 = fine, 1 = something to look at, 2 = could not
// run (spec 15).
func Run(args []string, out, errOut io.Writer) (code int) {
	// An internal error ends the command with 2 and a record (spec 14.8.4).
	defer func() {
		if r := recover(); r != nil {
			errlog.Version = Version
			fmt.Fprintln(errOut, errlog.Panic(strings.Join(head(args, 1), " "), r))
			code = 2
		}
		held.Release()
		held = nil
	}()
	current = commandName(args)
	writing = writesCase(args)
	if len(args) == 0 {
		fmt.Fprint(errOut, "ConfigChief "+Version+"\n"+usage())
		return 2
	}
	switch args[0] {
	case "help", "--help", "-h":
		if len(args) == 1 {
			fmt.Fprint(out, "ConfigChief "+Version+"\n"+usage())
			return 0
		}
		name := commandName(args[1:])
		if len(helpsOf(name)) == 0 {
			return unknownCommand(errOut, args[1])
		}
		fmt.Fprint(out, commandHelp(name))
		return 0
	case "version", "--version":
		if len(args) > 1 {
			return wrong(errOut, fmt.Sprintf("『%s』は何の値か分かりません（version には何も付けません）", args[1]))
		}
		fmt.Fprintln(out, "ConfigChief "+Version)
		return 0
	}
	if !IsCommand(args) {
		return unknownCommand(errOut, args[0])
	}
	// "<command> --help": what the command does, and examples.
	if hasArg(args[1:], "--help") || hasArg(args[1:], "-h") {
		fmt.Fprint(out, commandHelp(current))
		return 0
	}
	switch current {
	case "init":
		return cmdInit(args[1:], out, errOut)
	case "import":
		return cmdImport(args[1:], out, errOut)
	case "book":
		return cmdBook(args[1:], out, errOut)
	case "clone":
		return cmdClone(args[1:], out, errOut)
	case "compare":
		return cmdCompare(args[1:], out, errOut)
	case "generate":
		return cmdGenerate(args[1:], out, errOut)
	case "check":
		return cmdCheck(args[1:], out, errOut)
	case "check-configs":
		return cmdCheckConfigs(args[1:], out, errOut)
	case "approve":
		return cmdApprove(args[1:], out, errOut)
	case "judge":
		return cmdJudge(args[1:], out, errOut)
	case "customer":
		return cmdCustomer(args[1:], out, errOut)
	case "fill":
		return cmdFill(args[1:], out, errOut)
	case "case export":
		return cmdCaseExport(args[2:], out, errOut)
	case "case import":
		return cmdCaseImport(args[2:], out, errOut)
	case "sites":
		return cmdSites(args[1:], out, errOut)
	case "logs":
		return cmdLogs(args[1:], out, errOut)
	case "verify":
		return cmdVerify(args[1:], out, errOut)
	case "export":
		return cmdExport(args[1:], out, errOut)
	case "diff":
		return cmdDiff(args[1:], out, errOut)
	case "pack test":
		return packTest(args[2:], out, errOut)
	case "pack columns":
		return packColumns(args[2:], out, errOut)
	}
	// "case" or "pack" without the word that goes after it.
	words := strings.Join(subs[args[0]], " か ")
	if len(args) > 1 {
		return wrong(errOut, fmt.Sprintf("『%s %s』というコマンドはありません。%s の後は %s です", args[0], args[1], args[0], words))
	}
	return wrong(errOut, fmt.Sprintf("%s の後に %s を書いてください", args[0], words))
}

func loadPack(dir string, errOut io.Writer) (*pack.Pack, bool) {
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		fmt.Fprintf(errOut, "%s: パックのフォルダがありません\n", dir)
		return nil, false
	}
	p, err := pack.Load(os.DirFS(dir))
	if err != nil {
		fmt.Fprintf(errOut, "パックを読めません:\n%v\n", err)
		return nil, false
	}
	return p, true
}

// packTest checks a pack and runs the tests in its folder (appendix B 7, 8).
func packTest(args []string, out, errOut io.Writer) int {
	pos, _, on, err := options(args, nil, []string{"--lines", "--dump"})
	if why := argsWhy(err, pos, 1, false); why != "" {
		return wrong(errOut, why)
	}
	if len(pos) == 0 {
		return wrong(errOut, "パックのフォルダを書いてください")
	}
	dir, lines, dump := pos[0], on["--lines"], on["--dump"]
	p, ok := loadPack(dir, errOut)
	if !ok {
		return 2
	}
	fmt.Fprintf(out, "パック %s %s\n", p.ID, p.Version)
	for _, w := range p.Warnings {
		fmt.Fprintf(out, "  警告: %s\n", w)
	}
	sc, err := schemas.Load()
	if err != nil {
		fmt.Fprintf(errOut, "表の定義を読めません:\n%v\n", err)
		return 2
	}
	lint := pack.Lint(p, sc)
	for _, s := range lint.Problems {
		fmt.Fprintf(out, "  誤り: %s\n", s)
	}
	if len(lint.Valueless) > 0 {
		fmt.Fprintf(out, "  値を入れない規則 %d 件（README.md の一覧と見比べます）:\n", len(lint.Valueless))
		for _, s := range lint.Valueless {
			fmt.Fprintf(out, "    %s\n", s)
		}
	}
	cases, err := packtest.RunImport(p, sc, os.DirFS(dir))
	if err != nil {
		fmt.Fprintf(errOut, "試験を実行できません: %v\n", err)
		return 2
	}
	if len(cases) == 0 {
		fmt.Fprintln(out, "tests/import に試験がありません")
	}
	failed := len(lint.Problems)
	for _, c := range cases {
		fmt.Fprint(out, packtest.Report(c))
		if lines {
			fmt.Fprint(out, packtest.Lines(c))
		}
		if dump {
			fmt.Fprint(out, c.Result.Data.Dump())
		}
		if len(c.Failures) > 0 {
			failed++
		}
	}
	renders, err := packtest.RunRender(p, sc, os.DirFS(dir))
	if err != nil {
		fmt.Fprintf(errOut, "生成の試験を実行できません: %v\n", err)
		return 2
	}
	if len(p.Sections) > 0 && len(renders) == 0 {
		fmt.Fprintln(out, "tests/render に試験がありません")
	}
	for _, c := range renders {
		fmt.Fprint(out, packtest.ReportRender(c))
		if dump {
			fmt.Fprint(out, c.Output.Text)
		}
		if len(c.Failures) > 0 {
			failed++
		}
	}
	if failed > 0 {
		return 1
	}
	return 0
}

// packColumns lists the tables and columns a pack fills, for comparing with
// the table definitions.
func packColumns(args []string, out, errOut io.Writer) int {
	pos, _, _, err := options(args, nil, nil)
	if why := argsWhy(err, pos, 1, false); why != "" {
		return wrong(errOut, why)
	}
	if len(pos) == 0 {
		return wrong(errOut, "パックのフォルダを書いてください")
	}
	p, ok := loadPack(pos[0], errOut)
	if !ok {
		return 2
	}
	seen := map[string]bool{}
	var names []string
	for _, w := range p.Writes() {
		name := w.Table + "." + w.Column
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintln(out, n)
	}
	return 0
}

// writesCase tells whether the command of args writes the case beyond a new
// folder of out/ and the log (spec 14.8.3): a case used by a newer
// ConfigChief stops it. "import" writes the book, the files that were chosen
// and the mark of what was taken; "customer" keeps the marks of the lists.
func writesCase(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "import", "book", "clone", "generate", "check", "approve", "customer":
		return true
	case "judge": // the list writes nothing
		return hasArg(args, "--group") || hasArg(args, "--verdict")
	case "fill": // --template writes into out/ alone, the list nothing
		return hasArg(args, "--draft")
	case "export":
		return hasArg(args, "--revision")
	case "check-configs": // the check writes into out/ alone
		return hasArg(args, "--rules-template")
	}
	return false
}

// writing: the command that runs writes the case.
var writing bool

// held is the mark of the case the command has open (spec 14.8.2).
var held *project.Held

func hasArg(args []string, a string) bool {
	for _, x := range args {
		if x == a {
			return true
		}
	}
	return false
}

func head(args []string, n int) []string {
	if len(args) < n {
		return args
	}
	return args[:n]
}
