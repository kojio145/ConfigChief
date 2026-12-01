package packs

import (
	"strings"
	"testing"

	"github.com/kojio145/configchief/internal/pack"
	"github.com/kojio145/configchief/internal/packtest"
	"github.com/kojio145/configchief/internal/schemas"
)

// A step of adapt.yaml that stops (fail): the configuration is not a whole
// one (it is kept out of configs/), the finding names the table and the row
// and holds neither the expression nor the id of the step (M30).
func TestAdaptFailIsNotWhole(t *testing.T) {
	sc, err := schemas.Load()
	if err != nil {
		t.Fatal(err)
	}
	fsys, err := FS("nec_ix")
	if err != nil {
		t.Fatal(err)
	}
	p, err := pack.Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	cases, err := packtest.RunRender(p, sc, fsys)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		if c.Name != "trunk_taken_failed" {
			continue
		}
		// (Here the template stops as well, so the unread cells are not
		// looked for; with a step alone they are: the cross-vendor tests
		// of internal/ops see G-602 beside such a G-601.)
		if !c.Output.Failed || !c.Output.Unfit {
			t.Errorf("failed %v, unfit %v", c.Output.Failed, c.Output.Unfit)
		}
		told := false
		for _, f := range c.Findings {
			if f.RuleID != "G-601" || !strings.Contains(f.Message, "adapt.yaml") {
				continue
			}
			told = true
			want := "パック nec_ix の置き換え（adapt.yaml）: 表「スイッチポート」の行（if_name=GigaEthernet2:port2）: トランクのポート GigaEthernet2:port2 を VLAN グループ 2 にして書きますが"
			if !strings.HasPrefix(f.Message, want) || strings.Contains(f.Message, "{{") || strings.Contains(f.Message, "sw.trunk") {
				t.Errorf("the finding: %s", f.Message)
			}
		}
		if !told {
			t.Error("no finding of the step that stopped")
		}
		return
	}
	t.Fatal("the test trunk_taken_failed is not there")
}
