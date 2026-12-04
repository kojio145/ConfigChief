package ops

import (
	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/compare"
	"github.com/kojio145/configchief/internal/model"
)

// oldRows is the comparison of one new configuration with the old one of
// its pair (spec 14.42.4).
type oldRows struct {
	pairs   []compare.RowPair
	onlyOld []compare.RowDiff
	onlyNew []compare.RowDiff
	// changed is the columns that differ, by the row of the old side.
	changed map[*model.Row]map[string]bool
}

// keepOldRows sorts a comparison with the old side by new host name. Every
// new device of a pair has an entry, also when nothing was compared.
func keepOldRows(res *compare.Result, pairs []OldPair) map[string]*oldRows {
	out := map[string]*oldRows{}
	for _, p := range pairs {
		out[p.New] = &oldRows{changed: map[*model.Row]map[string]bool{}}
	}
	of := func(dev string) *oldRows { return out[dev] }
	for _, c := range res.Cells {
		if r := of(c.Device); r != nil {
			if r.changed[c.ARow] == nil {
				r.changed[c.ARow] = map[string]bool{}
			}
			r.changed[c.ARow][c.Column] = true
		}
	}
	for _, p := range res.Pairs {
		if r := of(p.Device); r != nil {
			r.pairs = append(r.pairs, p)
		}
	}
	for _, x := range res.OnlyA {
		if r := of(x.Device); r != nil {
			r.onlyOld = append(r.onlyOld, x)
		}
	}
	for _, x := range res.OnlyB {
		if r := of(x.Device); r != nil {
			r.onlyNew = append(r.onlyNew, x)
		}
	}
	return out
}

// oldSettings gives the settings of a new configuration set beside the old
// one, and marks the lines that gave them: the rows of both sides first (in
// the order of the tables), then those the new one lacks, then those only
// the new one has. Where the device column holds the host name alone, the
// row says nothing a person compares and is left out.
func (e *Env) oldSettings(d *newConf, r *oldRows, lineOld map[int]string, oc, nc *confText) []OldSetting {
	out := []OldSetting{}
	rank := map[string]int{"": 0, OldSame: 1, OldAdded: 2, OldChanged: 3}
	markLines := func(row *model.Row, state string) int {
		t := e.Schema.Table(row.Table)
		if t == nil {
			return 0
		}
		rl := d.rows[row.Table+"\x00"+check.RefOf(t, row, "").Key]
		if rl == nil {
			return 0
		}
		for _, l := range rl.all {
			if rank[state] > rank[lineOld[l]] {
				lineOld[l] = state
			}
		}
		if len(rl.open) > 0 {
			return rl.open[0]
		}
		if len(rl.all) > 0 {
			return rl.all[0]
		}
		return 0
	}
	name := func(row *model.Row) (string, string) {
		ref, _ := e.rowRef(row)
		return e.tableTitle(row.Table), e.keyLabel(row.Table, ref.Key)
	}
	title := func(table, col string) string {
		if t := e.Schema.Table(table); t != nil {
			if c := t.Column(col); c != nil {
				return c.Title.In(e.lang())
			}
		}
		return col
	}
	shown := func(row *model.Row, col string) string {
		if t := e.Schema.Table(row.Table); t != nil {
			return check.Shown(t.Column(col), row.Cells[col])
		}
		return row.Get(col)
	}
	devCol := func(row *model.Row) string {
		if t := e.Schema.Table(row.Table); t != nil {
			return t.DeviceColumn()
		}
		return ""
	}
	for _, p := range r.pairs {
		s := OldSetting{State: OldSame}
		s.Table, s.Where = name(p.B)
		for _, col := range p.Cols {
			if col == devCol(p.B) {
				continue
			}
			diff := r.changed[p.A][col]
			if diff {
				s.State = OldChanged
			}
			s.Cells = append(s.Cells, OldValue{Column: title(p.Table, col), Old: shown(p.A, col), New: shown(p.B, col), Same: !diff})
		}
		s.Line = markLines(p.B, s.State)
		s.OldLines, s.NewLines = oc.snip(rowLineNos(p.A, "")), nc.snip(rowLineNos(p.B, ""))
		out = append(out, s)
	}
	for _, x := range r.onlyOld {
		s := OldSetting{State: OldMissing}
		s.Table, s.Where = name(x.Row)
		s.Cells = e.rowValues(x.Row, devCol(x.Row), title, shown, true)
		s.OldLines = oc.snip(rowLineNos(x.Row, ""))
		out = append(out, s)
	}
	for _, x := range r.onlyNew {
		s := OldSetting{State: OldAdded}
		s.Table, s.Where = name(x.Row)
		s.Cells = e.rowValues(x.Row, devCol(x.Row), title, shown, false)
		s.Line = markLines(x.Row, OldAdded)
		s.NewLines = nc.snip(rowLineNos(x.Row, ""))
		out = append(out, s)
	}
	return out
}

// rowValues gives the values of a row only one side has.
func (e *Env) rowValues(row *model.Row, devCol string, title func(string, string) string, shown func(*model.Row, string) string, old bool) []OldValue {
	key := map[string]bool{}
	for _, k := range row.Key {
		key[k.Name] = true
	}
	var out []OldValue
	for _, col := range row.Columns() {
		if key[col] || col == devCol {
			continue
		}
		v := shown(row, col)
		if v == "" {
			continue
		}
		ov := OldValue{Column: title(row.Table, col)}
		if old {
			ov.Old = v
		} else {
			ov.New = v
		}
		out = append(out, ov)
	}
	return out
}
