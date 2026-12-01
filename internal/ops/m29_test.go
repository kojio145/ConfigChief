package ops

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/kojio145/configchief/internal/project"
	"github.com/kojio145/configchief/internal/report"
)

// The things of spec 14.30 (the review of the whole tool) in this package.

// fillPorts writes the old name as the new one into every row of
// 新旧対照表（ポート） whose new name is empty, but the names in leave.
func fillPorts(t *testing.T, e *Env, leave ...string) {
	t.Helper()
	const sheet = "新旧対照表（ポート）"
	f, err := excelize.OpenFile(e.Proj.BookPath())
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, _ := f.GetRows(sheet)
	oldCol, newCol := -1, -1
	for i, h := range rows[0] {
		switch h {
		case "旧 IF 名":
			oldCol = i
		case "新 IF 名":
			newCol = i
		}
	}
	if oldCol < 0 || newCol < 0 {
		t.Fatalf("the headings of %s: %v", sheet, rows[0])
	}
	for i, row := range rows[1:] {
		if oldCol < len(row) && (newCol >= len(row) || row[newCol] == "") && !has(leave, row[oldCol]) {
			cell, _ := excelize.CoordinatesToCellName(newCol+1, i+2)
			f.SetCellStr(sheet, cell, row[oldCol])
		}
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	if err := e.Proj.WriteBook(buf.Bytes()); err != nil {
		t.Fatal(err)
	}
}

// Step 2-3 is done only when every device with a new host name is in the
// sheet of the devices: a device decided later waits for the book to be
// written again, and the generation waits with it (spec 14.30.2, B4).
func TestProgressBookEveryDevice(t *testing.T) {
	e := newCase(t, map[string]string{
		"input/old/rt-s01.txt": siteFile(t, "site", "rt-s01.txt"),
		"input/old/rt-w01.txt": siteFile(t, "vpn", "rt-w01.txt"),
	})
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-s01", "新ホスト名", "rt-s01")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-w01", "新ホスト名", "-")
	if _, err := e.ProposeIfs(at); err != nil {
		t.Fatal(err)
	}
	fillPorts(t, e)
	if _, err := e.MakeBook("old", false, at); err != nil {
		t.Fatal(err)
	}
	p, err := e.Progress(e.CountOpen())
	if err != nil {
		t.Fatal(err)
	}
	if s := stepOf(t, p, "book"); s.State != StepDone {
		t.Fatalf("one device carried over and written: %+v", s)
	}

	// The second device is decided after the book was written.
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-w01", "新ホスト名", "rt-w01")
	if _, err := e.ProposeIfs(at); err != nil {
		t.Fatal(err)
	}
	fillPorts(t, e)
	for _, open := range []OpenCount{e.CountOpen(), {Known: true}} {
		if p, err = e.Progress(open); err != nil {
			t.Fatal(err)
		}
		s := stepOf(t, p, "book")
		if s.State != StepTodo || s.Note != "1 台" || !strings.Contains(s.Text, "1 台が、まだパラメータブックにありません") {
			t.Fatalf("a device that is not in the book yet (%+v): %+v", open, s)
		}
		if g := stepOf(t, p, "generate"); g.State != StepWait || p.Next == nil || p.Next.Act != "make-book" {
			t.Fatalf("the generation does not wait for the book: %+v, next %+v", g, p.Next)
		}
	}
	if _, err := e.MakeBook("old", false, at); err != nil {
		t.Fatal(err)
	}
	if p, _ = e.Progress(e.CountOpen()); stepOf(t, p, "book").State != StepDone {
		t.Fatalf("after the book was written again: %+v", stepOf(t, p, "book"))
	}
}

