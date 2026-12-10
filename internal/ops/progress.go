package ops

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/kojio145/configchief/internal/convert"
	"github.com/kojio145/configchief/internal/logscan"
	"github.com/kojio145/configchief/internal/project"
)

// The steps of a case, from the first file to the check after the
// configurations went in (spec 14.12.1). The home screen shows them in a
// row, and the first one left to do is the next step.

// Step states.
const (
	StepDone     = "done"     // nothing left to do
	StepTodo     = "todo"     // something to do, with a count
	StepWait     = "wait"     // not reached yet
	StepOptional = "optional" // a step a case may leave out
	StepCounting = "counting" // the count is not known yet
)

// Step is one step of a case.
type Step struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	State string `json:"state"`
	Note  string `json:"note"` // a short count ("3 行")
	Text  string `json:"text"` // what to do, in a sentence
	Page  string `json:"page"`
	Act   string `json:"act"`
}

// Progress is the steps of the case and the next thing to do.
type Progress struct {
	Steps []Step `json:"steps"`
	Next  *Next  `json:"next"`
}

// OpenCount is the count of the unhandled lines not judged or on hold, of
// the old and the new side. Known false: not counted (yet).
type OpenCount struct {
	Lines int
	Known bool
	// IfsOpen is the count of the findings M-406 (a new interface name not
	// decided) that are not approved; IfsKnown tells it was counted (spec
	// 14.23.4: rows approved as they are count as decided).
	IfsOpen  int
	IfsKnown bool
	// NewHosts are the new host names of the old devices that were read and
	// are carried over, and IfHosts those of them whose old device has an
	// interface (both only with IfsKnown): a row of the mapping whose old
	// device is not in input/old is not waited for.
	NewHosts, IfHosts []string
	// NoExtra is the count of the devices with lines judged "by hand" that no
	// extra configuration is for (M-402; spec 14.30.2).
	NoExtra int
	// Err tells why the count could not be made ("" = it could, or was not
	// tried yet).
	Err string
}

// CountOpen reads the configurations of both sides again and counts the
// unhandled lines that are not judged or on hold. Each side is imported
// once. It writes nothing.
func (e *Env) CountOpen() OpenCount {
	out := OpenCount{}
	for _, side := range []string{"old", "new"} {
		files, err := e.Proj.Inputs(side)
		if err != nil {
			return OpenCount{Err: err.Error()}
		}
		if len(files) == 0 {
			continue
		}
		src, err := e.importSide(side, "")
		if err != nil {
			return OpenCount{Err: err.Error()}
		}
		view, bk, applied := e.sideApplied(src)
		j, err := e.judging(src, view)
		if err != nil {
			return OpenCount{Err: err.Error()}
		}
		out.Lines += j.Open + j.Hold
		out.NoExtra += len(j.NoExtra)
		if applied == nil {
			continue
		}
		// The old side with a book: the mapping put on tells the rest.
		mig, err := e.verdicts(mappingFindings(applied), bk.Data)
		if err != nil {
			return OpenCount{Err: err.Error()}
		}
		out.IfsKnown = true
		for _, f := range mig.Items {
			if f.RuleID == "M-406" && f.Approval == nil {
				out.IfsOpen++
			}
		}
		for _, h := range applied.Hosts {
			out.NewHosts = append(out.NewHosts, h)
		}
		_, ifs := convert.Propose(src.Data, nil, bk.Devices)
		for _, m := range ifs {
			out.IfHosts = append(out.IfHosts, m.NewHost)
		}
		out.NewHosts, out.IfHosts = uniq(out.NewHosts), uniq(out.IfHosts)
		sort.Strings(out.NewHosts)
		sort.Strings(out.IfHosts)
	}
	out.Known = true
	return out
}

// ProgressMark is a mark of what the count of the unhandled lines depends
// on: the names, sizes and times of the inputs, the book, the judgments,
// the choices of the files and the packs of the case. The same mark, the
// same count (spec 14.12.1).
func (e *Env) ProgressMark() string {
	h := sha256.New()
	add := func(rel string) {
		_ = filepath.WalkDir(e.Proj.Path(rel), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			fmt.Fprintf(h, "%s|%d|%d|%v\n", path, info.Size(), info.ModTime().UnixNano(), d.IsDir())
			return nil
		})
	}
	for _, rel := range []string{"input/old", "input/new", "state/judgments.yaml", "state/approvals.yaml", "state/sources.yaml", "packs", "extra", "project.yaml"} {
		add(rel)
	}
	add(e.Proj.Config.Book)
	return hex.EncodeToString(h.Sum(nil))
}

