package check

import (
	"fmt"
	"strconv"

	"github.com/kojio145/configchief/internal/model"
)

// The checks of EIGRP (appendix A 3.28, appendix C 1.1 and 1.2): the rows
// have to fit each other (V-293, V-294), the hold time (V-295), and the two
// ends of a subnet (X-408 to X-410).

// eigrpValueIDs and eigrpCrossIDs are the checks of this file.
var (
	eigrpValueIDs = []string{"V-293", "V-294", "V-295"}
	eigrpCrossIDs = []string{"X-408", "X-409", "X-410"}
)

// eigrpKey is the key of the EIGRP of a device, a family and a VRF.
func eigrpKey(dev, fam, vrf string) string { return dev + "\x00" + fam + "\x00" + vrf }

// eigrpProcs gives the rows of EIGRP by device, family and VRF.
func eigrpProcs(rows []*model.Row) map[string]*model.Row {
	out := map[string]*model.Row{}
	for _, r := range rows {
		out[eigrpKey(r.Get("device"), r.Get("family"), r.Get("vrf"))] = r
	}
	return out
}

// eigrp runs V-293 to V-295.
func (x *values) eigrp() {
	for _, id := range eigrpValueIDs {
		x.tally.Look(id, "", 0)
	}
	procs := eigrpProcs(x.rows("eigrp_processes"))
	vrfOf := map[string]string{}
	for _, r := range x.rows("interfaces") {
		vrfOf[r.Get("device")+"\x00"+r.Get("name")] = r.Get("vrf")
	}
	v4only := func(table string, r *model.Row, cols ...string) {
		t := x.in.Schema.Table(table)
		if t == nil || r.Get("family") != "ipv6" {
			return
		}
		for _, col := range cols {
			if filled(r, col) {
				x.add("V-294", t, r, col, fmt.Sprintf("「%s」は ipv4 の行だけの設定です。EIGRP for IPv6（ipv6）の行には書けません", t.Column(col).Title.JA))
			}
		}
	}
	// metric is the set of the five values of a metric of EIGRP: all or
	// none.
	metric := func(table string, r *model.Row, what string, cols ...string) {
		t := x.in.Schema.Table(table)
		n := 0
		for _, col := range cols {
			if filled(r, col) {
				n++
			}
		}
		if n != 0 && n != len(cols) {
			for _, col := range cols {
				if !filled(r, col) {
					x.add("V-294", t, r, col, fmt.Sprintf("%sは、帯域・遅延・信頼性・負荷・MTU の 5 つを組で書きます（「%s」がありません）", what, t.Column(col).Title.JA))
					break
				}
			}
		}
	}

	if t := x.in.Schema.Table("eigrp_processes"); t != nil {
		for _, r := range x.rows("eigrp_processes") {
			x.tally.Look("V-294", r.Get("device"), 1)
			v4only("eigrp_processes", r, "auto_summary", "filter_in_acl", "filter_out_acl", "filter_in_policy")
			metric("eigrp_processes", r, "再配布のメトリックの既定", "default_metric_bandwidth", "default_metric_delay", "default_metric_reliability", "default_metric_load", "default_metric_mtu")
			if filled(r, "distance_internal") != filled(r, "distance_external") {
				col := "distance_internal"
				if filled(r, col) {
					col = "distance_external"
				}
				x.add("V-294", t, r, col, "「優先度（内部経路）」と「優先度（外部経路）」は組で書きます")
			}
			if c := r.Cells["stub"]; c != nil && len(c.Values) > 1 {
				for _, v := range c.Values {
					if v == "receive_only" {
						x.add("V-294", t, r, "stub", "スタブの receive_only（何も広告しない）は、ほかの値と並べられません")
						break
					}
				}
			}
		}
	}

	if t := x.in.Schema.Table("eigrp_interfaces"); t != nil {
		for _, r := range x.rows("eigrp_interfaces") {
			dev, fam := r.Get("device"), r.Get("family")
			vrf := vrfOf[dev+"\x00"+r.Get("if_name")]
			x.tally.Look("V-293", dev, 1)
			x.tally.Look("V-294", dev, 1)
			if procs[eigrpKey(dev, fam, vrf)] == nil {
				x.add("V-293", t, r, "family", fmt.Sprintf("シート「EIGRP」に、この機器の種類 %s・VRF「%s」（IF の VRF）の行がありません", fam, vrf),
					model.KV{Name: "VRF", Value: orNone(vrf)})
			}
			v4only("eigrp_interfaces", r, "filter_in_acl", "filter_out_acl")
			mode, key := r.Get("auth_mode"), r.Get("auth_key")
			switch {
			case mode != "" && key == "":
				x.add("V-294", t, r, "auth_key", "「認証」があるのに、「認証の鍵」がありません")
			case mode == "" && key != "":
				x.add("V-294", t, r, "auth_mode", "「認証の鍵」があるのに、「認証」（md5）がありません")
			}
			if r.Get("auth_key_id") != "" && key == "" {
				x.add("V-294", t, r, "auth_key_id", "「認証の鍵番号」は、「認証の鍵」を書いた行にだけ書けます")
			}
			hello, err1 := strconv.Atoi(r.Get("hello"))
			hold, err2 := strconv.Atoi(r.Get("hold"))
			if err1 == nil && err2 == nil {
				x.tally.Look("V-295", dev, 1)
				if hold <= hello {
					x.add("V-295", t, r, "hold", fmt.Sprintf("ホールドタイム %d 秒が、Hello の間隔 %d 秒以下です。Hello が 1 回届くまでに相手が切れたとみなされ、隣接が切れ続けます", hold, hello),
						model.KV{Name: "Hello の間隔", Value: r.Get("hello")}, model.KV{Name: "ホールドタイム", Value: r.Get("hold")})
				}
			}
		}
	}

	if t := x.in.Schema.Table("eigrp_redistribute"); t != nil {
		for _, r := range x.rows("eigrp_redistribute") {
			dev, fam, vrf, src := r.Get("device"), r.Get("family"), r.Get("vrf"), r.Get("source")
			x.tally.Look("V-293", dev, 1)
			x.tally.Look("V-294", dev, 1)
			p := procs[eigrpKey(dev, fam, vrf)]
			if p == nil {
				x.add("V-293", t, r, "family", fmt.Sprintf("シート「EIGRP」に、この機器の種類 %s・VRF「%s」の行がありません", fam, vrf),
					model.KV{Name: "VRF", Value: orNone(vrf)})
			}
			metric("eigrp_redistribute", r, "再配布のメトリック", "metric_bandwidth", "metric_delay", "metric_reliability", "metric_load", "metric_mtu")
			pid := r.Get("process_id")
			switch {
			case pid != "" && src != "ospf" && src != "eigrp":
				x.add("V-294", t, r, "process_id", "「元のプロセス番号」は、再配布する経路が ospf・eigrp の行にだけ書けます")
			case pid == "" && src == "eigrp":
				x.add("V-294", t, r, "process_id", "再配布する経路が eigrp の行には、「元のプロセス番号」（元の EIGRP の AS 番号）が要ります")
			case src == "eigrp" && p != nil && pid == p.Get("as_number"):
				x.add("V-294", t, r, "process_id", fmt.Sprintf("元の EIGRP の AS 番号 %s が、再配布を受ける EIGRP の AS 番号と同じです", pid))
			}
		}
	}
}

