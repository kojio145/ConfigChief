package importer

import (
	"os"
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/pack"
)

func loadM29(t *testing.T, file string) *Result {
	t.Helper()
	p, err := pack.Load(os.DirFS("testdata/m29"))
	if err != nil {
		t.Fatalf("pack: %v", err)
	}
	for _, w := range p.Warnings {
		t.Errorf("pack warning: %s", w)
	}
	text, err := os.ReadFile("testdata/m29/" + file)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Import(p, defs(t), file, string(text))
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	return res
}

func lineAt(t *testing.T, res *Result, n int, text string) LineState {
	t.Helper()
	l := res.Lines[n-1]
	if strings.TrimSpace(l.Text) != text {
		t.Fatalf("line %d is %q, not %q", n, l.Text, text)
	}
	return l
}

// A block whose closing mark never comes takes no line as read: neither its
// first line nor what stands below it (B6).
func TestUnclosedBlock(t *testing.T) {
	res := loadM29(t, "unclosed.txt")
	for n := 3; n <= len(res.Lines); n++ {
		l := res.Lines[n-1]
		if l.Separator {
			t.Errorf("line %d (%s) is a separator: it may be the text of the banner", n, l.Text)
		}
		if l.State != Unknown || l.Reason != "終わりの印がありません" {
			t.Errorf("line %d (%s): %s, %q", n, l.Text, l.State, l.Reason)
		}
	}
	if got := cell(t, res, "devices", "hostname=rt-m29", "banner"); got != "" {
		t.Errorf("the banner went into the data: %q", got)
	}
	if res.Data.Tables["interfaces"] != nil {
		t.Error("a line below the open banner made a row")
	}
}

// A second block of the same setting is the same setting only if its lines
// are the same; one that differs stays unknown and changes nothing (B5).
func TestSameAs(t *testing.T) {
	res := loadM29(t, "main.txt")
	head := lineAt(t, res, 15, "lines 5 15")
	if head.State != Taken || head.RuleID != "lines.more" || !strings.Contains(head.Reason, "12 行目と同じ設定") || len(head.Refs) == 0 {
		t.Errorf("the block with the same lines: %+v", head)
	}
	if l := lineAt(t, res, 16, "auth  local"); l.State != Taken || l.RuleID != "lines.auth" || len(l.Refs) == 0 {
		t.Errorf("a line of the block with the same lines: %+v", l)
	}
	other := lineAt(t, res, 18, "lines 16 31")
	if other.State != Unknown || !strings.Contains(other.Reason, "12 行目（lines 0 4）と下の行が違います") {
		t.Errorf("the block with other lines: %+v", other)
	}
	for n := 19; n <= 20; n++ {
		if l := res.Lines[n-1]; l.State != Unknown {
			t.Errorf("line %d below the block with other lines: %s", n, l.State)
		}
	}
	if got := cell(t, res, "remote_access", "device=rt-m29", "auth"); got != "local" {
		t.Errorf("auth = %q: the later block wrote over the first", got)
	}
	for _, w := range res.Warnings {
		if strings.Contains(w, "remote_access") {
			t.Errorf("warning: %s", w)
		}
	}
}

// The same line twice puts its value into a list once; what one line names
// is kept as written (C8).
func TestListNoDouble(t *testing.T) {
	res := loadM29(t, "main.txt")
	if got := cell(t, res, "interfaces", "device=rt-m29,name=GigabitEthernet0/1", "dhcp_relay"); got != "192.0.2.67,192.0.2.68,192.0.2.69" {
		t.Errorf("dhcp_relay = %q", got)
	}
	for n := 6; n <= 7; n++ {
		if l := lineAt(t, res, n, "helper 192.0.2.67"); l.State != Taken || len(l.Refs) == 0 {
			t.Errorf("line %d: %+v", n, l)
		}
	}
}

// The warning about a second value names the row and the first line.
func TestSecondValueWarning(t *testing.T) {
	res := loadM29(t, "main.txt")
	want := "5 行目: interfaces（device=rt-m29,name=GigabitEthernet0/1）の description に 2 回目の値が入りました（1 回目は 4 行目「description first text」。後の値「second text」を使います）"
	for _, w := range res.Warnings {
		if w == want {
			return
		}
	}
	t.Errorf("warnings:\n%s\nwant:\n%s", strings.Join(res.Warnings, "\n"), want)
}

// A line that only differs from a rule in upper and lower case says so; a
// rule that says itself why it leaves a line is quoted as it is.
func TestUnknownReasons(t *testing.T) {
	res := loadM29(t, "main.txt")
	if l := lineAt(t, res, 9, "Description upper case"); l.State != Unknown || !strings.Contains(l.Reason, "大文字と小文字") || !strings.Contains(l.Reason, "if.description") {
		t.Errorf("upper case: %+v", l)
	}
	if l := lineAt(t, res, 10, "forbidden thing"); l.State != Unknown || l.Reason != "この機器では thing を使えません" {
		t.Errorf("fail(): %+v", l)
	}
	if l := lineAt(t, res, 20, "timeout 10"); strings.Contains(l.Reason, "大文字") {
		t.Errorf("a line below an unknown line: %q", l.Reason)
	}
}

