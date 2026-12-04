package cli

import (
	"fmt"
	"io"
	"strings"
)

// exe is the name the usage calls the program by.
const exe = "ConfigChief.exe"

// help is what the usage says of one command (spec 15).
type help struct {
	name     string   // "init", "case export", "pack test"
	about    string   // one line
	forms    []string // the arguments of each way to write it
	notes    []string // told with "<command> --help"
	examples []string // without the name of the program
}

// The case folder of the examples.
const exCase = `"projects\case-a"`

var helps = []help{
	{"init", "案件フォルダを作ります", []string{
		"<案件フォルダ> [--name <案件名>] [--kind migration|new] [--from <設定を写す元の案件フォルダ>]",
		"<案件フォルダ> --sample",
	}, []string{
		"--name を省くと、フォルダの名前が案件名になります",
		"--kind は migration（更改。省いたとき）か new（新規構築）",
		"--from は、前の案件の設定（メーカーパック・ひな形・列の割り当てなど）を写します",
		"--sample は、架空の旧コンフィグが入った見本の案件を作ります",
	}, []string{
		"init " + exCase + " --kind migration",
		`init "projects\sample" --sample`,
	}},
	{"import", "input/old・input/new のコンフィグを取り込みます（old では、新旧対照表の案をパラメータブックに足します）", []string{
		"--project <案件フォルダ> [--source old|new] [--pack <ID>] [--use <ファイル>]",
	}, []string{
		"--source を省くと old",
		"--pack は、メーカーを判定できなかったファイルに使うメーカーパック",
		"--use は、同じホスト名のファイルが 2 つ以上あるときに取り込むファイル（input/old/a.txt の形か、ファイル名だけ）",
	}, []string{
		"import --project " + exCase,
		"import --project " + exCase + " --source new",
	}},
	{"book", "取り込んだコンフィグからパラメータブックを作ります（まだない行を足します）", []string{
		"--project <案件フォルダ> [--from old|new] [--replace]",
		"--project <案件フォルダ> --new",
	}, []string{
		"--from を省くと old（新旧対照表を当てて書きます）",
		"--replace は、設計データのシートを空にしてから書きます",
		"--new は、空のパラメータブックを作ります（新規構築）",
		"書く前のパラメータブックは state/backup に控えます",
	}, []string{
		"book --project " + exCase,
	}},
	{"clone", "1 台分の行を、新しいホスト名で複製します", []string{
		"--project <案件フォルダ> --from <ホスト名> --to <ホスト名>[,<ホスト名>…]",
	}, nil, []string{
		"clone --project " + exCase + " --from rt-a01 --to rt-a02,rt-a03",
	}},
	{"compare", "旧コンフィグ・新コンフィグ・パラメータブックのうち 2 つを比べます", []string{
		"--project <案件フォルダ> --a old|new|book --b old|new|book",
	}, []string{
		"old は、新旧対照表を当てた後の旧コンフィグです",
	}, []string{
		"compare --project " + exCase + " --a old --b book",
	}},
	{"generate", "パラメータブックからコンフィグを生成し、チェックします", []string{
		"--project <案件フォルダ> [--device <ホスト名>]",
		"--project <案件フォルダ> --delta old|new|logs [--device <ホスト名>[,<ホスト名>…]]",
	}, []string{
		"--device は、その 1 台だけ生成します（納品一式は、全機器で生成した後に作れます）",
		"--delta は、今のコンフィグ（input/old・new・logs）との差から、投入するコマンドを作ります",
	}, []string{
		"generate --project " + exCase,
		"generate --project " + exCase + " --delta old --device rt-a01",
	}},
	{"check", "チェックだけ行います（コンフィグは生成しません）", []string{
		"--project <案件フォルダ>",
	}, nil, []string{
		"check --project " + exCase,
	}},
	{"check-configs", "input/new の新規コンフィグを、パラメータブックを作らずにまとめてチェックします", []string{
		"--project <案件フォルダ> [--base book,old,customer,generated,samples|none] [--device <ホスト名>[,<ホスト名>…]]",
		"--project <案件フォルダ> --rules-template",
		"--project <案件フォルダ> --rules-draft [--share <割合>] [--head <文字数>] [--device <ホスト名>[,<ホスト名>…]]",
	}, []string{
		"--base は突き合わせる基準です（book = パラメータブック、old = 旧コンフィグ、customer = 外部一覧、generated = 生成元、samples = 見本コンフィグ）。省くと置いてあるもの全部、none は使いません",
		"--device は、結果に出す機器です（対向と、機器の間のルールは全台を見ます）",
		"--rules-template は、ルールの表のひな形 rules/rules.xlsx を書きます（あれば書きません）",
		"--rules-draft は、input/new のコンフィグの大半（--share。既定 80% 以上の台）に共通する行から、ルールの表の下書き rules/draft.xlsx を書きます（あれば書きません）。--head 2 のように書くと、メーカーに加えてホスト名の頭の文字ごと（rt…・sw…）にまとめて数え、ルールの対象もその名前（rt*）にします。--device で元にする台を絞れます",
		"パラメータブックは書きません。結果は out/<日時>/reports/config_check.xlsx と .html です",
	}, []string{
		"check-configs --project " + exCase,
		"check-configs --project " + exCase + " --base book --device rt-a01,rt-a02",
		"check-configs --project " + exCase + " --rules-draft --share 90 --head 2",
	}},
	{"approve", "指摘を承認します。承認を取り消します", []string{
		"--project <案件フォルダ> --finding <指摘 ID> --reason <理由> --by <名前>",
		"--project <案件フォルダ> --rule <ID> --devices <*|@グループ|ホスト名,…> [--table <表>] [--column <列>] --reason <理由> --by <名前>",
		"--project <案件フォルダ> --remove <承認の ID>",
	}, []string{
		"--finding の指摘 ID は、先頭の 6 字以上を書きます（generate・check の出力の [ ] の中、レポートの欄）",
		"--rule は、チェックの ID（V-101 など）と範囲で承認します",
		"--remove は、承認の ID（a-0001 の形）の承認を取り消します",
	}, []string{
		"approve --project " + exCase + ` --finding 3f9a1c --reason "検証で確認済み" --by "担当A"`,
		"approve --project " + exCase + " --remove a-0001",
	}},
	{"judge", "読めなかった行のまとまりを一覧にします。判定を付けます", []string{
		"--project <案件フォルダ> [--source old|new] [--all]",
		"--project <案件フォルダ> [--source old|new] --group <ID> --verdict manual|not_needed|hold|none [--devices <*|ホスト名,…>] [--reason <理由>] --by <名前>",
	}, []string{
		"一覧は、未判定と保留のまとまりだけを出します（--all ですべて）。何も書きません",
		"--verdict は manual（追加コンフィグで書く）・not_needed（要らない。--reason が要ります）・hold（保留）・none（取り消し）",
		"--group の ID は、先頭の何字かだけでもかまいません",
	}, []string{
		"judge --project " + exCase,
		"judge --project " + exCase + " --group 5c2e --verdict manual --by 担当A",
	}},
	{"customer", "外部一覧を読み、パラメータブックと比べます", []string{
		"--project <案件フォルダ>",
		"--project <案件フォルダ> --draft <一覧のファイル名> [--sheet <シート名>]",
		"--project <案件フォルダ> --apply <指摘 ID>[,<指摘 ID>…]",
		"--project <案件フォルダ> --apply-rule S-501|S-503 [--devices <*|@グループ|ホスト名,…>]",
	}, []string{
		"--draft は、input/customer の一覧から、列の割り当てファイルの下書きを mappings に作ります",
		"--apply・--apply-rule は、選んだ指摘の値をパラメータブックに反映します",
	}, []string{
		"customer --project " + exCase,
		"customer --project " + exCase + " --draft hosts.xlsx",
	}},
	{"fill", "ひな形に値を差し込み、機器ごとのファイルを作ります", []string{
		"--project <案件フォルダ> --list",
		"--project <案件フォルダ> --template <名前> [--diff old|new|logs] [--device <ホスト名>[,<ホスト名>…]]",
		"--project <案件フォルダ> --draft <コンフィグのファイル> --device <ホスト名> [--name <ひな形の名前>]",
	}, []string{
		"--list は、ひな形と変数ルールの一覧を出します（何も書きません）",
		"--template は、fill の中のひな形の名前（.txt は省けます）。--diff を付けると、今のコンフィグとの差から投入するコマンドを作ります",
		"--draft は、1 台のコンフィグから、ひな形の案を fill に作ります",
	}, []string{
		"fill --project " + exCase + " --list",
		"fill --project " + exCase + " --template ntp --device rt-a01,rt-a02",
	}},
	{"case export", "案件を 1 つのファイル（.ccase）に書き出します", []string{
		"--project <案件フォルダ> --out <ファイル> [--no-secrets] [--password-env <環境変数名>] [--force]",
	}, []string{
		"--no-secrets は、秘密の値を外して書き出します",
		"--password-env は、パスワードを入れた環境変数の名前（省くと暗号化しません）",
		"同じ名前のファイルがあれば止まります。--force で上書きします",
	}, []string{
		"case export --project " + exCase + ` --out "case-a.ccase" --no-secrets`,
	}},
	{"case import", "書き出したファイル（.ccase）を、親フォルダの下に案件として広げます", []string{
		"<ファイル> --to <親フォルダ> [--password-env <環境変数名>]",
	}, nil, []string{
		`case import "case-a.ccase" --to "projects"`,
	}},
	{"export", "納品用シート・相手に渡すパラメータ表・読めなかった行の持ち出し用レポート・納品一式を作ります", []string{
		"--project <案件フォルダ> --what sheet|peer [--secrets show|mask]",
		"--project <案件フォルダ> --what unhandled [--source old|new]",
		"--project <案件フォルダ> --what delivery [--secrets show|mask] [--allow-unverified] [--revision <版> [--summary <変更内容>] [--by <名前>]]",
	}, []string{
		"sheet = 納品用シート、peer = 相手に渡すパラメータ表、unhandled = 読めなかった行の持ち出し用レポート、delivery = 納品一式",
		"--secrets mask は、秘密の値を伏せます（省くと show）",
		"--allow-unverified は、未承認の指摘が残っていても納品一式を作ります",
	}, []string{
		"export --project " + exCase + " --what sheet --secrets mask",
		"export --project " + exCase + " --what delivery",
	}},
	{"logs", "検証機のログ（input/logs）から、機器に弾かれた行を探します", []string{
		"--project <案件フォルダ>",
	}, nil, []string{
		"logs --project " + exCase,
	}},
	{"verify", "投入後の確認をします（input/logs の投入後の設定と、パラメータブックから生成したコンフィグを比べます）", []string{
		"--project <案件フォルダ>",
	}, nil, []string{
		"verify --project " + exCase,
	}},
	{"sites", "機器を並べて、値の違いと外れ値を出します（多拠点の一覧）", []string{
		"--project <案件フォルダ> [--source book|old|new|logs]",
	}, []string{
		"--source を省くと book（パラメータブック）",
	}, []string{
		"sites --project " + exCase,
	}},
	{"diff", "コンフィグを比べます（--tree は階層を見て比べます）", []string{
		"<ファイルA> <ファイルB>",
		"--tree <ファイルA> <ファイルB> [--keep-stamps] [--keep-secrets]",
		"--tree --project <案件フォルダ> --a <old|new|logs|generated|フォルダ> --b <…> [--keep-stamps] [--keep-secrets]",
	}, []string{
		"--keep-stamps は、時刻の行も比べます。--keep-secrets は、証明書・暗号化値も比べます",
		"行の頭の印: -（A だけ）、+（B だけ）、~（変更）、>（順序）",
	}, []string{
		`diff "rt-a01_old.txt" "rt-a01_new.txt"`,
		"diff --tree --project " + exCase + " --a old --b generated",
	}},
	{"pack test", "メーカーパックを調べ、パックの中の試験を行います", []string{
		"<パックのフォルダ> [--lines] [--dump]",
	}, []string{
		"--lines は、行ごとの結果を出します。--dump は、取り込んだ表と生成したコンフィグを出します",
	}, []string{
		`pack test "projects\case-a\packs\my_pack"`,
	}},
	{"pack columns", "メーカーパックが値を入れる表と列を一覧にします", []string{
		"<パックのフォルダ>",
	}, nil, []string{
		`pack columns "projects\case-a\packs\my_pack"`,
	}},
	{"version", "版を出します", []string{""}, nil, nil},
	{"help", "使い方を出します（コマンドを付けると、そのコマンドの説明と例）", []string{"[<コマンド>]"}, nil, []string{"help generate"}},
}

