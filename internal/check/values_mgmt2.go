package check

import (
	"fmt"

	"github.com/kojio145/configchief/internal/model"
	"github.com/kojio145/configchief/internal/schema"
)

// The check of the management of the device, what M31 left (appendix A
// 3.34, spec 14.34.2): V-356. The other checks of the section (V-350 to
// V-355) stand with the table definitions.

// mgmt2IDs are the checks mgmt2 runs.
var mgmt2IDs = []string{"V-356"}

// mgmt2: the names the SNMP groups, the command schedules and the web
// server use lead somewhere (V-356, a warning: a view may be one the device
// has by itself). A view of a group or of a community names an SNMP view; a
// schedule names scheduled commands; the trustpoint of HTTPS names a
// trustpoint.
func (x *values) mgmt2() {
	gt := x.in.Schema.Table("snmp_groups")
	if gt == nil {
		return
	}
	vt := x.in.Schema.Table("snmp_views")
	view := func(t *schema.Table, r *model.Row, dev, col string) {
		v := r.Get(col)
		if v != "" && x.find("snmp_views", dev, "name", v) == nil {
			x.add("V-356", t, r, col, fmt.Sprintf("ビュー %s が、「%s」にありません（機器が初めから持つビューなら、このままでかまいません）", v, vt.Title.JA))
		}
	}
	for _, r := range x.rows("snmp_groups") {
		dev := device(gt, r)
		x.tally.Look("V-356", dev, 1)
		for _, c := range []string{"read_view", "write_view", "notify_view"} {
			view(gt, r, dev, c)
		}
	}
	ct := x.in.Schema.Table("snmp_communities")
	for _, r := range x.rows("snmp_communities") {
		dev := device(ct, r)
		x.tally.Look("V-356", dev, 1)
		view(ct, r, dev, "view")
	}
	ot := x.in.Schema.Table("kron_occurrences")
	pt := x.in.Schema.Table("kron_policies")
	for _, r := range x.rows("kron_occurrences") {
		dev := device(ot, r)
		x.tally.Look("V-356", dev, 1)
		for _, n := range items(r, "policies") {
			if x.find("kron_policies", dev, "name", n) == nil {
				x.add("V-356", ot, r, "policies", fmt.Sprintf("打つコマンドの名前 %s が、「%s」にありません", n, pt.Title.JA))
			}
		}
	}
	mt := x.in.Schema.Table("mgmt_settings")
	tt := x.in.Schema.Table("pki_trustpoints")
	for _, r := range x.rows("mgmt_settings") {
		dev := device(mt, r)
		x.tally.Look("V-356", dev, 1)
		if n := r.Get("https_trustpoint"); n != "" && x.find("pki_trustpoints", dev, "name", n) == nil {
			x.add("V-356", mt, r, "https_trustpoint", fmt.Sprintf("証明書の置き場所 %s が、「%s」にありません（機器が自分で作る自己署名のものなら、セルを空にします）", n, tt.Title.JA))
		}
	}
}
