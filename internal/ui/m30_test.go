package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/ops"
	"github.com/kojio145/configchief/internal/project"
)

// The rest of the review of 2026-12-01 (spec 14.31.7).

// A state file of 0 bytes: the home of the case tells it with the notes.
func TestHomeTellsEmptyStateFiles(t *testing.T) {
	s, dir := newSession(t, nil)
	h, err := s.Home()
	if err != nil || len(h.Problems) != 0 {
		t.Fatalf("home = %+v %v", h, err)
	}
	writeTestFile(filepath.Join(dir, "state", "judgments.yaml"), nil, 0o644)
	if h, err = s.Home(); err != nil || len(h.Problems) != 1 || !strings.Contains(h.Problems[0], "state/judgments.yaml が空（中身が 0 バイト）です。読めなかった行の判定は、ないものとして読みました") {
		t.Fatalf("problems = %q %v", h.Problems, err)
	}
}

// The list of the cases tells the step of a case that is not open: the line
// the case kept when its steps were last told. The list counts nothing.
func TestCaseListTellsTheStepKept(t *testing.T) {
	s, place, _ := placeSession(t)
	if _, err := s.NewCase("site-a", "migration"); err != nil {
		t.Fatal(err)
	}
	// Not told yet: nothing is kept, and the list shows nothing.
	if v := s.Place(); len(v.Cases) != 1 || v.Cases[0].Step != "" {
		t.Fatalf("before the steps were told: %+v", v.Cases)
	}
	if _, err := s.Steps(true); err != nil {
		t.Fatal(err)
	}
	dirA := filepath.Join(place, "site-a")
	if got := ops.ReadNow(dirA); got != "1-1. 旧コンフィグを置く" {
		t.Fatalf("kept %q", got)
	}
	// Another case is opened: the first one is in the list with its step.
	if _, err := s.NewCase("site-b", "new"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Steps(true); err != nil {
		t.Fatal(err)
	}
	v := s.Place()
	if len(v.Cases) != 2 || v.Cases[0].Step != "1-1. 旧コンフィグを置く" || !strings.HasPrefix(v.Cases[1].Step, "1-1. ") {
		t.Fatalf("the list: %+v", v.Cases)
	}
	noNull(t, "the place", v)
	// The step moves on: the line is written anew, and only then.
	writeTestFile(filepath.Join(dirA, "input", "old", "rt-a01.txt"), []byte(sample(t, "cisco_ios")), 0o644)
	if _, err := s.Open(dirA); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Steps(true); err != nil {
		t.Fatal(err)
	}
	if got := ops.ReadNow(dirA); got != "1-2. 取り込み" {
		t.Errorf("after a file was put: %q", got)
	}
	// A line a person wrote too long is cut; no file is no step.
	writeTestFile(filepath.Join(dirA, "state", "now.txt"), []byte(strings.Repeat("あ", 200)+"\nsecond line\n"), 0o644)
	if got := []rune(ops.ReadNow(dirA)); len(got) != 61 {
		t.Errorf("a long line is %d characters", len(got))
	}
	// A case that is only read keeps nothing.
	s.Close()
	writeTestFile(filepath.Join(dirA, "state", "now.txt"), []byte("0. sample\n"), 0o644)
	writeTestFile(filepath.Join(dirA, project.ToolFile), []byte("version: 9.0.0\n"), 0o644)
	if _, err := s.Open(dirA); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Steps(true); err != nil {
		t.Fatal(err)
	}
	if got := ops.ReadNow(dirA); got != "0. sample" {
		t.Errorf("a case only read wrote %q", got)
	}
}

// A place on the network that does not answer: the list of the cases gives
// up after placeWait and says so; the page is not held. A place that
// answers in time is listed as any other.
func TestPlaceOnNetworkThatDoesNotAnswer(t *testing.T) {
	s, place, _ := placeSession(t)
	if _, err := s.NewCase("site-a", "new"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	wasNet, wasWait, wasList := networkPlace, placeWait, listCases
	defer func() { networkPlace, placeWait, listCases = wasNet, wasWait, wasList }()
	networkPlace = func(dir string) bool { return sameDir(dir, place) }
	placeWait = 100 * time.Millisecond

	// It answers in time.
	if v := s.Place(); v.Err != "" || len(v.Cases) != 1 || v.Cases[0].Name != "site-a" {
		t.Fatalf("a place that answers: %+v", v)
	}

	// It does not answer: the listing hangs until the test lets it go.
	release, asked := make(chan struct{}), make(chan struct{}, 1)
	listCases = func(s *Session, dir string) []Recent {
		asked <- struct{}{}
		<-release
		return wasList(s, dir)
	}
	defer close(release)
	start := time.Now()
	v := s.Place()
	took := time.Since(start)
	if v.Err != "置き場所につながらないので、案件の一覧を読めません" || len(v.Cases) != 0 {
		t.Errorf("a place that does not answer: %+v", v)
	}
	if !strings.Contains(v.Shared, "今はつながらず、案件の一覧を読めません") {
		t.Errorf("shared = %q", v.Shared)
	}
	if took < placeWait || took > placeWait+5*time.Second {
		t.Errorf("gave up after %v, want about %v", took, placeWait)
	}
	select {
	case <-asked:
	default:
		t.Error("the place was not asked")
	}
	noNull(t, "the place", v)
	// The session is not held by the listing that still hangs.
	done := make(chan State, 1)
	go func() { done <- s.State() }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the session is held by the place that does not answer")
	}
}

// Closing the window while a step runs: the step stops before its next file
// and writes nothing, a step that waited behind it does not begin, and the
// case is let go at once, so that it can be opened again (spec 14.30.5).
func TestShutdownStopsTheStepAndLetsTheCaseGo(t *testing.T) {
	lockCases = true
	defer func() { lockCases = false }()
	s, dir := newSession(t, map[string]string{
		"input/old/a_cisco.txt": sample(t, "cisco_ios"),
		"input/old/b_nec.txt":   sample(t, "nec_ix"),
	})
	started, release := make(chan struct{}), make(chan struct{})
	var seen []string
	s.Progress = func(done, total int, file string) {
		seen = append(seen, file)
		if len(seen) == 1 {
			close(started)
			<-release // the first file is being read while the window is closed
		}
	}
	stepErr := make(chan error, 1)
	go func() {
		_, err := s.Import("old")
		stepErr <- err
	}()
	<-started
	// Another call of the page waits behind the step.
	waiting := make(chan error, 1)
	go func() {
		_, err := s.Home()
		waiting <- err
	}()
	closed := make(chan struct{})
	go func() {
		s.Shutdown()
		close(closed)
	}()
	for !s.stop.Load() {
		time.Sleep(time.Millisecond)
	}
	select {
	case <-closed:
		t.Fatal("the window let the case go while the step still ran")
	default:
	}
	close(release)
	if err := <-stepErr; err != errStopped {
		t.Fatalf("the step: %v", err)
	}
	select {
	case <-closed:
	case <-time.After(30 * time.Second):
		t.Fatal("closing the window did not come back")
	}
	if err := <-waiting; err != errStopped && err != errNoCase {
		t.Errorf("the call that waited behind the step: %v", err)
	}
	if len(seen) != 1 {
		t.Errorf("the step went on after the window was closed: %v", seen)
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "out"))
	if exists(filepath.Join(dir, "parameters.xlsx")) || len(entries) != 0 {
		t.Error("a step that was stopped wrote something")
	}
	if st := s.State(); st.Case != nil {
		t.Errorf("the case is still open: %+v", st.Case)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, project.LockFile)); len(data) != 0 {
		t.Errorf("the mark of the case in use is not emptied: %q", data)
	}
	// The tool is started again and opens the same case at once.
	again := New("1.2.3", "")
	if _, err := again.Open(dir); err != nil {
		t.Fatalf("opening the case again: %v", err)
	}
	if _, err := again.Import("old"); err != nil {
		t.Errorf("the step runs in the new window: %v", err)
	}
	again.Close()
}