// subs are the commands that take a second word.
var subs = map[string][]string{"case": {"export", "import"}, "pack": {"test", "columns"}}

// commandName gives the name the usage knows the command of args by: the
// first word, with the second for "case" and "pack" when it is one of theirs.
func commandName(args []string) string {
	if len(args) == 0 {
		return ""
	}
	if list, ok := subs[args[0]]; ok && len(args) > 1 {
		for _, s := range list {
			if args[1] == s {
				return args[0] + " " + s
			}
		}
	}
	return args[0]
}

// helpsOf gives the commands of a name: "case" gives both of its commands.
func helpsOf(name string) []help {
	var list []help
	for _, h := range helps {
		if h.name == name || strings.HasPrefix(h.name, name+" ") {
			list = append(list, h)
		}
	}
	return list
}

func formLines(h help) string {
	var sb strings.Builder
	for _, f := range h.forms {
		sb.WriteString(strings.TrimRight("  "+exe+" "+h.name+" "+f, " ") + "\n")
	}
	return sb.String()
}

// usage is the whole of the usage: every command with one line of what it
// does, and three examples at the end.
func usage() string {
	var sb strings.Builder
	sb.WriteString("使い方:\n")
	sb.WriteString("  " + exe + " [<案件フォルダ>]\n      画面を開きます\n")
	sb.WriteString("  " + exe + " <コマンド> …\n      窓を開かずに、下のコマンドを行います\n")
	sb.WriteString("  " + exe + " <コマンド> --help\n      そのコマンドの説明と例を出します\n")
	sb.WriteString("\nコマンド:\n")
	for _, h := range helps {
		sb.WriteString(h.name + ": " + h.about + "\n" + formLines(h))
	}
	sb.WriteString("\n例:\n")
	for _, x := range []string{"init " + exCase + " --kind migration", "import --project " + exCase, "generate --project " + exCase} {
		sb.WriteString("  " + exe + " " + x + "\n")
	}
	sb.WriteString("\n終了コード: 0 = 見るものなし、1 = 人が見るものが残っている、2 = 実行できなかった\n")
	return sb.String()
}