// An old device without any interface has no row of the ports to wait for
// (spec 14.30.2, F4). Until the old side is read, the step is being counted.
func TestProgressDeviceWithoutInterface(t *testing.T) {
	e := newCase(t, map[string]string{"input/old/rt-n01.txt": "hostname rt-n01\n!\nip domain name example.net\n!\nend\n"})
	if _, err := e.RunImport("old", "cisco_ios", at); err != nil {
		t.Fatal(err)
	}
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-n01", "新ホスト名", "rt-n01")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-n01", "新メーカー", "cisco_ios")
	p, err := e.Progress(OpenCount{})
	if err != nil {
		t.Fatal(err)
	}
	if s := stepOf(t, p, "ifs"); s.State != StepCounting {
		t.Fatalf("not read yet: %+v", s)
	}
	c := e.CountOpen()
	if !c.IfsKnown || len(c.IfHosts) != 0 || strings.Join(c.NewHosts, ",") != "rt-n01" {
		t.Fatalf("the count: %+v", c)
	}
	if p, err = e.Progress(c); err != nil {
		t.Fatal(err)
	}
	if s := stepOf(t, p, "ifs"); s.State != StepDone {
		t.Fatalf("a device without an interface: %+v", s)
	}
	if p.Next == nil || p.Next.Act != "make-book" {
		t.Fatalf("the next step: %+v", p.Next)
	}
}

// The count of step 2-2 is the rows not approved, and the old side is
// imported once for the count (spec 14.30.2, F4).
func TestCountOpenOnce(t *testing.T) {
	e := newCase(t, map[string]string{"input/old/rt-a01.txt": sample(t, "cisco_ios")})
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-a01", "新ホスト名", "rt-a01")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-a01", "新メーカー", "cisco_ios")
	if _, err := e.ProposeIfs(at); err != nil {
		t.Fatal(err)
	}
	_, bk, _ := e.readBook()
	if len(bk.Ifs) < 3 {
		t.Fatalf("the sample has %d interfaces, the test needs 3", len(bk.Ifs))
	}
	left := []string{bk.Ifs[0].OldIf, bk.Ifs[1].OldIf}
	fillPorts(t, e, left...)

	reads := 0
	e.Tick = func(_, _ int, name string) error {
		if strings.HasPrefix(name, "input/old/") {
			reads++
		}
		return nil
	}
	c := e.CountOpen()
	e.Tick = nil
	if reads != 1 {
		t.Errorf("the old file was read %d times for one count", reads)
	}
	if !c.Known || !c.IfsKnown || c.IfsOpen != 2 {
		t.Fatalf("the count: %+v", c)
	}
	p, _ := e.Progress(c)
	if s := stepOf(t, p, "ifs"); s.State != StepTodo || s.Note != "2 行" || !strings.Contains(s.Text, "新 IF が未決の行が 2 行あります") {
		t.Fatalf("two rows open: %+v", s)
	}

	// One of the two rows is approved as it is.
	m, err := e.Mapping()
	if err != nil {
		t.Fatal(err)
	}
	key := ""
	for _, f := range m.Mig.Items {
		if f.RuleID == "M-406" {
			key = f.Key
			break
		}
	}
	if _, err := e.Approve(ApproveRequest{Finding: key, Reason: "the name stays", By: "sample-user"}, at); err != nil {
		t.Fatal(err)
	}
	p, _ = e.Progress(e.CountOpen())
	if s := stepOf(t, p, "ifs"); s.State != StepTodo || s.Note != "1 行" {
		t.Fatalf("one row approved, one open: %+v", s)
	}
}

