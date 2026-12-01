package packs

import (
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/importer"
	"github.com/kojio145/configchief/internal/pack"
	"github.com/kojio145/configchief/internal/render"
	"github.com/kojio145/configchief/internal/schemas"
)

// The allowed VLANs of a trunk written as ALL or None are written as all and
// none are (spec 14.30.7): the word is not left out as a word without a
// number. A word that is neither stops the port and is not written.
// Made-up values.
func TestAllowedVlansWords(t *testing.T) {
	sc, err := schemas.Load()
	if err != nil {
		t.Fatal(err)
	}
	load := func(id string) *pack.Pack {
		fsys, err := FS(id)
		if err != nil {
			t.Fatal(err)
		}
		p, err := pack.Load(fsys)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	const text = "version 15.1\nhostname sw-a01\n!\ninterface GigabitEthernet1/0/1\n switchport mode trunk\n switchport trunk allowed vlan 10,20\n!\nline vty 0 4\n!\nend\n"
	out := func(to string, allowed ...string) (string, []string) {
		res, err := importer.Import(load("cisco_ios"), sc, "sample.txt", text)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range res.Data.Tables["devices"].Rows {
			r.Cells["vendor"].Values = []string{to}
		}
		sp := res.Data.Tables["switchports"].Rows
		if len(sp) != 1 || sp[0].Cells["allowed_vlans"] == nil {
			t.Fatalf("the sample has no trunk: %+v", sp)
		}
		c := sp[0].Cells["allowed_vlans"]
		o := c.Origins[0]
		c.Values, c.Origins = nil, nil
		for _, v := range allowed {
			c.Values = append(c.Values, v)
			c.Origins = append(c.Origins, o)
		}
		got, findings := render.New(load(to), sc, nil).Render(res.Data, res.Device, nil)
		var bad []string
		for _, f := range findings {
			if f.Severity == "error" {
				bad = append(bad, f.RuleID+" "+f.Message)
			}
		}
		return got.Text, bad
	}
	for _, to := range []string{"cisco_ios", "nec_qx", "nec_ix"} {
		for _, pair := range [][2]string{{"all", "ALL"}, {"none", "None"}} {
			want, wantBad := out(to, pair[0])
			got, gotBad := out(to, pair[1])
			if got != want || strings.Join(gotBad, "\n") != strings.Join(wantBad, "\n") {
				t.Errorf("%s: %s is not written as %s is\n%s\n%v", to, pair[1], pair[0], got, gotBad)
			}
			if strings.Contains(got, pair[1]) {
				t.Errorf("%s: %s is written as it stands", to, pair[1])
			}
		}
		got, bad := out(to, "10", "sample-word")
		if strings.Contains(got, "sample-word") || len(bad) == 0 {
			t.Errorf("%s: a word that is no number is written, or nothing is told\n%s\n%v", to, got, bad)
		}
	}
	for to, line := range map[string]string{"cisco_ios": " switchport trunk allowed vlan all\n", "nec_qx": " port trunk permit vlan all\n"} {
		if got, _ := out(to, "ALL"); !strings.Contains(got, line) {
			t.Errorf("%s: no line %q\n%s", to, line, got)
		}
	}
}