// commandHelp is what "<command> --help" tells: what the command does, how
// it is written, what its options mean, and examples.
func commandHelp(name string) string {
	var sb strings.Builder
	for i, h := range helpsOf(name) {
		if i > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(h.name + ": " + h.about + "\n\n使い方:\n" + formLines(h))
		if len(h.notes) > 0 {
			sb.WriteString("\n説明:\n")
			for _, n := range h.notes {
				sb.WriteString("  " + n + "\n")
			}
		}
		if len(h.examples) > 0 {
			sb.WriteString("\n例:\n")
			for _, x := range h.examples {
				sb.WriteString("  " + exe + " " + x + "\n")
			}
		}
	}
	return sb.String()
}

// current is the name of the command that runs, for wrong.
var current string

// wrong ends a command whose arguments are wrong (exit code 2): the reason,
// how that command alone is written, and where the rest is told.
func wrong(errOut io.Writer, why string) int {
	fmt.Fprintln(errOut, why)
	list := helpsOf(current)
	if len(list) == 0 {
		fmt.Fprintf(errOut, "コマンドの一覧は %s help\n", exe)
		return 2
	}
	fmt.Fprint(errOut, "使い方:\n")
	for _, h := range list {
		fmt.Fprint(errOut, formLines(h))
	}
	fmt.Fprintf(errOut, "説明と例は %s %s --help、すべてのコマンドは %s help\n", exe, current, exe)
	return 2
}

