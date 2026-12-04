package packs

import (
	"archive/zip"
	"bytes"
	"io"
	"io/fs"
	"sort"
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/importer"
	"github.com/kojio145/configchief/internal/pack"
	"github.com/kojio145/configchief/internal/render"
	"github.com/kojio145/configchief/internal/schemas"
)

// Spec 14.44.2, the sixth round: where a part of the IPsec of a Cisco device
// makes no row, every line of it is kept as the device writes it in
// platform_lines, the keys in the secrets of the line. Read, written back
// and read again, it gives the same rows; the book the tool masks and the
// findings keep no key.
func TestCiscoIPsecKeptAsItIs(t *testing.T) {
	fsys, err := FS("cisco_ios")
	if err != nil {
		t.Fatal(err)
	}
	p, err := pack.Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	sc, err := schemas.Load()
	if err != nil {
		t.Fatal(err)
	}
	text, err := fs.ReadFile(fsys, "tests/import/unread_ipsec_forms/input.txt")
	if err != nil {
		t.Fatal(err)
	}
	res, err := importer.Import(p, sc, "rt-u10.txt", string(text))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range res.Lines {
		if l.State == importer.Unknown {
			t.Errorf("line %d (%s) is unknown: %s", l.Line, l.Text, l.Reason)
		}
	}
	if tb := res.Data.Tables["ipsec_tunnels"]; tb != nil && len(tb.Rows) > 0 {
		t.Errorf("rows of IPsec were made: %d", len(tb.Rows))
	}
	keys := []string{"dummy-psk-forms-a", "dummy-psk-forms-b", "dummy-psk-forms-c", "dummy-psk-forms-d", "dummy-psk-forms-e",
		"dummy-session-key-in-a", "dummy-session-key-out-b"}
	plt := res.Data.Tables["platform_lines"]
	sec := sc.Table("platform_lines").Column("secret")
	var before []string
	for _, r := range plt.Rows {
		if r.Get("vendor") != "cisco_ios" {
			continue
		}
		for _, k := range keys {
			if strings.Contains(r.Get("line"), k) {
				t.Errorf("a key stands in the line: %q", r.Get("line"))
			}
			if s := check.Shown(sec, r.Cells["secret"]); strings.Contains(s, k) {
				t.Errorf("a finding would show the key: %q", s)
			}
		}
		before = append(before, r.Get("if_name")+"|"+r.Get("section")+"|"+r.Get("line")+"|"+r.Get("secret"))
	}

	// Written back and read again: the same lines, those at the top in the
	// same order (the interfaces are written in an order of their own).
	rr := render.New(p, sc, nil)
	out, findings := rr.Render(res.Data, res.Device, nil)
	if out.Failed {
		t.Fatalf("the text is not whole: %v", findings)
	}
	for _, f := range rr.RoundTrip(out) {
		if f.Severity != "info" {
			t.Errorf("round trip: %s %s", f.RuleID, f.Message)
		}
	}
	for _, k := range keys {
		if !strings.Contains(out.Text, k) {
			t.Errorf("the key %s is not written back", k)
		}
	}
	again, err := importer.Import(p, sc, "rt-u10.txt", out.Text)
	if err != nil {
		t.Fatal(err)
	}
	var after []string
	for _, r := range again.Data.Tables["platform_lines"].Rows {
		if r.Get("vendor") == "cisco_ios" {
			after = append(after, r.Get("if_name")+"|"+r.Get("section")+"|"+r.Get("line")+"|"+r.Get("secret"))
		}
	}
	sort.Strings(before[len(before)-4:])
	sort.Strings(after[len(after)-4:])
	if strings.Join(before, "\n") != strings.Join(after, "\n") {
		t.Errorf("read again:\n%s\nnot\n%s", strings.Join(after, "\n"), strings.Join(before, "\n"))
	}

	// The masked book keeps no key.
	data, _, err := book.Update(nil, "parameters.xlsx", sc, "ja", book.Change{Data: res.Data})
	if err != nil {
		t.Fatal(err)
	}
	masked, _, err := book.MaskSecrets(data, "parameters.xlsx", sc, "ja")
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(masked), int64(len(masked)))
	if err != nil {
		t.Fatal(err)
	}
	var all strings.Builder
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		rc.Close()
		all.Write(b)
	}
	for _, k := range keys {
		if strings.Contains(all.String(), k) {
			t.Errorf("%s is in the masked book", k)
		}
	}
	if !strings.Contains(all.String(), "crypto isakmp key 0 &lt;secret-1&gt; address 198.51.100.20") {
		t.Error("the line with the place of its key is not in the book")
	}
}
