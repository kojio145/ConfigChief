package ops

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kojio145/configchief/internal/project"
)

// The rest of the review of 2026-12-01 (spec 14.31.7).

// A case file is not spread where its delivery set would not fit in a path
// of Windows, and nothing is made there.
func TestImportCaseChecksThePathLength(t *testing.T) {
	e := newCase(t, nil)
	long := strings.Repeat("site-a-", 13) // 91 characters
	if err := e.SetCaseName(long, at); err != nil {
		t.Fatal(err)
	}
	x, err := e.ExportCase(false, "", at)
	if err != nil {
		t.Fatal(err)
	}
	parent := t.TempDir()
	_, err = ImportCase(x.Data, "", parent)
	if err == nil || !strings.Contains(err.Error(), "Windows の上限を超えます") || !strings.Contains(err.Error(), "浅いフォルダ") {
		t.Fatalf("err = %v", err)
	}
	if entries, _ := os.ReadDir(parent); len(entries) != 0 {
		t.Errorf("something was made: %v", entries)
	}
	// A name that fits goes in.
	if err := e.SetCaseName("site-a", at); err != nil {
		t.Fatal(err)
	}
	if x, err = e.ExportCase(false, "", at); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportCase(x.Data, "", parent); err != nil {
		t.Fatal(err)
	}
}

// Two steps that begin in one second never get one folder under out/: not
// two steps of this run of the tool (side by side), and not a step of
// another run of the tool (another window, the command line), which knows
// nothing of the names given here.
func TestOutDirOfOneSecondIsNeverShared(t *testing.T) {
	e := newCase(t, nil)
	now := at.Add(2 * time.Hour)
	const runs = 24
	names := make([]string, runs)
	var wg sync.WaitGroup
	for i := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Each step opens the case itself, as the window and the
			// command line do.
			other, err := Open(e.Proj.Dir)
			if err != nil {
				t.Error(err)
				return
			}
			names[i] = other.outDir(now.Add(time.Duration(i) * time.Millisecond))
		}()
	}
	wg.Wait()
	seen := map[string]bool{}
	for i, name := range names {
		if name == "" || seen[name] {
			t.Fatalf("run %d got %q, which another run has: %q", i, name, names)
		}
		seen[name] = true
		if info, err := os.Stat(e.Proj.Path(name)); err != nil || !info.IsDir() {
			t.Errorf("%s is not made: %v", name, err)
		}
		if !strings.HasPrefix(name, "out/"+project.Stamp(now)) {
			t.Errorf("%s is not of the second %s", name, project.Stamp(now))
		}
	}
	// Another run of the tool at the very same instant: it does not know the
	// names of this one (the names are forgotten here to stand for it).
	outMu.Lock()
	outNames = map[string]string{}
	outMu.Unlock()
	if name := e.outDir(now); seen[name] {
		t.Errorf("another run of the tool got %s, which a step here has", name)
	}
	// A folder a person made by that name is not taken either.
	later := now.Add(time.Minute)
	taken := "out/" + project.Stamp(later)
	if err := os.MkdirAll(e.Proj.Path(taken), 0o755); err != nil {
		t.Fatal(err)
	}
	if name := e.outDir(later); name != taken+"_2" || e.outDirMade(taken) || !e.outDirMade(name) {
		t.Errorf("beside a folder that was there: %s", name)
	}
}

// linkConfig is an old device with a built-in switch (made-up values): the
// interface of a VLAN and an access port of it.
func linkConfig(vlan string) string {
	return "version 15.1\nhostname rt-d01\n!\ninterface GigabitEthernet0/0\n ip address 192.0.2.1 255.255.255.252\n!\n" +
		"interface FastEthernet0\n switchport mode access\n switchport access vlan " + vlan + "\n!\n" +
		"interface Vlan" + vlan + "\n ip address 198.51.100.1 255.255.255.0\n!\nline vty 0 4\n!\nend\n"
}

// linkOf gives the VLANs LinkFacts tells for the old interfaces, by the name
// of the interface ("vlan/access").
func linkOf(t *testing.T, e *Env) map[string]string {
	t.Helper()
	f, err := e.LinkFacts()
	if err != nil {
		t.Fatal(err)
	}
	_, sheets, err := e.editSheets()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, es := range sheets {
		if es.ID != "@ifs" {
			continue
		}
		for i, c := range es.Columns {
			if c.Key != "old_if" {
				continue
			}
			for _, r := range es.Rows {
				if x, ok := f.Rows[r.Row]; ok && (x.Vlan != "" || x.Access != "") {
					got[r.Cells[i]] = x.Vlan + "/" + x.Access
				}
			}
		}
	}
	return got
}