// eigrpPairs runs X-408 to X-410: two routers that run EIGRP (IPv4) on one
// subnet have to be in the same autonomous system, agree on the key, and
// both say hello.
func (c *cross) eigrpPairs() {
	for _, id := range eigrpCrossIDs {
		c.tally.Look(id, "", 0)
	}
	t := c.in.Schema.Table("eigrp_interfaces")
	if t == nil {
		return
	}
	procs := eigrpProcs(c.rows("eigrp_processes"))
	rows := map[*xIf]*model.Row{}
	var list []*xIf
	for _, r := range c.rows("eigrp_interfaces") {
		if r.Get("family") != "ipv4" {
			continue
		}
		if i := c.byDev[r.Get("device")][r.Get("if_name")]; i != nil {
			rows[i] = r
			list = append(list, i)
		}
	}
	passive := func(i *xIf, r *model.Row) bool {
		if v := r.Get("passive"); v != "" {
			return v == "true"
		}
		p := procs[eigrpKey(i.device, "ipv4", i.vrf)]
		return p != nil && p.Get("passive_default") == "true"
	}
	keyID := func(r *model.Row) string {
		if v := r.Get("auth_key_id"); v != "" {
			return v
		}
		return "1"
	}
	for _, a := range list {
		ra := rows[a]
		pa := procs[eigrpKey(a.device, "ipv4", a.vrf)]
		for _, b := range c.others(a) {
			rb := rows[b]
			if rb == nil {
				continue
			}
			pb := procs[eigrpKey(b.device, "ipv4", b.vrf)]
			for _, id := range eigrpCrossIDs {
				c.tally.Look(id, a.device, 1)
			}
			if pa != nil && pb != nil && both(pa.Get("as_number"), pb.Get("as_number")) {
				c.add("X-408", t, ra, "if_name", fmt.Sprintf("EIGRP の AS 番号が、同じサブネットの相手 %s（%s）と違います。隣接ができません", b.device, b.name),
					model.KV{Name: a.device, Value: pa.Get("as_number")}, model.KV{Name: b.device, Value: pb.Get("as_number")})
			}
			ka, kb := ra.Get("auth_key"), rb.Get("auth_key")
			switch {
			case (ka == "") != (kb == ""):
				c.add("X-409", t, ra, "auth_key", fmt.Sprintf("EIGRP の認証が、相手の %s（%s）と違います（片側だけに認証があります）", b.device, b.name),
					model.KV{Name: a.device, Value: none(ra.Get("auth_mode"))}, model.KV{Name: b.device, Value: none(rb.Get("auth_mode"))})
			case ka != "" && ka != kb:
				c.secrets("X-409", t, ra, "auth_key", "EIGRP の認証の鍵", fmt.Sprintf("EIGRP の認証の鍵が、相手の %s（%s）と違います", b.device, b.name),
					where(a.device, a.name), ka, where(b.device, b.name), kb)
			case ka != "" && keyID(ra) != keyID(rb):
				c.add("X-409", t, ra, "auth_key_id", fmt.Sprintf("EIGRP の認証の鍵番号が、相手の %s（%s）と違います", b.device, b.name),
					model.KV{Name: a.device, Value: keyID(ra)}, model.KV{Name: b.device, Value: keyID(rb)})
			}
			// Told on the row of the side that is passive.
			if passive(a, ra) && !passive(b, rb) {
				c.add("X-410", t, ra, "passive", fmt.Sprintf("この IF は受動（Hello を送らない）で、同じサブネットの相手 %s（%s）は受動ではありません。隣接ができません", b.device, b.name),
					model.KV{Name: where(a.device, a.name), Value: "受動"}, model.KV{Name: where(b.device, b.name), Value: "受動でない"})
			}
		}
	}
}
