package check

import (
	"fmt"

	"github.com/kojio145/configchief/internal/model"
)

// The checks of the zone-based firewall and of the old inspection (appendix
// A 3.33, appendix C 1.1): the access list of a condition (V-340), a zone
// without an interface (V-341) or in no zone pair (V-342), a zone pair
// without a policy (V-343), the columns that go together (V-344), and an
// interface in two zones (V-345). The names one row gives of another (the
// zones of a pair, its policy, the class of a policy, its parameters, the
// rules of an interface) are columns of the type ref: V-106 looks at them.

// zoneFwIDs are the checks of this file.
var zoneFwIDs = []string{"V-340", "V-341", "V-342", "V-343", "V-344", "V-345"}

// zoneFw runs V-340 to V-345.
func (x *values) zoneFw() {
	for _, id := range zoneFwIDs {
		x.tally.Look(id, "", 0)
	}
	key := func(dev, name string) string { return dev + "\x00" + name }

	// V-340: the access list of a condition is an IPv4 or an IPv6 one.
	if t := x.in.Schema.Table("fw_class_matches"); t != nil {
		lists := map[string]bool{}
		for _, r := range x.rows("acls") {
			lists[key(r.Get("device"), r.Get("name"))] = true
		}
		for _, r := range x.rows("ipv6_acl_entries") {
			lists[key(r.Get("device"), r.Get("acl"))] = true
		}
		// The application of a class: its conditions are application
		// conditions, and only those.
		appOf := map[string]string{}
		for _, r := range x.rows("fw_classes") {
			appOf[key(r.Get("device"), r.Get("name"))] = r.Get("app")
		}
		for _, r := range x.rows("fw_class_matches") {
			dev := r.Get("device")
			x.tally.Look("V-344", dev, 1)
			n := 0
			for _, col := range []string{"protocol", "acl", "class_ref", "app_match"} {
				if filled(r, col) {
					n++
				}
			}
			if n != 1 {
				x.add("V-344", t, r, "protocol", fmt.Sprintf("条件（プロトコル・ACL・ほかのクラス・アプリケーションの条件）は 1 行に 1 つだけ書きます（今は %d 個）", n))
			} else if app, ok := appOf[key(dev, r.Get("class"))]; ok && (app != "") != filled(r, "app_match") {
				if app != "" {
					x.add("V-344", t, r, "app_match", fmt.Sprintf("クラス「%s」はアプリケーション %s のクラスなので、条件は「アプリケーションの条件」に書きます", r.Get("class"), app))
				} else {
					x.add("V-344", t, r, "app_match", fmt.Sprintf("「アプリケーションの条件」は、アプリケーションのクラスだけに書けます（クラス「%s」にアプリケーションがありません）", r.Get("class")))
				}
			}
			if acl := r.Get("acl"); acl != "" {
				x.tally.Look("V-340", dev, 1)
				if !lists[key(dev, acl)] {
					x.add("V-340", t, r, "acl", fmt.Sprintf("ACL「%s」が、この機器の シート「ACL」にも「IPv6 フィルタ」にもありません", acl),
						model.KV{Name: "ACL", Value: acl})
				}
			}
		}
	}

	// V-341, V-342, V-345: the zones, their interfaces and their pairs.
	paired := map[string]bool{}
	for _, r := range x.rows("fw_zone_pairs") {
		paired[key(r.Get("device"), r.Get("source"))] = true
		paired[key(r.Get("device"), r.Get("destination"))] = true
	}
	if t := x.in.Schema.Table("fw_zones"); t != nil {
		zoneOf := map[string]string{}
		for _, r := range x.rows("fw_zones") {
			dev, name := r.Get("device"), r.Get("name")
			for _, id := range []string{"V-341", "V-342", "V-345"} {
				x.tally.Look(id, dev, 1)
			}
			var ifs []string
			if c := r.Cells["interfaces"]; c != nil {
				for _, v := range c.Values {
					if v != "" {
						ifs = append(ifs, v)
					}
				}
			}
			// The zone "default" takes the interfaces put in no zone: it
			// lists none.
			if len(ifs) == 0 && name != "default" {
				x.add("V-341", t, r, "interfaces", fmt.Sprintf("ゾーン「%s」に属する IF がありません", name))
			}
			if (len(ifs) > 0 || name == "default") && !paired[key(dev, name)] {
				x.add("V-342", t, r, "name", fmt.Sprintf("ゾーン「%s」が、どのゾーンの組にも出てきません（このゾーンの IF は、ほかのゾーンの IF と通信できません）", name))
			}
			for _, ifn := range ifs {
				if other, ok := zoneOf[key(dev, ifn)]; ok && other != name {
					x.add("V-345", t, r, "interfaces", fmt.Sprintf("IF %s が、ゾーン「%s」と「%s」の両方に入っています（1 つの IF は 1 つのゾーンだけ）", ifn, other, name),
						model.KV{Name: "IF", Value: ifn})
					continue
				}
				zoneOf[key(dev, ifn)] = name
			}
		}
	}

	// V-343: a pair without a policy lets nothing pass. V-344: the device
	// itself on both sides.
	if t := x.in.Schema.Table("fw_zone_pairs"); t != nil {
		for _, r := range x.rows("fw_zone_pairs") {
			dev := r.Get("device")
			x.tally.Look("V-343", dev, 1)
			x.tally.Look("V-344", dev, 1)
			if !filled(r, "policy") {
				x.add("V-343", t, r, "policy", fmt.Sprintf("ゾーンの組「%s」にポリシーがありません（%s から %s への通信は、すべて捨てられます）", r.Get("name"), r.Get("source"), r.Get("destination")))
			}
			if r.Get("source") == "self" && r.Get("destination") == "self" {
				x.add("V-344", t, r, "destination", "送信元と宛先の両方を self（機器自身）にはできません")
			}
		}
	}

	// V-344: what goes with which action.
	if t := x.in.Schema.Table("fw_policies"); t != nil {
		for _, r := range x.rows("fw_policies") {
			x.tally.Look("V-344", r.Get("device"), 1)
			act := r.Get("action")
			// An application policy allows or resets; a policy of a zone
			// pair inspects, passes or drops, and only an inspect class
			// takes an application policy.
			if r.Get("app") != "" {
				if act == "inspect" || act == "pass" || act == "drop" {
					x.add("V-344", t, r, "action", fmt.Sprintf("アプリケーション %s のポリシーの動作は allow・reset です（%s はゾーンの組のポリシーの動作です）", r.Get("app"), act))
				}
				for _, col := range []string{"parameter", "police_rate", "police_burst", "app_policy"} {
					if filled(r, col) {
						x.add("V-344", t, r, col, fmt.Sprintf("「%s」は、アプリケーションのポリシーには書けません", t.Column(col).Title.JA))
					}
				}
				continue
			}
			if act == "allow" || act == "reset" {
				x.add("V-344", t, r, "action", fmt.Sprintf("動作 %s は、アプリケーションのポリシーだけに書けます", act))
			}
			if filled(r, "app_policy") && act != "inspect" {
				x.add("V-344", t, r, "app_policy", "「アプリケーションの検査のポリシー」は、動作が inspect のクラスだけに書けます")
			}
			if act == "inspect" {
				if r.Get("log") == "true" {
					x.add("V-344", t, r, "log", "「記録する」は、動作が pass・drop のときだけ書けます（inspect の記録は、検査の設定の「通信の記録を出す」です）")
				}
			} else {
				for _, col := range []string{"parameter", "police_rate", "police_burst"} {
					if filled(r, col) {
						x.add("V-344", t, r, col, fmt.Sprintf("「%s」は、動作が inspect のときだけ書けます", t.Column(col).Title.JA))
					}
				}
				if act == "" && r.Get("log") == "true" {
					x.add("V-344", t, r, "log", "「記録する」は、動作（pass・drop）と一緒に書きます")
				}
			}
			if act == "inspect" && filled(r, "police_burst") && !filled(r, "police_rate") {
				x.add("V-344", t, r, "police_burst", "「絞るバースト（バイト）」は、「絞る速さ（bps）」と組で書きます")
			}
		}
	}

	// V-344: the name of a set of parameters, and the values of a kind.
	if t := x.in.Schema.Table("fw_parameters"); t != nil {
		for _, r := range x.rows("fw_parameters") {
			x.tally.Look("V-344", r.Get("device"), 1)
			kind := r.Get("kind")
			switch {
			case kind == "map" && !filled(r, "name"):
				x.add("V-344", t, r, "name", "種類が map の行には、名前が要ります（全体に効く設定は global）")
			case kind == "device" && filled(r, "name"):
				x.add("V-344", t, r, "name", "種類が device の行は機器に 1 つなので、名前を書きません（名前を付けた設定は、種類を map にします。古い検査の VRF ごとの設定は、種類 classic の名前に VRF を書きます）")
			}
			for _, c := range []string{"tcp_idle", "tcp_finwait", "tcp_synwait", "udp_idle", "icmp_idle"} {
				if filled(r, c+"_ageout") && !filled(r, c) {
					x.add("V-344", t, r, c+"_ageout", fmt.Sprintf("「%s」は、「%s」と組で書きます", t.Column(c+"_ageout").Title.JA, t.Column(c).Title.JA))
				}
			}
			if filled(r, "sessions_rate_time") != (filled(r, "sessions_rate_high") || filled(r, "sessions_rate_low")) {
				x.add("V-344", t, r, "sessions_rate_time", "「新しい通信の数を数える時間（秒）」と「決めた時間の新しい通信の数」は組で書きます")
			}
			if (filled(r, "log_summary_flows") || filled(r, "log_summary_interval")) && r.Get("log_summary") != "true" {
				x.add("V-344", t, r, "log_summary", "「まとめる通信の数」「まとめを記録する間隔」は、「捨てた通信のまとめを記録する」が有効のときだけ書けます")
			}
			if kind != "classic" && filled(r, "tcp_block_non_session") {
				x.add("V-344", t, r, "tcp_block_non_session", "「検査していない TCP を捨てる」は、古い検査（classic）の行だけに書けます")
			}
			if kind != "map" && filled(r, "sessions_max") {
				x.add("V-344", t, r, "sessions_max", "「通信の数の上限」は、種類が map の行だけに書けます")
			}
			if kind == "classic" && filled(r, "zone_mismatch_drop") {
				x.add("V-344", t, r, "zone_mismatch_drop", "「ゾーンの組が合わない通信を捨てる」は、古い検査（classic）の行には書けません")
			}
			if filled(r, "tcp_host_block_time") && !filled(r, "tcp_host_max_incomplete") {
				x.add("V-344", t, r, "tcp_host_block_time", "「超えた宛先を止める時間（分）」は、「1 つの宛先への確立前の TCP の数」と組で書きます")
			}
		}
	}

	// V-344: the traffic of the device itself is a matter of three protocols.
	if t := x.in.Schema.Table("fw_inspect_rules"); t != nil {
		for _, r := range x.rows("fw_inspect_rules") {
			x.tally.Look("V-344", r.Get("device"), 1)
			if p := r.Get("protocol"); r.Get("router_traffic") == "true" && p != "tcp" && p != "udp" && p != "h323" {
				x.add("V-344", t, r, "router_traffic", "「機器自身の通信も検査する」は、プロトコルが tcp・udp・h323 の行だけに書けます")
			}
			if filled(r, "java_list") && r.Get("protocol") != "http" {
				x.add("V-344", t, r, "java_list", "「Java を許す送信元の ACL」は、プロトコルが http の行だけに書けます")
			}
		}
	}
}