// argsWhy tells what is wrong with the arguments options read, "" when
// nothing is: err, or a value that stands where none is taken. want is the
// number of values without a name the command takes; project tells that the
// command takes --project and did not get it.
func argsWhy(err error, pos []string, want int, project bool) string {
	switch {
	case err != nil:
		return err.Error()
	case len(pos) > want && project:
		return fmt.Sprintf("『%s』は何の値か分かりません。--project を付けましたか", pos[want])
	case len(pos) > want:
		return fmt.Sprintf("『%s』は何の値か分かりません（値の前に、--to のような指定の名前を書きます）", pos[want])
	}
	return ""
}

// unknownCommand tells that the first word is no command, with the command
// it is nearest to when one is near.
func unknownCommand(errOut io.Writer, word string) int {
	msg := fmt.Sprintf("『%s』というコマンドはありません。", word)
	if near := nearest(word); near != "" {
		msg += fmt.Sprintf("『%s』ではありませんか。", near)
	}
	fmt.Fprintf(errOut, "%s一覧は %s help\n", msg, exe)
	return 2
}

// nearest gives the command a mistyped word is nearest to: at most two
// letters away, and at most a third of the command.
func nearest(word string) string {
	w := strings.ToLower(strings.TrimLeft(word, "-"))
	best, bestD := "", 3
	for _, c := range Commands {
		if strings.HasPrefix(c, "-") {
			continue
		}
		if d := distance(w, c); d < bestD && d*3 <= len(c) {
			best, bestD = c, d
		}
	}
	return best
}

// distance is the edit distance of two words.
func distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	row := make([]int, len(rb)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		prev := row[0]
		row[0] = i
		for j := 1; j <= len(rb); j++ {
			cur := row[j]
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			row[j] = min(row[j]+1, row[j-1]+1, prev+cost)
			prev = cur
		}
	}
	return row[len(rb)]
}

// quoted gives a path as it can be pasted into a terminal: in quotes when it
// holds a space or a letter the terminal reads as its own.
func quoted(path string) string {
	if path == "" || strings.ContainsAny(path, " \t　&()^;,=") {
		return `"` + path + `"`
	}
	return path
}
