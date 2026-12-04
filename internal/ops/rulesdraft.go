package ops

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/caserule"
	"github.com/kojio145/configchief/internal/fsx"
	"github.com/kojio145/configchief/internal/project"
)

// A draft of the table of rules made from the new configurations that are
// there (spec 14.38): the lines most devices of a vendor share are what the
// devices ought to have. A person takes rows away, changes their weight and
// adds rows in Excel; the table is read as any table of rules (appendix C
// 4.5).

// RulesDraft is where the draft is written, from the case folder.
const RulesDraft = "rules/draft.xlsx"

// DefaultDraftShare is the share of the devices of a vendor, in percent, a
// line is on to become a rule when none is given.
const DefaultDraftShare = 80

// maxDraftRules is the most rules a draft holds.
const maxDraftRules = 3000

// RulesDraftOptions is what a draft is asked for with.
type RulesDraftOptions struct {
	// Share is the percent of the devices of a vendor a line is on to
	// become a rule (1 to 100; 0 = DefaultDraftShare).
	Share int
	// Devices are the host names to make the draft from (none = all).
	Devices []string
	// Head puts the devices together by the first Head letters of their
	// host names as well as by vendor (0 = by vendor alone): routers and
	// switches of one vendor share few lines, "rt…" and "sw…" each share
	// many. The rules of such a group are for its host names ("rt*").
	Head int
}

// RulesDraftOutcome is what WriteRulesDraft did.
type RulesDraftOutcome struct {
	Path    string // from the case folder
	Rules   int    // the rows written
	Stopped int    // of them, the rows written as stopped (#D-…): a vendor of one device
	Devices int    // the devices the draft was made from
	Notes   []string
}

// draftLine is a line of a vendor with the devices it is on.
type draftLine struct {
	parent, text string
	hosts        map[string]bool
	order        int // the place of its first appearance
}

