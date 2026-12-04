package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/ops"
)

// cmdCheckConfigs checks the new configurations of input/new at once,
// without a book (spec 14.35), or writes the template of the table of rules
// (appendix C 4.5).
func cmdCheckConfigs(args []string, out, errOut io.Writer) int {
	pos, val, on, err := options(args, []string{"--project", "--base", "--device", "--share", "--head"}, []string{"--rules-template", "--rules-draft"})
	if why := argsWhy(err, pos, 0, val["--project"] == ""); why != "" {
		return wrong(errOut, why)
	}
	if on["--rules-template"] && (val["--base"] != "" || val["--device"] != "") {
		return wrong(errOut, "--rules-template は、--base・--device と一緒には使えません")
	}
	if on["--rules-draft"] && (val["--base"] != "" || on["--rules-template"]) {
		return wrong(errOut, "--rules-draft は、--base・--rules-template と一緒には使えません")
	}
	if (val["--share"] != "" || val["--head"] != "") && !on["--rules-draft"] {
		return wrong(errOut, "--share・--head は、--rules-draft と一緒に使います")
	}
	opt := ops.ConfigCheckOptions{}
	if b := strings.TrimSpace(val["--base"]); b != "" {
		opt.BasesGiven = true
		if !strings.EqualFold(b, "none") {
			for _, x := range strings.Split(b, ",") {
				x = strings.ToLower(strings.TrimSpace(x))
				if x == "" {
					continue
				}
				if x == "none" {
					return wrong(errOut, "--base の none は、ほかの基準と一緒には書けません")
				}
				known := false
				for _, c := range ops.ConfigBases {
					known = known || c == x
				}
				if !known {
					return wrong(errOut, fmt.Sprintf("--base に『%s』は書けません（%s か none）", x, strings.Join(ops.ConfigBases, "・")))
				}
				opt.Bases = append(opt.Bases, x)
			}
		}
	}
	for _, d := range strings.Split(val["--device"], ",") {
		if d = strings.TrimSpace(d); d != "" {
			opt.Devices = append(opt.Devices, d)
		}
	}
	e, ok := openCase(val["--project"], out, errOut)
	if !ok {
		return 2
	}
	if on["--rules-template"] {
		path, err := e.WriteRulesTemplate(now())
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 2
		}
		fmt.Fprintf(out, "ルールの表のひな形を書きました: %s\n", path)
		return 0
	}
	if on["--rules-draft"] {
		share := 0
		if v := strings.TrimSpace(val["--share"]); v != "" {
			n, err := strconv.Atoi(strings.TrimSuffix(v, "%"))
			if err != nil || n < 1 || n > 100 {
				return wrong(errOut, "--share は 1〜100 の数で書いてください（"+v+"）")
			}
			share = n
		}
		head := 0
		if v := strings.TrimSpace(val["--head"]); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 || n > 16 {
				return wrong(errOut, "--head は 1〜16 の数で書いてください（"+v+"）")
			}
			head = n
		}
		d, err := e.WriteRulesDraft(ops.RulesDraftOptions{Share: share, Head: head, Devices: opt.Devices}, now())
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 2
		}
		fmt.Fprintf(out, "ルールの表の下書きを書きました: %s（%d 行。%d 台から）\n", d.Path, d.Rules, d.Devices)
		for _, n := range d.Notes {
			fmt.Fprintf(out, "  お知らせ: %s\n", n)
		}
		fmt.Fprintln(out, "Excel で開いて、要らない行を消す・重さを変える・行を足す、と直せます。次の check-configs から使います")
		return 0
	}
	o, err := e.ConfigCheck(opt, now())
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	printConfigCheck(out, o)
	if o.Left() > 0 {
		return 1
	}
	return 0
}

func printConfigCheck(out io.Writer, o *ops.ConfigCheckOutcome) {
	fail, chk, pass := o.Verdicts()
	fmt.Fprintf(out, "新規コンフィグのチェック: %d 台（不合格 %d 台・要確認 %d 台・合格 %d 台）\n", len(o.Devices), fail, chk, pass)
	for _, b := range o.Bases {
		switch {
		case b.Used:
			fmt.Fprintf(out, "  基準 %s: 使いました\n", ops.BaseTitle(b.Name))
		default:
			fmt.Fprintf(out, "  基準 %s: 使っていません（%s）\n", ops.BaseTitle(b.Name), b.Why)
		}
	}
	for _, f := range o.Whole {
		if f.Approval != nil || f.Severity == check.Info {
			continue
		}
		where := "案件全体"
		if f.Device != "" {
			where = f.Device
		}
		if f.At != "" {
			where += " " + f.At
		}
		fmt.Fprintf(out, "  %s %s %s: %s [%s]\n", check.SeverityTitle(f.Severity), f.RuleID, where, f.Message, f.Key)
	}
	shown := 0
	for _, d := range o.Devices {
		if d.Verdict != ops.VerdictFail {
			continue
		}
		if shown == shownFindings {
			fmt.Fprintf(out, "  …ほか %d 台（レポートに一覧があります）\n", fail-shown)
			break
		}
		shown++
		var cells []string
		for _, c := range ops.CheckCategories {
			if s := d.Signals[c.ID]; s.Errors+s.Warnings > 0 {
				cells = append(cells, c.Title+" "+s.Mark())
			}
		}
		fmt.Fprintf(out, "  不合格 %s（%s）: %s\n", d.Host, d.File, strings.Join(cells, "、"))
	}
	for _, s := range o.Notes {
		fmt.Fprintf(out, "  お知らせ: %s\n", s)
	}
	if len(o.Refused) > 0 {
		fmt.Fprintf(out, "  効いていない承認: %d 件（レポートの「承認」に理由があります）\n", len(o.Refused))
	}
	c := o.Count()
	fmt.Fprintf(out, "指摘: 未承認のエラー %d、未承認の警告 %d、承認済み %d、情報 %d\n", c.Errors, c.Warnings, c.Approved, c.Info)
	if o.Report.XLSX != "" {
		fmt.Fprintf(out, "レポート: %s\n          %s\n", o.Report.XLSX, o.Report.HTML)
	}
}
