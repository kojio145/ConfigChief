package ops

import (
	"github.com/kojio145/configchief/internal/check"
	"github.com/kojio145/configchief/internal/model"
)

// FindingOld is the lines of the old configuration a finding of a
// renewal goes back to (spec 14.52): the file, and the lines of the column
// of the row (or the lines that opened the row), with the lines they go
// below. The rows of the old side are those of the rewriting report: the
// old configurations read and renamed by 新旧対照表. Nil when the case is
// not one of renewal, or no old row has the key of the finding.
type FindingOld struct {
	File  string
	Lines []ConfLine
}

// oldIndex finds the rows of the old side by device, table and key.
type oldIndex struct {
	rows  map[string]*model.Row // device \x00 table \x00 key → row
	confs map[string]*confText  // new host → its old configuration
	files map[string]string     // new host → the path of its old file
}

// FindingOld gives the old lines of a finding of a generation (nil if none).
func (e *Env) FindingOld(o *GenerateOutcome, f check.Finding) *FindingOld {
	if o == nil || o.rewrite == nil || o.rewrite.applied == nil || f.Ref.Table == "" || f.Device == "" {
		return nil
	}
	x := o.rewrite.index(e)
	row := x.rows[f.Device+"\x00"+f.Ref.Table+"\x00"+f.Ref.Key]
	if row == nil {
		return nil
	}
	lines := x.confs[f.Device].snip(rowLineNos(row, f.Ref.Column))
	if len(lines) == 0 {
		return nil
	}
	return &FindingOld{File: x.files[f.Device], Lines: lines}
}

func (in *rewriteInput) index(e *Env) *oldIndex {
	if in.old != nil {
		return in.old
	}
	x := &oldIndex{rows: map[string]*model.Row{}, confs: map[string]*confText{}, files: map[string]string{}}
	in.old = x
	a := in.applied
	for name, tab := range a.Data.Tables {
		t := e.Schema.Table(name)
		if t == nil || t.DeviceColumn() == "" {
			continue
		}
		for _, r := range tab.Rows {
			k := r.Get(t.DeviceColumn()) + "\x00" + name + "\x00" + check.RefOf(t, r, "").Key
			if x.rows[k] == nil {
				x.rows[k] = r
			}
		}
	}
	for old, host := range a.Hosts {
		if f := in.src.File(old); f != nil {
			x.confs[host] = e.confOf(f.Result)
			x.files[host] = f.Path
		}
	}
	return x
}