// doneText is the next thing to do of a case whose steps are through.
const doneText = "ひととおり済みました"

// partialText tells that the last generation was of some devices only (spec
// 14.30.2).
const partialText = "前回は一部の機器だけ生成しました。「生成とチェック」を押してください"

// partial tells whether a record of a generation left devices out (another
// device was asked for).
func (f *snapFile) partial() bool {
	if f == nil {
		return false
	}
	for _, d := range f.Devices {
		if d.State == GenSkipped {
			return true
		}
	}
	return false
}

// Progress tells the steps of the case (spec 14.12.1). open is the count
// of the unhandled lines (CountOpen; it may not be known yet). It writes
// nothing.
//
// The sentences are one sentence and one thing to do, without the name of
// the screen and the number of the step: the band that shows them has both
// in its heading (spec 14.30.6).
func (e *Env) Progress(open OpenCount) (*Progress, error) {
	old, err := e.Proj.Inputs("old")
	if err != nil {
		return nil, err
	}
	_, bk, err := e.readBook()
	if err != nil {
		return nil, err
	}
	migration := e.Proj.Config.Kind != "new"
	p := &Progress{}
	add := func(s Step) { p.Steps = append(p.Steps, s) }
	counting := !open.Known && open.Err == ""

	// The steps up to the design data in the book.
	bookDone := false
	if migration {
		s := Step{ID: "old", Label: "旧コンフィグを置く", Page: "import", Act: "add-old"}
		if len(old) > 0 {
			s.State, s.Note = StepDone, fmt.Sprintf("%d ファイル", len(old))
		} else {
			s.State, s.Text = StepTodo, "旧コンフィグがまだありません。「ファイルを足す」で旧コンフィグを置いてください"
		}
		add(s)
		s = Step{ID: "import", Label: "取り込み", Page: "import", Act: "import-run"}
		switch {
		case bk != nil:
			s.State = StepDone
		case len(old) > 0:
			s.State, s.Text = StepTodo, fmt.Sprintf("旧コンフィグ %d ファイルを、まだ取り込んでいません。取り込んでください", len(old))
		default:
			s.State = StepWait
		}
		add(s)
		dev := Step{ID: "devices", Label: "新旧対照表（機器）", Page: "mapping", Act: "edit-devices", State: StepWait}
		ifs := Step{ID: "ifs", Label: "新旧対照表（ポート）", Page: "mapping", Act: "edit-ifs", State: StepWait}
		wr := Step{ID: "book", Label: "パラメータブックに書く", Page: "mapping", Act: "make-book", State: StepWait}
		if bk != nil {
			empty, hosts := 0, map[string]bool{}
			for _, d := range bk.Devices {
				if d.NewHost == "" && d.Note == "" && !d.Out {
					empty++
				}
			}
			for _, m := range bk.Ifs {
				hosts[m.NewHost] = true
			}
			// The devices whose new host name is decided. Once the old side
			// was read, only those whose old device is there: a row left in
			// the sheet for a file taken away is not waited for.
			var decided []string
			for _, d := range bk.Devices {
				if d.NewHost != "" && (!open.IfsKnown || has(open.NewHosts, d.NewHost)) {
					decided = append(decided, d.NewHost)
				}
			}
			decided = uniq(decided)
			// Those of them without a row of the ports. An old device with
			// no interface at all has none to wait for; whether it has one
			// is known once the old side was read.
			var noIfs []string
			for _, h := range decided {
				if !hosts[h] && (!open.IfsKnown || has(open.IfHosts, h)) {
					noIfs = append(noIfs, h)
				}
			}
			empties := 0
			for _, m := range bk.Ifs {
				if m.NewIf == "" {
					empties++
				}
			}
			// The rows approved as they are count as decided (spec 14.23.4).
			undecided := empties
			if open.IfsKnown && open.IfsOpen < undecided {
				undecided = open.IfsOpen
			}
			if empty > 0 {
				dev.State, dev.Note = StepTodo, fmt.Sprintf("%d 台", empty)
				dev.Text = fmt.Sprintf("新ホスト名が未決の機器が %d 台あります。新ホスト名・新メーカー・新機種を書いてください", empty)
			} else {
				dev.State = StepDone
			}
			switch {
			case empty > 0:
			case len(noIfs) > 0 && len(old) > 0 && counting:
				// Whether these devices have an interface is being read.
				ifs.State = StepCounting
			case len(noIfs) > 0 && len(old) > 0:
				ifs.State, ifs.Note, ifs.Act = StepTodo, fmt.Sprintf("%d 台", len(noIfs)), "propose-ifs"
				ifs.Text = fmt.Sprintf("新ホスト名を決めた %d 台に、ポートの行がまだありません。「案を作る」を押してください", len(noIfs))
			case undecided > 0:
				ifs.State, ifs.Note = StepTodo, fmt.Sprintf("%d 行", undecided)
				ifs.Text = fmt.Sprintf("新 IF が未決の行が %d 行あります。新 IF を選んでください", undecided)
			case empties > 0:
				// Every row left empty is approved as it is.
				ifs.State, ifs.Note = StepDone, "承認済み"
			default:
				ifs.State = StepDone
			}
			// Written only when every device decided is in the sheet of the
			// devices: a device added to the mapping later is not generated
			// until the book is written again (spec 14.30.2).
			inBook, rows := map[string]bool{}, 0
			if t := bk.Data.Tables["devices"]; t != nil {
				rows = len(t.Rows)
				for _, r := range t.Rows {
					inBook[r.Get("hostname")] = true
				}
			}
			missing := 0
			for _, h := range decided {
				if !inBook[h] {
					missing++
				}
			}
			switch {
			case len(old) == 0 || missing == 0:
				if rows > 0 {
					wr.State, bookDone = StepDone, true
				}
			case dev.State == StepDone && ifs.State == StepDone:
				wr.State, wr.Note = StepTodo, fmt.Sprintf("%d 台", missing)
				wr.Text = fmt.Sprintf("新ホスト名を決めた %d 台が、まだパラメータブックにありません。「パラメータブックに書く」を押してください", missing)
			}
		}
		add(dev)
		add(ifs)
		add(wr)
		j := Step{ID: "judge", Label: "読めなかった行", Page: "judge", State: StepWait}
		switch {
		case len(old) == 0 || bk == nil:
		case open.Err != "":
			// Told, not waited for: the count does not come by waiting.
			j.State, j.Note = StepTodo, "数えられません"
			j.Text = "読めなかった行を数えられませんでした（" + strings.TrimRight(open.Err, "。") + "）。原因を直してください"
		case !open.Known:
			j.State = StepCounting
		case open.Lines > 0:
			j.State, j.Note = StepTodo, fmt.Sprintf("%d 行", open.Lines)
			j.Text = fmt.Sprintf("読めなかった行が %d 行残っています。「追加コンフィグで書く」か「要らない」を付けてください", open.Lines)
		case open.NoExtra > 0:
			j.State, j.Note = StepTodo, fmt.Sprintf("%d 台", open.NoExtra)
			j.Text = fmt.Sprintf("「追加コンフィグで書く」と判定した %d 台に、追加コンフィグがまだありません。追加コンフィグを書いてください", open.NoExtra)
		default:
			j.State = StepDone
		}
		add(j)
	} else {
		s := Step{ID: "newbook", Label: "空のブックを作る", Page: "edit", Act: "new-book"}
		if bk != nil {
			s.State = StepDone
		} else {
			s.State, s.Text = StepTodo, "パラメータブックがまだありません。「空のブックを作る」を押してください"
		}
		add(s)
		s = Step{ID: "first", Label: "1 台目を書く", Page: "edit", Act: "edit-first", State: StepWait}
		if bk != nil {
			if t := bk.Data.Tables["devices"]; t != nil && len(t.Rows) > 0 {
				s.State, s.Note, bookDone = StepDone, fmt.Sprintf("%d 台", len(t.Rows)), true
			} else {
				s.State, s.Text = StepTodo, "機器がまだ 1 台もありません。「機器」のシートに 1 台目を書いてください"
			}
		}
		add(s)
	}

	// The steps from the generation on.
	snap, _, _ := e.lastSnapshot()
	genAt := e.lastSnapshotTime()
	gen := Step{ID: "generate", Label: "生成とチェック", Page: "result", Act: "generate", State: StepWait}
	fresh := false
	if bookDone {
		switch changed := e.changedSince(genAt); {
		case genAt.IsZero():
			gen.State, gen.Text = StepTodo, "コンフィグをまだ生成していません。「生成とチェック」を押してください"
		case changed != "":
			gen.State, gen.Note = StepTodo, "やり直し"
			gen.Text = changed + "が、最後の生成の後に変わりました。もう一度「生成とチェック」を押してください"
		case snap.partial():
			// One device only was generated: the rest is of before, or not
			// there (spec 14.30.2).
			gen.State, gen.Note, gen.Text = StepTodo, "やり直し", partialText
		default:
			gen.State, fresh = StepDone, true
		}
	}
	add(gen)
	fin := Step{ID: "findings", Label: "指摘を片付ける", Page: "result", Act: "findings", State: StepWait}
	if fresh {
		switch {
		case snap == nil || !snap.Counted:
			fin.State, fin.Text = StepTodo, "指摘をまだ確かめていません。値を直すか、承認してください"
		case snap.Errors+snap.Warnings > 0 && snap.BookNotes > 0:
			fin.State, fin.Note = StepTodo, fmt.Sprintf("%d 件", snap.Errors+snap.Warnings+snap.BookNotes)
			fin.Text = fmt.Sprintf("未承認の指摘 %d 件（エラー %d・警告 %d）と、パラメータブックの注意 %d 件があります。直すか、承認してください", snap.Errors+snap.Warnings, snap.Errors, snap.Warnings, snap.BookNotes)
		case snap.Errors+snap.Warnings > 0:
			fin.State, fin.Note = StepTodo, fmt.Sprintf("%d 件", snap.Errors+snap.Warnings)
			fin.Text = fmt.Sprintf("未承認の指摘が %d 件あります（エラー %d・警告 %d）。値を直すか、承認してください", snap.Errors+snap.Warnings, snap.Errors, snap.Warnings)
		case snap.BookNotes > 0:
			// What the book says cannot be approved: it is put right in the
			// book (spec 14.30.2).
			fin.State, fin.Note = StepTodo, fmt.Sprintf("注意 %d 件", snap.BookNotes)
			fin.Text = fmt.Sprintf("パラメータブックの注意 %d 件が残っています。パラメータブックを直してください", snap.BookNotes)
		default:
			fin.State = StepDone
		}
	}
	add(fin)

	// The log of a check device: no log is no step to do; a log newer than
	// its check is. A log taken after the work (it shows the whole
	// configuration and has no command of a configuration mode) is of the
	// check after the work, not of this step (spec 14.30.2).
	logs := Step{ID: "logs", Label: "検証機のログ", Page: "logs", Act: "logs-run", State: StepOptional}
	ver := Step{ID: "verify", Label: "投入後の確認", Page: "verify", Act: "verify", State: StepOptional}
	var work, after time.Time
	if fresh {
		work, after = e.logTimes()
		logs.Text = "任意: 検証機に 1 台分を流したら、端末ログを置いて「ログを調べる」を押してください"
		checked := e.newestReport("load_logs.xlsx")
		switch {
		case work.IsZero():
		case checked.IsZero() || work.After(checked):
			logs.State, logs.Text = StepTodo, "置いた端末ログを、まだ調べていません。「ログを調べる」を押してください"
		default:
			logs.State = StepDone
		}
	}
	add(logs)
	del := Step{ID: "deliver", Label: "納品物", Page: "deliver", Act: "make-delivery", State: StepWait}
	delivered := time.Time{}
	if fresh {
		delivered = e.newestDelivery()
		if !delivered.IsZero() && delivered.After(genAt) {
			del.State = StepDone
		} else {
			del.State, del.Text = StepTodo, "納品物をまだ作っていません。「納品一式を作る」を押してください"
		}
	}
	add(del)
	if del.State == StepDone {
		ver.Text = "任意: 投入の後に、設定全体を表示したログを置いて「ログとパラメータブックを比べる」を押してください"
		switch at := e.newestReport("verify.xlsx"); {
		case !after.IsZero() && (at.IsZero() || after.After(at)):
			// A log of after the work that was not compared yet.
			ver.State, ver.Text = StepTodo, "投入後のログを、まだ比べていません。「ログとパラメータブックを比べる」を押してください"
		case !at.IsZero() && at.After(delivered):
			ver.State = StepDone
		}
	}
	add(ver)

	// The next step: the draft of the table first, then the first step to
	// do; a step a case may leave out only when nothing else is left.
	if n := e.DraftCount(); n > 0 {
		p.Next = &Next{fmt.Sprintf("保存していない変更が %d 件あります。「保存」を押してください", n), "edit", "g-save"}
		return p, nil
	}
	for _, s := range p.Steps {
		if s.State == StepTodo {
			p.Next = &Next{s.Text, s.Page, s.Act}
			return p, nil
		}
		if s.State == StepCounting {
			p.Next = &Next{"旧コンフィグを読んで、残りを数えています…", "", ""}
			return p, nil
		}
	}
	for _, s := range p.Steps {
		if s.State == StepOptional && s.Text != "" {
			p.Next = &Next{s.Text, s.Page, s.Act}
			return p, nil
		}
	}
	if del.State == StepDone {
		p.Next = &Next{doneText, "", ""}
	}
	return p, nil
}

