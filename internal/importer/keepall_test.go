package importer

import (
	"os"
	"testing"

	"github.com/kojio145/configchief/internal/pack"
)

func loadKeepAll(t *testing.T, file string) *Result {
	t.Helper()
	p, err := pack.Load(os.DirFS("testdata/keepall"))
	if err != nil {
		t.Fatalf("pack: %v", err)
	}
	for _, w := range p.Warnings {
		t.Errorf("pack warning: %s", w)
	}
	text, err := os.ReadFile("testdata/keepall/" + file)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Import(p, defs(t), file, string(text))
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	for _, l := range res.Lines {
		if l.State == Unknown {
			t.Errorf("line %d (%s) is unknown: %s", l.Line, l.Text, l.Reason)
		}
	}
	return res
}

// Where every line of the group makes a row, unused finds nothing, and the
// lines kept in x_raw are read by read_all (spec 14.44.2).
func TestKeepAllGood(t *testing.T) {
	res := loadKeepAll(t, "good.txt")
	if res.Data.Tables["platform_lines"] != nil {
		t.Error("lines were kept though every member made a row")
	}
	if n := len(res.Data.Tables["static_routes"].Rows); n != 2 {
		t.Errorf("routes = %d, not 2", n)
	}

}

// Where a part makes no row, unused counts it (a row no step used: the group
// blue and its member), read_all takes the lists of rows rows() gives, and
// every line is kept with the lines above it in "block".
func TestKeepAllBad(t *testing.T) {
	res := loadKeepAll(t, "bad.txt")
	found := false
	for _, r := range res.Data.Tables["static_routes"].Rows {
		found = found || r.Get("prefix") == "192.0.2.2/32"
	}
	if !found {
		t.Error("unused did not count 2 (the group blue and its member)")
	}
	want := [][2]string{
		{"", "group red"},
		{"group red", "member 198.51.100.1"},
		{"group red / member 198.51.100.1", "note first"},
		{"group red", "member 198.51.100.2"},
		{"", "group blue"},
		{"group blue", "member 203.0.113.9"},
	}
	tb := res.Data.Tables["platform_lines"]
	if tb == nil || len(tb.Rows) != len(want) {
		t.Fatalf("platform_lines = %v", tb)
	}
	for i, w := range want {
		r := tb.Rows[i]
		if r.Get("section") != w[0] || r.Get("line") != w[1] {
			t.Errorf("row %d = %q / %q, not %q / %q", i+1, r.Get("section"), r.Get("line"), w[0], w[1])
		}
	}
}