// A step with "each" that fails at a later item leaves no row of the items
// before it (the rows of another line stay).
func TestEachAllOrNone(t *testing.T) {
	res := loadM29(t, "main.txt")
	var got []string
	if tb := res.Data.Tables["static_routes"]; tb != nil {
		for _, r := range tb.Rows {
			got = append(got, r.Get("prefix")+" "+r.Get("description"))
		}
	}
	if len(got) != 1 || got[0] != "203.0.113.0/25 G2" {
		t.Errorf("routes = %q", got)
	}
	if l := lineAt(t, res, 22, "group G1 198.51.100.0/25 nonsense"); l.State != Unknown || len(l.Refs) != 0 {
		t.Errorf("the line of the failed step: %+v", l)
	}
	if l := lineAt(t, res, 23, "group G2 203.0.113.0/25"); l.State != Taken {
		t.Errorf("the line of the other step: %+v", l)
	}
}

// In a log, a line of the configuration that starts like the prompt does not
// end the output where the vendor has an end mark, and the result tells
// which command was used (C10).
func TestLogPromptInBanner(t *testing.T) {
	res := loadM29(t, "log.txt")
	if res.Device != "rt-m29" {
		t.Errorf("device = %q", res.Device)
	}
	if got := cell(t, res, "interfaces", "device=rt-m29,name=GigabitEthernet0/1", "description"); got != "after the banner" {
		t.Errorf("the line after the banner: %q", got)
	}
	if l := lineAt(t, res, 12, "rt-m29>show clock"); !l.Outside {
		t.Errorf("the prompt after the end mark: %+v", l)
	}
	u := res.Log
	if u == nil || u.Line != 4 || u.Command != "show config" || u.First != 5 || u.Last != 11 || len(u.Shows) != 2 || u.Shows[0] != (LogShow{1, "show saved"}) {
		t.Fatalf("log = %+v", u)
	}
	told := false
	for _, w := range res.Warnings {
		told = told || strings.Contains(w, "最後のもの（4 行目「show config」）")
	}
	if !told {
		t.Errorf("warnings = %q", res.Warnings)
	}
	if plain := loadM29(t, "main.txt"); plain.Log != nil {
		t.Errorf("a text that is no log: %+v", plain.Log)
	}
}

// A lookup that hits two rows uses the first: the line of the other row is
// not read because of it (it stays unknown, with the warning). covering
// looks only among the rows that have the named value (M30).
func TestLookupTakesOneRow(t *testing.T) {
	res := loadM29(t, "lookup.txt")
	if l := lineAt(t, res, 3, "tag sample 7"); l.State != Taken {
		t.Errorf("the row that was used: %s, %q", l.State, l.Reason)
	}
	if l := lineAt(t, res, 4, "tag sample 8"); l.State != Unknown {
		t.Errorf("the row that was hit and not used: %s, %q", l.State, l.Reason)
	}
	if got := cell(t, res, "static_routes", "device=rt-m30,vrf=,prefix=192.0.2.7/32,next_hop=192.0.2.1,out_if=", "description"); got != "sample" {
		t.Errorf("the route of the tag: %q", got)
	}
	// The network of the zone of the host, though another zone has a more
	// specific one; that one is used by nothing.
	if got := cell(t, res, "static_routes", "device=rt-m30,vrf=,prefix=198.51.100.0/24,next_hop=198.51.100.5,out_if=", "prefix"); got != "198.51.100.0/24" {
		t.Errorf("the route of the host: %q", got)
	}
	if l := lineAt(t, res, 7, "net red 198.51.100.0/24"); l.State != Taken {
		t.Errorf("the network of the zone: %s, %q", l.State, l.Reason)
	}
	if l := lineAt(t, res, 8, "net blue 198.51.100.0/25"); l.State != Unknown {
		t.Errorf("the network of another zone: %s, %q", l.State, l.Reason)
	}
}

// A template "each" of the import includes a template of the pack, as a
// step of the adaptation does (appendix B 3.6).
func TestEachIncludesTemplate(t *testing.T) {
	p, err := pack.Load(os.DirFS("testdata/incl"))
	if err != nil {
		t.Fatalf("pack: %v", err)
	}
	text, err := os.ReadFile("testdata/incl/main.txt")
	if err != nil {
		t.Fatal(err)
	}
	res, err := Import(p, defs(t), "main.txt", string(text))
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	var got []string
	if tb := res.Data.Tables["static_routes"]; tb != nil {
		for _, r := range tb.Rows {
			got = append(got, r.Get("prefix"))
		}
	}
	if len(got) != 2 || got[0] != "198.51.100.0/24" || got[1] != "203.0.113.0/24" {
		t.Errorf("routes = %q, warnings = %q", got, res.Warnings)
	}
}
