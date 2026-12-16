package ops

import (
	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/convert"
	"github.com/kojio145/configchief/internal/model"
)

// fillWatched puts a new interface into the line monitors of the design data
// whose watched interface is empty because 新旧対照表（ポート） does not carry the
// old one over ("-"), and tells each as G-618 (spec 14.53). The old side is
// read only when there is such a row. The book is not written: the value to
// use is on the finding, for the balloon of the table.
//
// lone holds the rows (device \x00 key of the finding) for which no port was
// free: their G-606 says so (see noFreePort).
func (e *Env) fillWatched(bk *book.Book, ds *model.Dataset) (out []check.Finding, lone map[string]bool) {
	t := e.Schema.Table("tracks")
	if t == nil || ds.Tables["tracks"] == nil || !rewriteCase(e, bk) {
		return nil, nil
	}
	var empty []*model.Row
	for _, r := range ds.Tables["tracks"].Rows {
		if r.Get("type") == "interface" && r.Get("target") == "" {
			empty = append(empty, r)
		}
	}
	if len(empty) == 0 {
		return nil, nil
	}
	quiet := *e
	quiet.Tick = nil
	src, err := quiet.Import("old", "")
	if err != nil {
		return nil, nil
	}
	byNew := map[string]book.DeviceMap{}
	for _, d := range bk.Devices {
		if _, dup := byNew[d.NewHost]; !dup && d.NewHost != "" {
			byNew[d.NewHost] = d
		}
	}
	vendorOf := map[string]string{}
	for _, r := range rowsOf(src.Data, "devices") {
		vendorOf[r.Get("hostname")] = r.Get("vendor")
	}
	// What each new device has in use: its interfaces and the new names of
	// 新旧対照表（ポート）.
	taken := map[string]map[string]bool{}
	use := func(host, name string) {
		if taken[host] == nil {
			taken[host] = map[string]bool{}
		}
		taken[host][name] = true
	}
	for _, r := range rowsOf(ds, "interfaces") {
		use(r.Get("device"), r.Get("name"))
	}
	mapped := map[string]string{} // new host \x00 old interface → new name
	for _, m := range bk.Ifs {
		k := m.NewHost + "\x00" + m.OldIf
		if _, dup := mapped[k]; !dup {
			mapped[k] = m.NewIf
		}
		if m.NewIf != "" && m.NewIf != "-" {
			use(m.NewHost, m.NewIf)
		}
	}

	lone = map[string]bool{}
	for _, r := range empty {
		host := r.Get("device")
		d, ok := byNew[host]
		if !ok || d.OldHost == "" {
			continue
		}
		var oldIf string
		for _, o := range rowsOf(src.Data, "tracks") {
			if o.Get("device") == d.OldHost && o.Get("id") == r.Get("id") && o.Get("type") == "interface" {
				oldIf = o.Get("target")
			}
		}
		if oldIf == "" || mapped[host+"\x00"+oldIf] != "-" {
			continue
		}
		name := convert.PickWatched(src.Data, d.OldHost, oldIf, e.shapes(d.NewVendor, d.NewModel),
			e.names(vendorOf[d.OldHost]), e.names(d.NewVendor), func(n string) bool { return taken[host][n] })
		if name == "" {
			lone[host+"\x00"+check.RefOf(t, r, "target").Key] = true
			continue
		}
		use(host, name)
		ref, at := check.RefOf(t, r, "target"), check.CellAt(r, "target")
		r.Set("target", name, model.Origin{Kind: "tool"})
		msg := "回線監視 " + r.Get("id") + " が見ていた旧 IF " + oldIf + " を、新旧対照表（ポート）で「-」（持っていかない）にしていたので、空いている " +
			name + " を監視先にしました。配線が違うなら、シート「回線監視」の監視先を直してください"
		f := check.New("G-618", check.Warning, host, ref, msg, model.KV{Name: "旧 IF", Value: oldIf}, model.KV{Name: "選んだ IF", Value: name})
		f.At = at
		f.Value, f.HasValue = name, true
		out = append(out, f)
	}
	return out, lone
}

// noFreePort adds to a G-606 of the watched interface of a line monitor that
// the new model has no free port for it (spec 14.53).
func noFreePort(fs []check.Finding, lone map[string]bool) {
	for i := range fs {
		f := &fs[i]
		if f.RuleID == "G-606" && f.Ref.Table == "tracks" && lone[f.Device+"\x00"+f.Ref.Key] {
			f.Message += "（旧 IF を新旧対照表（ポート）で「-」にしていて、新しい機種に空いているポートもないため、ツールは選べませんでした）"
		}
	}
}

func rowsOf(d *model.Dataset, table string) []*model.Row {
	if d == nil || d.Tables[table] == nil {
		return nil
	}
	return d.Tables[table].Rows
}