// WriteRulesDraft makes the draft of the table of rules from input/new and
// writes it to rules/draft.xlsx when there is none. The same files give the
// same draft: the lines are counted, nothing is guessed.
func (e *Env) WriteRulesDraft(opt RulesDraftOptions, now time.Time) (*RulesDraftOutcome, error) {
	share := opt.Share
	if share == 0 {
		share = DefaultDraftShare
	}
	if share < 1 || share > 100 {
		return nil, fmt.Errorf("割合は 1〜100（%%）で書いてください（%d）", opt.Share)
	}
	if opt.Head < 0 || opt.Head > 16 {
		return nil, fmt.Errorf("ホスト名の頭の文字数は 1〜16 で書いてください（%d）", opt.Head)
	}
	// group names the group of a device: its vendor, and the head of its
	// host name when asked for.
	headOf := func(host string) string {
		r := []rune(host)
		if opt.Head == 0 || len(r) <= opt.Head {
			return host
		}
		return string(r[:opt.Head])
	}
	group := func(pack, host string) string {
		if opt.Head == 0 {
			return pack
		}
		return pack + "\x00" + headOf(host)
	}
	// packsOfHead tells the vendors of all devices with a head, to know
	// whether "head*" names the devices of one vendor only.
	packsOfHead := map[string]map[string]bool{}
	path := e.Proj.Path(RulesDraft)
	if _, err := os.Stat(path); err == nil {
		return nil, fmt.Errorf("%s は既にあるため、書きませんでした（上書きしません）。作り直すときは、今のファイルの名前を変えるか消してから、もう一度実行してください", RulesDraft)
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("%s を確かめられません（%s）", RulesDraft, fsx.Why(err))
	}
	src, err := e.importSide("new", "")
	if err != nil {
		return nil, err
	}
	want := map[string]bool{}
	for _, h := range opt.Devices {
		if h = strings.TrimSpace(h); h != "" {
			want[h] = true
		}
	}
	out := &RulesDraftOutcome{Path: RulesDraft}
	// The devices by vendor, and the lines of each vendor.
	hostsOf := map[string][]string{}
	linesOf := map[string]map[string]*draftLine{}
	seq := 0
	found := map[string]bool{}
	for _, f := range src.Files {
		if f.Result == nil || f.Pack == "" {
			continue
		}
		host := f.Result.Device
		if packsOfHead[headOf(host)] == nil {
			packsOfHead[headOf(host)] = map[string]bool{}
		}
		packsOfHead[headOf(host)][f.Pack] = true
		if len(want) > 0 && !want[host] {
			continue
		}
		gk := group(f.Pack, host)
		found[host] = true
		data, err := os.ReadFile(e.Proj.Path(f.Path))
		if err != nil {
			return nil, fmt.Errorf("%s を読めません（%s）", f.Path, fsx.Why(err))
		}
		d := e.newDevice(f, project.Decode(data))
		hostsOf[gk] = append(hostsOf[gk], host)
		if linesOf[gk] == nil {
			linesOf[gk] = map[string]*draftLine{}
		}
		comment := func(body string) bool {
			if p := e.Packs[f.Pack]; p != nil {
				for _, pre := range p.Options.CommentPrefixes {
					if strings.HasPrefix(body, pre) {
						return true
					}
				}
			}
			return false
		}
		// The line each line hangs under, by the indentation (as the rules
		// of lines see a text; appendix C 4.2).
		type open struct {
			indent int
			body   string
		}
		var stack []open
		for i, l := range f.Result.Lines {
			if l.Outside {
				stack = nil
				continue
			}
			body := strings.TrimLeft(l.Text, " \t")
			indent := len(l.Text) - len(body)
			body = strings.TrimRight(body, " \t\r")
			if body == "" {
				continue
			}
			for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
				stack = stack[:len(stack)-1]
			}
			parent := ""
			if len(stack) > 0 {
				parent = stack[len(stack)-1].body
			}
			if comment(body) {
				continue
			}
			stack = append(stack, open{indent, body})
			// A line with a secret value is not written into a table of
			// rules; * and ? would mean something else there.
			if strings.TrimSpace(d.shown(i+1)) != body || strings.ContainsAny(body+parent, "*?") {
				continue
			}
			key := parent + "\x00" + body
			dl := linesOf[gk][key]
			if dl == nil {
				seq++
				dl = &draftLine{parent: parent, text: body, hosts: map[string]bool{}, order: seq}
				linesOf[gk][key] = dl
			}
			dl.hosts[host] = true
		}
	}
	var missing []string
	for h := range want {
		if !found[h] {
			missing = append(missing, h)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return nil, fmt.Errorf("input/new に、機器「%s」のコンフィグがありません", strings.Join(missing, "、"))
	}

	g := book.Grid{Name: caserule.SheetName, Notes: map[int]string{}, Choices: map[int][]string{}}
	place := map[string]int{}
	for i, c := range caserule.TableColumns {
		g.Header = append(g.Header, c.Heading)
		g.Notes[i] = c.Note
		place[c.Heading] = i
	}
	// Two columns the tool does not read (notes for the person).
	for _, h := range []struct{ name, note string }{
		{"ある台", "下書きを作ったときに、この行があった台の数（メモ。ツールは読みません）"},
		{"無い台", "下書きを作ったときに、この行が無かった台（10 台まで。メモ。ツールは読みません）"},
	} {
		place[h.name] = len(g.Header)
		g.Notes[len(g.Header)] = h.note
		g.Header = append(g.Header, h.name)
	}
	g.Choices[place["重さ"]] = caserule.Severities
	g.Choices[place["種類"]] = caserule.Kinds()
	g.Choices[place["書き方"]] = caserule.Matches
	g.Choices[place["範囲"]] = []string{caserule.ScopeCase, caserule.ScopeDevice}

	packs := make([]string, 0, len(hostsOf))
	for p := range hostsOf {
		packs = append(packs, p)
	}
	sort.Strings(packs)
	n := 0
	for _, gk := range packs {
		p, head, _ := strings.Cut(gk, "\x00")
		hosts := hostsOf[gk]
		sort.Strings(hosts)
		out.Devices += len(hosts)
		// Whom the rules of the group are for: the vendor; with heads, the
		// host names that begin so, or the devices by name when devices of
		// another vendor begin so too (or the head is a whole host name).
		target, name := "vendor:"+p, e.packTitle(p)
		if opt.Head > 0 {
			name = e.packTitle(p) + " の " + head + "…"
			if len(packsOfHead[head]) == 1 && len([]rune(head)) == opt.Head && !strings.ContainsAny(head, "*?,@:") {
				target = head + "*"
			} else {
				target = strings.Join(hosts, ",")
			}
		}
		var lines []*draftLine
		for _, dl := range linesOf[gk] {
			if len(dl.hosts)*100 >= share*len(hosts) {
				lines = append(lines, dl)
			}
		}
		sort.Slice(lines, func(a, b int) bool { return lines[a].order < lines[b].order })
		one := len(hosts) == 1
		if one && len(lines) > 0 {
			out.Notes = append(out.Notes, fmt.Sprintf("%s は 1 台（%s）だけのため、%d 行を止めた形（ID が # で始まる）で書きました。使う行の # を消してください", name, hosts[0], len(lines)))
		}
		for _, dl := range lines {
			n++
			if n > maxDraftRules {
				return nil, fmt.Errorf("下書きが %d 行を超えます。割合を上げるか、元にする台を絞ってください", maxDraftRules)
			}
			id := fmt.Sprintf("D-%04d", n)
			if one {
				id = "#" + id
				out.Stopped++
			}
			title := dl.text + " がある"
			if dl.parent != "" {
				title = dl.parent + " の下に " + dl.text + " がある"
			}
			var without []string
			for _, h := range hosts {
				if !dl.hosts[h] {
					without = append(without, h)
				}
			}
			if len(without) > 10 {
				without = append(without[:10], fmt.Sprintf("ほか %d 台", len(without)-10))
			}
			row := make([]string, len(g.Header))
			row[place["ID"]] = id
			row[place["題名"]] = title
			row[place["重さ"]] = "警告"
			row[place["対象の機器"]] = target
			row[place["種類"]] = caserule.Kinds()[0]
			row[place["文面"]] = dl.text
			row[place["書き方"]] = caserule.MatchExact
			row[place["親の行"]] = dl.parent
			row[place["ある台"]] = fmt.Sprintf("%d/%d 台", len(dl.hosts), len(hosts))
			row[place["無い台"]] = strings.Join(without, "、")
			g.Rows = append(g.Rows, row)
		}
	}
	out.Rules = len(g.Rows)
	if out.Rules == 0 {
		return nil, fmt.Errorf("ルールにできる行がありませんでした（%d 台。その行のある台が %d%% 以上の行を拾います）", out.Devices, share)
	}
	var buf bytes.Buffer
	if err := book.WriteGrids(&buf, []book.Grid{g}); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(e.Proj.Path("rules"), 0o755); err != nil {
		return nil, fmt.Errorf("rules を作れません（%s）", fsx.Why(err))
	}
	if err := fsx.WriteAtomic(path, buf.Bytes(), 0o644); err != nil {
		return nil, fmt.Errorf("%s を書けません（%s）", RulesDraft, fsx.Why(err))
	}
	e.Proj.Log(now, "rules-draft: %s に %d 行（%d 台から。割合 %d%%、ホスト名の頭 %d 文字）", RulesDraft, out.Rules, out.Devices, share, opt.Head)
	return out, nil
}