// The VLANs of the old interfaces are kept when the old configurations are
// imported: the table of the ports does not read them again, in another run
// of the tool either. When the inputs changed since, or what was kept is
// not there or cannot be read, they are read again; the values are the same
// either way.
func TestLinkFactsAreKeptByTheImport(t *testing.T) {
	// forget stands for another run of the tool: it knows nothing of what
	// this one read.
	forget := func() {
		linkOld.Lock()
		linkOld.dir, linkOld.mark, linkOld.rows = "", "", nil
		linkOld.Unlock()
	}
	// mapped is a case whose old device has its new host and its ports.
	mapped := func() *Env {
		e := newCase(t, map[string]string{"input/old/rt-d01.txt": linkConfig("30")})
		if _, err := e.RunImport("old", "", at); err != nil {
			t.Fatal(err)
		}
		setCell(t, e, "新旧対照表（機器）", "旧ホスト名", "rt-d01", "新ホスト名", "rt-e01")
		if _, err := e.RunImport("old", "", at.Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
		return e
	}
	e := mapped()
	if !exists(e, LinkFile) {
		t.Fatalf("the import did not keep %s", LinkFile)
	}
	want := "map[FastEthernet0:/30 Vlan30:30/]"
	reads := linkImports
	forget()
	if got := fmt.Sprint(linkOf(t, e)); got != want {
		t.Errorf("from what the import kept: %s, want %s", got, want)
	}
	if linkImports != reads {
		t.Error("the old configurations were read again although the import kept the values")
	}

	// Read again, the values are the same as the ones kept.
	kept := read(t, e, LinkFile)
	forget()
	if err := os.Remove(e.Proj.Path(LinkFile)); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(linkOf(t, e)); got != want || linkImports != reads+1 {
		t.Errorf("without the file: %s (read %d times more)", got, linkImports-reads)
	}
	if again := read(t, e, LinkFile); again != kept {
		t.Errorf("read again, the file holds\n%s\nwant\n%s", again, kept)
	}

	// A file that cannot be read is as good as none.
	forget()
	if err := os.WriteFile(e.Proj.Path(LinkFile), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(linkOf(t, e)); got != want || linkImports != reads+2 {
		t.Errorf("with an empty file: %s (read %d times more)", got, linkImports-reads)
	}

	// The configuration changed and was not imported since: what was kept is
	// of the old one, and is not used.
	forget()
	if err := os.WriteFile(e.Proj.Path("input/old/rt-d01.txt"), []byte(linkConfig("40")), 0o644); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(e.Proj.Path("input/old/rt-d01.txt"), later, later); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(linkOf(t, e)); got != "map[FastEthernet0:/40]" || linkImports != reads+3 {
		// The interface of VLAN 40 is no row of the sheet yet: the book is
		// of the import before.
		t.Errorf("after the configuration changed: %s (read %d times more)", got, linkImports-reads)
	}

	// A case that is only read gets no file.
	ro := mapped()
	if err := os.Remove(ro.Proj.Path(LinkFile)); err != nil {
		t.Fatal(err)
	}
	ro.Proj.ReadOnly = true
	forget()
	if got := fmt.Sprint(linkOf(t, ro)); got != want || exists(ro, LinkFile) {
		t.Errorf("a case only read: %s, file made: %v", got, exists(ro, LinkFile))
	}
}

// Every step of a case has its number of the menu, for both kinds of case
// (the list of the cases shows the step with it).
func TestEveryStepHasItsNumber(t *testing.T) {
	for _, kind := range []string{"migration", "new"} {
		dir := t.TempDir()
		if _, err := project.Init(dir, "sample", kind); err != nil {
			t.Fatal(err)
		}
		e, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		p, err := e.Progress(OpenCount{Known: true, IfsKnown: true})
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, s := range p.Steps {
			no := stepNumber(kind != "new", s.ID)
			if no == "" || seen[no] {
				t.Errorf("%s: the step %s has the number %q", kind, s.ID, no)
			}
			seen[no] = true
		}
		if now := p.Now(kind != "new"); !strings.HasPrefix(now, "1-1. ") {
			t.Errorf("%s: a new case stands at %q", kind, now)
		}
	}
	done := &Progress{Next: &Next{Text: doneText}}
	if got := done.Now(true); got != "ひととおり済み" {
		t.Errorf("a case that is through: %q", got)
	}
	if got := (&Progress{Next: &Next{Text: "旧コンフィグを読んで、残りを数えています…"}}).Now(true); got != "" {
		t.Errorf("while the count is made: %q", got)
	}
}

// A sheet without a header row: the configurations begin in the first row,
// and each file is named after the sheet and the letter of its column (spec
// 14.16.4).
func TestExcelColumnsWithoutAHeaderRow(t *testing.T) {
	e := newCase(t, nil)
	rows := [][]string{
		{"hostname rt-a01", "", "hostname rt-b01"},
		{"interface GigabitEthernet0/0", "", "interface GigabitEthernet0/0"},
		{" ip address 192.0.2.1 255.255.255.0", "", " ip address 198.51.100.1 255.255.255.0"},
		{"end", "", "!"},
		{"", "", "end"},
	}
	path := excelOf(t, t.TempDir(), "sites.xlsx", map[string][][]string{"設定": rows}, []string{"設定"})
	b, err := ReadExcel(path, "設定", NoHeader)
	if err != nil {
		t.Fatal(err)
	}
	if b.Header != NoHeader || len(b.Columns) != 2 {
		t.Fatalf("header %d, columns %+v", b.Header, b.Columns)
	}
	a, c := b.Columns[0], b.Columns[1]
	if a.Letter != "A" || a.Header != "" || a.Name != "設定_A.txt" || a.Lines != 4 || a.Sample[0] != "hostname rt-a01" {
		t.Errorf("column A %+v", a)
	}
	if c.Letter != "C" || c.Name != "設定_C.txt" || c.Lines != 5 {
		t.Errorf("column C %+v", c)
	}
	added, err := e.AddExcelColumns("old", path, "設定", NoHeader, []int{1, 3}, false, at)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(added.Copied, ",") != "設定_A.txt,設定_C.txt" {
		t.Errorf("copied %v", added.Copied)
	}
	if got := read(t, e, "input/old/設定_A.txt"); got != "hostname rt-a01\ninterface GigabitEthernet0/0\n ip address 192.0.2.1 255.255.255.0\nend\n" {
		t.Errorf("the file of column A:\n%s", got)
	}
	if log := read(t, e, "state/log.txt"); !strings.Contains(log, "（見出しの行なし）の列 A,C から") {
		t.Errorf("the log: %s", log)
	}
	// 0 is no header row for the files: it only asks ReadExcel to guess.
	if _, err := e.AddExcelColumns("old", path, "設定", 0, []int{1}, false, at); err == nil || !strings.Contains(err.Error(), "見出しの行 0 はシートにありません") {
		t.Errorf("header 0: %v", err)
	}
}

// A case that is only read keeps the marks of its lists as they are: the
// comparison with the lists runs and writes its report alone (spec 14.8.3;
// a test the fix of 2026-12-01 did not have).
func TestCustomerOfACaseOnlyReadKeepsItsMarks(t *testing.T) {
	e := listCase(t)
	e.Proj.ReadOnly = true
	log := read(t, e, "state/log.txt")
	o, err := e.Customer(true, at)
	if err != nil {
		t.Fatal(err)
	}
	if exists(e, "state/customer.yaml") || read(t, e, "state/log.txt") != log {
		t.Error("a case only read got the marks of its lists or a line of its log")
	}
	if !exists(e, o.Report.XLSX) {
		t.Error("the report is written under out/")
	}
	// The same case, as one that may be written.
	e.Proj.ReadOnly = false
	if _, err := e.Customer(true, at.Add(time.Hour)); err != nil || !exists(e, "state/customer.yaml") {
		t.Errorf("a case that may be written keeps the marks: %v", err)
	}
}

// A case that is only read: the pack chosen for a file whose vendor the
// tool cannot tell is used for this import and is not written down (a fix of
// 2026-12-01 that the test of the import of such a case did not reach).
func TestChoiceOfAPackIsNotKeptInACaseOnlyRead(t *testing.T) {
	// A file no pack knows as its own.
	e := newCase(t, map[string]string{"input/old/rt-x01.txt": "hostname rt-x01\n"})
	e.Proj.ReadOnly = true
	o, err := e.RunImport("old", "cisco_ios", at)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Source.Files) != 1 || o.Source.Files[0].Result == nil {
		t.Fatalf("the file is read with the pack chosen: %+v", o.Source.Files)
	}
	if exists(e, "state") {
		t.Error("the choice was written in a case only read")
	}
	e.Proj.ReadOnly = false
	if _, err := e.RunImport("old", "cisco_ios", at.Add(time.Minute)); err != nil || !exists(e, "state/sources.yaml") {
		t.Errorf("a case that may be written keeps the choice: %v", err)
	}
}
