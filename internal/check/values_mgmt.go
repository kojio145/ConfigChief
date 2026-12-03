package check

import (
	"fmt"
	"strings"

	"github.com/kojio145/configchief/internal/model"
)

// The checks of the management of the device, the rest (appendix A 3.29,
// spec 14.33.2): V-300 and V-301.

// mgmtIDs are the checks mgmt runs.
var mgmtIDs = []string{"V-300", "V-301"}

// items gives the values of a cell (none when it is empty); a value that
// still holds commas is cut there.
func items(r *model.Row, col string) []string {
	var out []string
	if c := r.Cells[col]; c != nil {
		for _, v := range c.Values {
			for _, p := range strings.Split(v, ",") {
				if p = strings.TrimSpace(p); p != "" {
					out = append(out, p)
				}
			}
		}
	}
	return out
}

// mgmt looks at the tables and columns appendix A 3.29 added.
func (x *values) mgmt() {
	if x.in.Schema.Table("aaa_methods") == nil {
		return
	}
	x.aaaRefs()
	x.mgmtPairs()
}

// aaaRefs: the names AAA uses lead somewhere (V-300). A method group:<name>
// names a server group; a group names servers of its own protocol; the AAA
// list of a remote login or the console names a list of logins.
func (x *values) aaaRefs() {
	mt := x.in.Schema.Table("aaa_methods")
	gt := x.in.Schema.Table("aaa_server_groups")
	for _, r := range x.rows("aaa_methods") {
		dev := device(mt, r)
		x.tally.Look("V-300", dev, 1)
		for _, m := range items(r, "methods") {
			name, ok := strings.CutPrefix(m, "group:")
			if !ok {
				continue
			}
			if x.find("aaa_server_groups", dev, "name", name) == nil {
				x.add("V-300", mt, r, "methods", fmt.Sprintf("方式の group:%s の名前のサーバグループが、「%s」にありません", name, gt.Title.JA))
			}
		}
	}
	st := x.in.Schema.Table("aaa_servers")
	for _, g := range x.rows("aaa_server_groups") {
		dev := device(gt, g)
		x.tally.Look("V-300", dev, 1)
		for _, n := range items(g, "servers") {
			found := false
			for _, s := range x.of("aaa_servers", dev) {
				if s.Get("name") == n && s.Get("protocol") == g.Get("protocol") {
					found = true
				}
			}
			if !found {
				x.add("V-300", gt, g, "servers", fmt.Sprintf("サーバ %s が、「%s」（方式 %s）にありません", n, st.Title.JA, g.Get("protocol")))
			}
		}
	}
	login := func(dev, list string) bool {
		for _, r := range x.of("aaa_methods", dev) {
			if r.Get("kind") == "authentication" && r.Get("service") == "login" && r.Get("list") == list {
				return true
			}
		}
		return false
	}
	if rt := x.in.Schema.Table("remote_access"); rt != nil && rt.Column("auth_list") != nil {
		for _, r := range x.rows("remote_access") {
			dev := device(rt, r)
			if l := r.Get("auth_list"); l != "" && !login(dev, l) {
				x.add("V-300", rt, r, "auth_list", fmt.Sprintf("AAA のリスト %s の、ログインの認証（種類 authentication・対象 login）の行が「%s」にありません", l, mt.Title.JA))
			}
		}
	}
	dt := x.in.Schema.Table("devices")
	for _, r := range x.rows("devices") {
		dev := device(dt, r)
		if l := r.Get("console_auth_list"); l != "" && !login(dev, l) {
			x.add("V-300", dt, r, "console_auth_list", fmt.Sprintf("AAA のリスト %s の、ログインの認証（種類 authentication・対象 login）の行が「%s」にありません", l, mt.Title.JA))
		}
	}
}

// mgmtPairs: values that need another one (V-301).
func (x *values) mgmtPairs() {
	dt := x.in.Schema.Table("devices")
	mt := x.in.Schema.Table("aaa_methods")
	title := func(col string) string { return dt.Column(col).Title.JA }
	aaaOn := map[string]bool{}
	for _, r := range x.rows("devices") {
		dev := device(dt, r)
		x.tally.Look("V-301", dev, 1)
		aaaOn[dev] = r.Get("aaa") == "true"
		tell := func(col, msg string) { x.add("V-301", dt, r, col, msg) }
		if has(r, "log_rate_limit_except") && !has(r, "log_rate_limit") {
			tell("log_rate_limit_except", fmt.Sprintf("「%s」がありますが、「%s」が空です", title("log_rate_limit_except"), title("log_rate_limit")))
		}
		if has(r, "log_origin_text") && r.Get("log_origin") != "string" {
			tell("log_origin_text", fmt.Sprintf("「%s」は、「%s」が string のときだけ書けます", title("log_origin_text"), title("log_origin")))
		}
		if r.Get("log_origin") == "string" && !has(r, "log_origin_text") {
			tell("log_origin", fmt.Sprintf("「%s」が string ですが、「%s」が空です", title("log_origin"), title("log_origin_text")))
		}
		if has(r, "summer_time_rule") && !has(r, "summer_time_zone") {
			tell("summer_time_rule", fmt.Sprintf("「%s」がありますが、「%s」が空です", title("summer_time_rule"), title("summer_time_zone")))
		}
		if has(r, "console_auth_list") && !aaaOn[dev] {
			tell("console_auth_list", fmt.Sprintf("「%s」がありますが、「%s」が有効ではありません", title("console_auth_list"), title("aaa")))
		}
	}
	for _, r := range x.rows("aaa_methods") {
		dev := device(mt, r)
		tell := func(col, msg string) { x.add("V-301", mt, r, col, msg) }
		if !aaaOn[dev] {
			tell("kind", fmt.Sprintf("AAA の方式がありますが、機器の「%s」が有効ではありません", title("aaa")))
		}
		acct := r.Get("kind") == "accounting"
		if acct && !has(r, "record") {
			tell("record", "種類 accounting の行に「記録の時」がありません")
		}
		for _, col := range []string{"record", "broadcast"} {
			if !acct && has(r, col) {
				tell(col, fmt.Sprintf("「%s」は、種類 accounting の行だけに書けます", mt.Column(col).Title.JA))
			}
		}
		if r.Get("service") == "commands" && !has(r, "level") {
			tell("level", "対象 commands の行に「権限の段」がありません")
		}
		if r.Get("service") != "commands" && has(r, "level") {
			tell("level", "「権限の段」は、対象 commands の行だけに書けます")
		}
		if !has(r, "methods") && !(acct && r.Get("record") == "none") {
			tell("methods", "「方式」がありません")
		}
	}
	if rt := x.in.Schema.Table("remote_access"); rt != nil && rt.Column("auth_list") != nil {
		for _, r := range x.rows("remote_access") {
			dev := device(rt, r)
			if r.Get("auth") == "aaa" && !aaaOn[dev] {
				x.add("V-301", rt, r, "auth", fmt.Sprintf("認証が aaa ですが、機器の「%s」が有効ではありません", title("aaa")))
			}
			if has(r, "auth_list") && r.Get("auth") != "aaa" {
				x.add("V-301", rt, r, "auth_list", "「AAA のリスト」は、認証が aaa のときだけ書けます")
			}
		}
	}
}