// manyPorts is the configuration of a made-up switch with n ports: every
// third one has an address (of the range for tests), every third is shut
// down only, and the rest have no settings.
func manyPorts(host string, unit, n int) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "version 15.2\nhostname %s\n!\n", host)
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&sb, "interface GigabitEthernet%d/%d\n", unit, i)
		switch i % 3 {
		case 0:
			fmt.Fprintf(&sb, " ip address 198.18.%d.%d 255.255.255.255\n", unit, i)
		case 1:
			sb.WriteString(" shutdown\n")
		}
		sb.WriteString("!\n")
	}
	sb.WriteString("line vty 0 4\n!\nend\n")
	return sb.String()
}

// The table of the ports with more than 1000 rows (B17): the sheet is given
// whole, the rows of old interfaces without settings are told for every row,
// and a save that puts "-" into all of them writes every row, those after
// the 1000th too.
func TestPortTableOfMoreThanAThousandRows(t *testing.T) {
	const devices, ports = 24, 48 // 1152 rows
	files := map[string]string{}
	for d := 1; d <= devices; d++ {
		host := fmt.Sprintf("sw-a%02d", d)
		files["input/old/"+host+".txt"] = manyPorts(host, d, ports)
	}
	s, _ := newSession(t, files)
	if _, err := s.Import("old"); err != nil {
		t.Fatal(err)
	}
	// Every old device gets its new host name.
	dv, err := s.EditSheet("@devices")
	if err != nil {
		t.Fatal(err)
	}
	col := func(v *book.View, key string) int {
		for i, c := range v.Columns {
			if c.Key == key {
				return i
			}
		}
		t.Fatalf("no column %s", key)
		return -1
	}
	part := book.DraftSheet{Sheet: "@devices"}
	oh, nh := col(dv, "old_host"), col(dv, "new_host")
	for _, r := range dv.Rows {
		if r.Cells[nh] != "" {
			continue
		}
		part.Changed = append(part.Changed, book.DraftRow{Row: r.Row, Key: map[string]string{"old_host": r.Cells[oh]},
			Old: map[string]string{"new_host": ""}, New: map[string]string{"new_host": strings.Replace(r.Cells[oh], "sw-a", "sw-b", 1)}})
	}
	if len(part.Changed) > 0 {
		if _, err := s.EditDraft(part); err != nil {
			t.Fatal(err)
		}
		if saved, err := s.EditSave(nil); err != nil || !saved.Saved {
			t.Fatalf("saved = %+v, %v", saved, err)
		}
		if _, err := s.Import("old"); err != nil {
			t.Fatal(err)
		}
	}

	ifs, err := s.EditSheet("@ifs")
	if err != nil {
		t.Fatal(err)
	}
	if len(ifs.Rows) != devices*ports {
		t.Fatalf("the sheet is given with %d rows, want %d", len(ifs.Rows), devices*ports)
	}
	f, err := s.LinkFacts()
	if err != nil {
		t.Fatal(err)
	}
	host, oldIf, newIf := col(ifs, "new_host"), col(ifs, "old_if"), col(ifs, "new_if")
	// What the button does on the page: every row whose new interface is not
	// decided and whose old interface is bare gets "-".
	part = book.DraftSheet{Sheet: "@ifs"}
	bare, beyond := 0, 0
	for i, r := range ifs.Rows {
		if !f.Rows[r.Row].Bare {
			continue
		}
		bare++
		if i >= 1000 {
			beyond++
		}
		part.Changed = append(part.Changed, book.DraftRow{Row: r.Row, Key: map[string]string{"new_host": r.Cells[host], "old_if": r.Cells[oldIf]},
			Old: map[string]string{"new_if": r.Cells[newIf]}, New: map[string]string{"new_if": "-"}})
	}
	if want := devices * ports * 2 / 3; bare != want || beyond == 0 {
		t.Fatalf("%d rows are told bare (%d of them after the 1000th), want %d", bare, beyond, want)
	}
	if n, err := s.EditDraft(part); err != nil || n != bare {
		t.Fatalf("the draft holds %d changes, want %d: %v", n, bare, err)
	}
	saved, err := s.EditSave(nil)
	if err != nil || !saved.Saved || len(saved.Conflicts) != 0 || saved.Draft != 0 {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
	after, err := s.EditSheet("@ifs")
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Rows) != devices*ports {
		t.Fatalf("after the save the sheet has %d rows", len(after.Rows))
	}
	f, err = s.LinkFacts()
	if err != nil {
		t.Fatal(err)
	}
	dash := 0
	for i, r := range after.Rows {
		isBare := f.Rows[r.Row].Bare
		if got := r.Cells[newIf]; isBare && got != "-" {
			t.Fatalf("row %d (%s %s) is bare and reads %q after the save", i+1, r.Cells[host], r.Cells[oldIf], got)
		} else if !isBare && got == "-" {
			t.Fatalf("row %d (%s %s) has settings and got -", i+1, r.Cells[host], r.Cells[oldIf])
		} else if got == "-" {
			dash++
		}
	}
	if dash != bare {
		t.Errorf("%d rows read - after the save, want %d", dash, bare)
	}
}

// A case whose settings cannot be read is let go when opening it fails:
// another window (or this one, once the file is mended) can open it (a fix
// of 2026-12-01 that its test did not reach: a folder that is no case gets
// no mark at all).
func TestCaseThatCannotBeOpenedIsLetGo(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the mark is held on Windows only")
	}
	lockCases = true
	defer func() { lockCases = false }()
	s, dir := newSession(t, nil)
	s.Close()
	settings := filepath.Join(dir, project.ConfigFile)
	good, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(settings, []byte("name: [broken\n"), 0o644)
	if _, err := s.Open(dir); err == nil {
		t.Fatal("a case with broken settings was opened")
	}
	h, err := project.Lock(dir)
	if err != nil {
		t.Fatalf("the case is still held after opening it failed: %v", err)
	}
	h.Release()
	writeTestFile(settings, good, 0o644)
	if _, err := s.Open(dir); err != nil {
		t.Fatalf("mended, the case opens: %v", err)
	}
	s.Close()
}