// logKind tells what a log of input/logs is: one taken after the work shows
// the whole configuration and has no command typed in a configuration mode.
type logKind struct {
	size  int64
	at    time.Time
	after bool
}

var (
	logKindMu sync.Mutex
	logKinds  = map[string]logKind{} // by path; kept while the file is the same
)

// afterLog tells whether a text is a log taken after the work.
func (e *Env) afterLog(text string) bool {
	shows, typedAny := false, false
	for _, id := range e.PackIDs {
		p := e.Packs[id]
		if p.Session == nil {
			continue
		}
		shows = shows || p.Session.Cut(text).Log
		typedAny = typedAny || len(typed(p, logscan.Scan(p.Session, p.Messages, text))) > 0
	}
	return shows && !typedAny
}

// logTimes gives the newest time of the logs of the work in input/logs, and
// of the logs taken after the work (zero = none). A file that cannot be
// read counts as a log of the work.
func (e *Env) logTimes() (work, after time.Time) {
	paths, err := e.Proj.Inputs("logs")
	if err != nil {
		return e.newestIn("input/logs"), time.Time{}
	}
	for _, rel := range paths {
		full := e.Proj.Path(rel)
		info, err := os.Stat(full)
		if err != nil {
			continue
		}
		logKindMu.Lock()
		k, ok := logKinds[full]
		logKindMu.Unlock()
		if !ok || k.size != info.Size() || !k.at.Equal(info.ModTime()) {
			k = logKind{size: info.Size(), at: info.ModTime()}
			if text, err := project.ReadText(full); err == nil {
				k.after = e.afterLog(text)
			}
			logKindMu.Lock()
			logKinds[full] = k
			logKindMu.Unlock()
		}
		switch {
		case k.after && k.at.After(after):
			after = k.at
		case !k.after && k.at.After(work):
			work = k.at
		}
	}
	return work, after
}