// Step 3 is left to do while a device judged "by hand" has no extra
// configuration (M-402), and a count that failed tells why instead of
// counting for ever (spec 14.30.2, B10 and F3).
func TestProgressNoExtraAndCountError(t *testing.T) {
	// The sample with a line no rule reads.
	e := newCase(t, map[string]string{"input/old/rt-a01.txt": sample(t, "cisco_ios") + "sample-unknown-command 1\n"})
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-a01", "新ホスト名", "rt-a01")
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-a01", "新メーカー", "cisco_ios")
	if _, err := e.ProposeIfs(at); err != nil {
		t.Fatal(err)
	}
	fillPorts(t, e)
	if _, err := e.MakeBook("old", false, at); err != nil {
		t.Fatal(err)
	}
	j, err := e.Review("old")
	if err != nil {
		t.Fatal(err)
	}
	if len(j.Groups) == 0 {
		t.Fatal("the sample has no unhandled line")
	}
	for _, g := range j.Groups {
		if _, err := e.JudgeLines(JudgeRequest{Group: g.ID, Verdict: project.VerdictManual, Reason: "sample", By: "sample-user"}, at); err != nil {
			t.Fatal(err)
		}
	}
	c := e.CountOpen()
	if !c.Known || c.Lines != 0 || c.NoExtra != 1 {
		t.Fatalf("the count: %+v", c)
	}
	p, _ := e.Progress(c)
	s := stepOf(t, p, "judge")
	if s.State != StepTodo || s.Note != "1 台" || !strings.Contains(s.Text, "と判定した 1 台に、追加コンフィグがまだありません") || p.Next.Page != "judge" {
		t.Fatalf("no extra configuration: %+v, next %+v", s, p.Next)
	}
	if err := writeTestFile(e.Proj.Path("extra/rt-a01.j2"), []byte("! sample\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if c = e.CountOpen(); c.NoExtra != 0 {
		t.Fatalf("with the extra configuration: %+v", c)
	}
	if p, _ = e.Progress(c); stepOf(t, p, "judge").State != StepDone {
		t.Fatalf("with the extra configuration: %+v", stepOf(t, p, "judge"))
	}

	// The judgments cannot be read: the count fails, and says so.
	if err := writeTestFile(e.Proj.Path("state/judgments.yaml"), []byte("judgments: [\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c = e.CountOpen()
	if c.Known || c.Err == "" {
		t.Fatalf("a count that failed: %+v", c)
	}
	p, _ = e.Progress(c)
	if s = stepOf(t, p, "judge"); s.State != StepTodo || !strings.Contains(s.Text, "数えられませんでした（") {
		t.Fatalf("the step of a count that failed: %+v", s)
	}
	for _, x := range p.Steps {
		if x.State == StepCounting {
			t.Errorf("step %s still counts", x.ID)
		}
	}
}

// After a generation of one device only, step 4-1 is to be done again and
// the whole set is not made; the plan tells the devices and the
// configurations (spec 14.30.2, B9).
func TestPartialGeneration(t *testing.T) {
	e := exportCase(t)
	later()
	if _, err := e.Generate(GenOptions{}, at); err != nil {
		t.Fatal(err)
	}
	plan, err := e.PlanDelivery()
	if err != nil {
		t.Fatal(err)
	}
	if !plan.Ready || plan.Devices != 2 || plan.Configs != 2 {
		t.Fatalf("the plan of a whole generation: %+v", plan)
	}
	later()
	if _, err := e.Generate(GenOptions{Device: "rt-s01"}, at.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	p, _ := e.Progress(OpenCount{Known: true})
	if g := stepOf(t, p, "generate"); g.State != StepTodo || g.Note != "やり直し" || g.Text != partialText {
		t.Fatalf("after one device only: %+v", g)
	}
	if s := stepOf(t, p, "findings"); s.State != StepWait {
		t.Errorf("the findings of a part count as done: %+v", s)
	}
	if plan, err = e.PlanDelivery(); err != nil || plan.Ready || plan.Why != partialText {
		t.Fatalf("the plan after one device only: %v, %+v", err, plan)
	}
	if _, err := e.MakeDelivery(DeliveryOptions{AllowUnverified: true}, at.Add(2*time.Minute)); err == nil {
		t.Error("the whole set was made of one device")
	}
	later()
	if _, err := e.Generate(GenOptions{}, at.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if p, _ = e.Progress(OpenCount{Known: true}); stepOf(t, p, "generate").State != StepDone {
		t.Fatalf("after every device again: %+v", stepOf(t, p, "generate"))
	}
}

// What the book says and no check tells (a heading written twice) is kept
// with the record of the generation, and steps 4-2 and the plan of the set
// tell of it (spec 14.30.2, F2).
func TestBookNotesLeft(t *testing.T) {
	e := exportCase(t)
	// The heading of the first column of 機器 once more, right of the last.
	f, err := excelize.OpenFile(e.Proj.BookPath())
	if err != nil {
		t.Fatal(err)
	}
	rows, _ := f.GetRows("機器")
	head := -1
	for i, row := range rows {
		for _, v := range row {
			if v == "ホスト名" {
				head = i
			}
		}
		if head >= 0 {
			break
		}
	}
	if head < 0 {
		t.Fatal("no heading ホスト名")
	}
	cell, _ := excelize.CoordinatesToCellName(len(rows[head])+1, head+1)
	f.SetCellStr("機器", cell, "ホスト名")
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if err := e.Proj.WriteBook(buf.Bytes()); err != nil {
		t.Fatal(err)
	}
	later()
	o, err := e.Generate(GenOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.BookNotes) != 1 {
		t.Fatalf("the notes of the book: %v", o.BookNotes)
	}
	snap, _, _ := e.lastSnapshot()
	if snap == nil || snap.BookNotes != 1 {
		t.Fatalf("the record keeps no count of the notes: %+v", snap)
	}
	p, _ := e.Progress(OpenCount{Known: true})
	s := stepOf(t, p, "findings")
	if s.State != StepTodo || !strings.Contains(s.Text, "パラメータブックの注意 1 件") {
		t.Fatalf("the step of the findings: %+v", s)
	}
	plan, err := e.PlanDelivery()
	if err != nil {
		t.Fatal(err)
	}
	if plan.BookNotes != 1 || !strings.Contains(plan.Left, "パラメータブックの注意 1 件") {
		t.Fatalf("the plan: %+v", plan)
	}
}

// A log taken after the work (the whole configuration shown, no command of
// a configuration mode) is not a log of step 5; newer than the report of
// the check after the work, it leaves step 7 to do (spec 14.30.2, F1).
func TestProgressLogKinds(t *testing.T) {
	e := exportCase(t)
	later()
	gen, err := e.Generate(GenOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	text := ""
	for _, d := range gen.Devices {
		if d.Host == "rt-s01" {
			text = d.Output.Text
		}
	}
	shown := "rt-s01#show running-config\nBuilding configuration...\n" + text + "rt-s01#\n"
	later()
	if err := writeTestFile(e.Proj.Path("input/logs/after-rt-s01.txt"), []byte(shown), 0o644); err != nil {
		t.Fatal(err)
	}
	if !e.afterLog(shown) || e.afterLog(pasted("rt-s01", text, nil)) {
		t.Fatal("the two kinds of logs are not told apart")
	}
	p, _ := e.Progress(OpenCount{Known: true})
	if s := stepOf(t, p, "logs"); s.State != StepOptional {
		t.Fatalf("a log of after the work counts for step 5: %+v", s)
	}
	later()
	if _, err := e.MakeDelivery(DeliveryOptions{AllowUnverified: true}, at.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	p, _ = e.Progress(OpenCount{Known: true})
	if s := stepOf(t, p, "verify"); s.State != StepTodo || !strings.Contains(s.Text, "「ログとパラメータブックを比べる」") {
		t.Fatalf("a log of after the work not compared yet: %+v", s)
	}
	later()
	if _, err := e.Verify(at.Add(2 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	p, _ = e.Progress(OpenCount{Known: true})
	if s := stepOf(t, p, "verify"); s.State != StepDone {
		t.Fatalf("after the comparison: %+v", s)
	}
	if s := stepOf(t, p, "logs"); s.State != StepOptional {
		t.Fatalf("step 5 after the comparison: %+v", s)
	}
	// A log of the work is of step 5.
	later()
	if err := writeTestFile(e.Proj.Path("input/logs/work-rt-s01.txt"), []byte(pasted("rt-s01", text, nil)), 0o644); err != nil {
		t.Fatal(err)
	}
	p, _ = e.Progress(OpenCount{Known: true})
	if s := stepOf(t, p, "logs"); s.State != StepTodo {
		t.Fatalf("a log of the work: %+v", s)
	}
	if s := stepOf(t, p, "verify"); s.State != StepDone {
		t.Fatalf("step 7 with a new log of the work: %+v", s)
	}
}

// The sentences of the next step: one sentence and one thing to do, at
// most 60 characters without the numbers, and no name of a screen or
// number of a step (spec 14.30.6).
func TestNextTexts(t *testing.T) {
	check := func(text string) {
		t.Helper()
		if text == "" {
			return
		}
		if n := len([]rune(text)); n > 62 {
			t.Errorf("%d characters: %s", n, text)
		}
		for _, bad := range []string{"新旧対照表（", "工程", "の画面", "しない案件では", "検証機のログ」", "投入後の確認」", "（持っていかない"} {
			if strings.Contains(text, bad) {
				t.Errorf("%q in: %s", bad, text)
			}
		}
	}
	e := newCase(t, nil)
	p, _ := e.Progress(OpenCount{Known: true})
	check(p.Next.Text)
	nb := newCase(t, nil)
	nb.Proj.Config.Kind = "new"
	p, _ = nb.Progress(OpenCount{Known: true})
	check(p.Next.Text)

	e = newCase(t, map[string]string{"input/old/rt-a01.txt": sample(t, "cisco_ios")})
	steps := func(open OpenCount) {
		t.Helper()
		p, err := e.Progress(open)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range p.Steps {
			check(s.Text)
		}
		if p.Next != nil {
			check(p.Next.Text)
		}
	}
	steps(OpenCount{Known: true})
	if _, err := e.RunImport("old", "", at); err != nil {
		t.Fatal(err)
	}
	steps(OpenCount{Known: true})
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-a01", "新ホスト名", "rt-a01")
	steps(OpenCount{Known: true})
	if _, err := e.ProposeIfs(at); err != nil {
		t.Fatal(err)
	}
	steps(OpenCount{Known: true})
	fillPorts(t, e)
	steps(OpenCount{Known: true})
	if _, err := e.MakeBook("old", false, at); err != nil {
		t.Fatal(err)
	}
	steps(OpenCount{Known: true, Lines: 12})
	steps(OpenCount{Known: true, NoExtra: 2})
	steps(OpenCount{Known: true})
	later()
	if _, err := e.Generate(GenOptions{}, at); err != nil {
		t.Fatal(err)
	}
	steps(OpenCount{Known: true})
	later()
	if _, err := e.MakeDelivery(DeliveryOptions{AllowUnverified: true}, at.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	steps(OpenCount{Known: true})
	later()
	setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-a01", "備考", "sample note")
	steps(OpenCount{Known: true})
}

// A value that pointed at an interface left out ("-") and was emptied is a
// line whose value changed, not one that is ignored; a line with a finding
// not approved is never greyed (spec 14.30.2, B18).
func TestRewriteClearedIsChanged(t *testing.T) {
	e := crossCase(t)
	setCell(t, e, "新旧対照表（ポート）", "旧 IF 名", "Loopback0", "新 IF 名", "-")
	o, err := e.Generate(GenOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	rw := e.rewriteOf(o)
	var cleared, dropped *RewriteLine
	for i := range rw.Lines {
		l := &rw.Lines[i]
		switch strings.TrimSpace(l.Text) {
		case "ntp source Loopback0":
			cleared = l
		case "interface Loopback0":
			dropped = l
		}
	}
	if cleared == nil || dropped == nil {
		t.Fatal("the sample has no line of the loopback and no line that points at it")
	}
	if cleared.Kind != RwChanged || !strings.Contains(cleared.Reason, "空にしました") || cleared.Mark() != report.MarkWarn {
		t.Errorf("the value emptied: %s %q, mark %q", RewriteWord(cleared.Kind), cleared.Reason, cleared.Mark())
	}
	if dropped.Kind != RwIgnored || dropped.Mark() != report.MarkIgnored {
		t.Errorf("the interface left out: %s, mark %q", RewriteWord(dropped.Kind), dropped.Mark())
	}
	if m := (RewriteLine{Kind: RwIgnored, Open: true}).Mark(); m != report.MarkWarn {
		t.Errorf("an ignored line with something open is marked %q", m)
	}
	// The kind stands right after the device.
	cells := cleared.Cells()
	if len(cells) != len(RewriteHeader) || RewriteHeader[1] != "区分" || cells[1] != RewriteWord(RwChanged) || RewriteHeader[RewriteCode[0]] != "旧の文面" || RewriteHeader[RewriteCode[1]] != "新の文面" {
		t.Errorf("the row: %v under %v", cells, RewriteHeader)
	}
}

// The log of a device that cannot be generated now is not set beside
// another device: it tells why (spec 14.30.2).
func TestLoadCheckOfBlockedDevice(t *testing.T) {
	e := exportCase(t)
	gen, err := e.Generate(GenOptions{Dry: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	text := ""
	for _, d := range gen.Devices {
		if d.Host == "rt-w01" {
			text = d.Output.Text
		}
	}
	if err := writeTestFile(e.Proj.Path("input/logs/rt-w01.txt"), []byte(pasted("rt-w01", text, nil)), 0o644); err != nil {
		t.Fatal(err)
	}
	// A value of the wrong form: the device is not generated.
	setCell(t, e, "機器", "ホスト名", "rt-w01", "DNS サーバ", "not-an-address")
	o, err := e.LoadCheck(at)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Logs) != 1 {
		t.Fatalf("logs: %+v", o.Logs)
	}
	l := o.Logs[0]
	if l.State != LogFailed || l.Device != "rt-w01" || !strings.HasPrefix(l.Why, "この機器は今コンフィグを生成できません（") {
		t.Fatalf("the log of a device that is not generated: %+v", l)
	}
	if n := len(o.Verdicts.Items); n != 0 {
		t.Errorf("%d findings of another device's configuration", n)
	}
}

// The folder of a run is made when its name is decided, so that two runs of
// one second do not share it; a run that writes nothing makes none (spec
// 14.30.2).
func TestOutDirMade(t *testing.T) {
	e := exportCase(t)
	now := at.Add(time.Hour)
	if _, err := e.Generate(GenOptions{Dry: true}, now); err != nil {
		t.Fatal(err)
	}
	if name := e.outDirName(now); exists(e, name) {
		t.Fatalf("a run that writes nothing made %s", name)
	}
	a := e.outDir(now)
	b := e.outDir(now.Add(time.Millisecond))
	if a == b || !exists(e, a) || !exists(e, b) || !e.outDirMade(a) || !e.outDirMade(b) {
		t.Fatalf("two runs of one second: %s and %s", a, b)
	}
	if e.outDir(now) != a {
		t.Error("one run got two folders")
	}
	if info, err := os.Stat(e.Proj.Path(b)); err != nil || !info.IsDir() {
		t.Errorf("%s: %v", b, err)
	}
}

// The check results put what a person reads first on the left, and the
// notes of the reports name no file of the tool, no key of the settings
// and no chapter of the specification (spec 14.30.5).
func TestReportColumns(t *testing.T) {
	e := crossCase(t)
	o, err := e.Generate(GenOptions{}, at)
	if err != nil {
		t.Fatal(err)
	}
	d := e.checkDoc(o, at)
	var found, items, perDev *report.Sheet
	for i := range d.Sheets {
		switch d.Sheets[i].Name {
		case "指摘":
			found = &d.Sheets[i]
		case "チェック項目":
			items = &d.Sheets[i]
		case "機器別":
			perDev = &d.Sheets[i]
		}
	}
	if found == nil || items == nil || perDev == nil {
		t.Fatal("the sheets of the check results")
	}
	if got := strings.Join(found.Header[:6], "・"); got != "重大度・ID・機器・内容・直し方・承認" {
		t.Errorf("the left of 指摘: %s", got)
	}
	if len(found.Rows) == 0 || len(found.Rows[0]) != len(found.Header) || found.Header[found.Code[0]] != "文面" || found.Header[len(found.Header)-1] != "指摘 ID" {
		t.Errorf("the sheet 指摘: %v, code %v", found.Header, found.Code)
	}
	for i, f := range o.Items {
		if r := found.Rows[i]; r[1] != f.RuleID || r[2] != f.Device || r[3] != f.Message || r[13] != f.Key {
			t.Fatalf("row %d of 指摘: %v for %+v", i, r, f.Finding)
		}
	}
	if items.Header[8] != "指摘のある対象" {
		t.Errorf("the heading of チェック項目: %v", items.Header)
	}
	for _, h := range perDev.Header {
		if len([]rune(h)) > 8 {
			t.Errorf("the heading %q of 機器別 is long", h)
		}
	}
	rw := e.rewriteDoc(e.rewriteOf(o), at)
	texts := append(append([]string{}, d.Notes...), rw.Notes...)
	for _, doc := range []*report.Doc{d, rw} {
		for _, s := range doc.Sheets {
			texts = append(texts, s.Lead)
		}
	}
	for _, text := range texts {
		for _, bad := range []string{"仕様書", "state/", "checks.disable", "mask_in_reports", "rules/", "extra/", "指紋"} {
			if strings.Contains(text, bad) {
				t.Errorf("%q in a note of a report: %s", bad, text)
			}
		}
	}
}