// changedSince tells what the generation depends on that changed after t
// ("" = nothing): the book, the approvals, the rules and settings of the
// case, the extra configurations, the packs of the case.
func (e *Env) changedSince(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	var what []string
	newer := func(rel string) bool {
		at := e.newestIn(rel)
		return !at.IsZero() && at.After(t)
	}
	if newer(e.Proj.Config.Book) {
		what = append(what, "パラメータブック")
	}
	if newer("state/approvals.yaml") {
		what = append(what, "承認")
	}
	if newer("project.yaml") || newer("rules") {
		what = append(what, "案件の設定・ルール")
	}
	if newer("extra") {
		what = append(what, "追加コンフィグ")
	}
	if newer("packs") {
		what = append(what, "案件のパック")
	}
	return strings.Join(what, "・")
}

// newestIn is the newest time of a file, or of the files under a folder
// (zero = none).
func (e *Env) newestIn(rel string) time.Time {
	var at time.Time
	_ = filepath.WalkDir(e.Proj.Path(rel), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "~$") {
			return nil
		}
		if info, err := d.Info(); err == nil && info.ModTime().After(at) {
			at = info.ModTime()
		}
		return nil
	})
	return at
}

// outDirs are the folders under out/, the newest first.
func (e *Env) outDirs() []string {
	entries, err := os.ReadDir(e.Proj.Path("out"))
	if err != nil {
		return nil
	}
	var dirs []string
	for _, ent := range entries {
		if ent.IsDir() {
			dirs = append(dirs, "out/"+ent.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(dirs)))
	return dirs
}

// newestReport is the time of the newest reports/<name> under out/ (zero =
// none).
func (e *Env) newestReport(name string) time.Time {
	var at time.Time
	for _, d := range e.outDirs() {
		if info, err := os.Stat(e.Proj.Path(d + "/reports/" + name)); err == nil && info.ModTime().After(at) {
			at = info.ModTime()
		}
	}
	return at
}

// newestDelivery is when the deliverables were last put out: the sheets,
// the table for the peers, or the whole set (zero = never).
func (e *Env) newestDelivery() time.Time {
	var at time.Time
	later := func(rel string) {
		if info, err := os.Stat(e.Proj.Path(rel)); err == nil && info.ModTime().After(at) {
			at = info.ModTime()
		}
	}
	for _, d := range e.outDirs() {
		later(d + "/reports/peer_parameters.xlsx")
		if t := e.newestIn(d + "/sheets"); t.After(at) {
			at = t
		}
		entries, _ := os.ReadDir(e.Proj.Path(d))
		for _, ent := range entries {
			if done := deliveryDoneOf(ent.Name()); done != "" && ent.IsDir() {
				later(d + "/" + ent.Name() + "/" + done)
			}
		}
	}
	return at
}
