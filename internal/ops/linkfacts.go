package ops

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"sync"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/convert"
)

// names gives what the pack of a vendor tells of the names of its
// interfaces (appendix B 6.1; nil: there is no such pack).
func (e *Env) names(vendor string) convert.Names {
	if p := e.Packs[vendor]; p != nil {
		return p
	}
	return nil
}

// LinkRow is what an old interface of a row of 新旧対照表（ポート） holds, as
// values: the VLAN it is the interface of, and the VLAN it is an access port
// of ("" = none). Bare tells that the old interface has no settings (or is
// shut down only): one that is not used.
type LinkRow struct {
	Vlan   string `json:"vlan"`
	Access string `json:"access"`
	Bare   bool   `json:"bare"`
}

// LinkFacts is what the table where the new interfaces are picked (spec
// 14.23, 14.24) has to know besides the sheets. The page reads these values
// and neither the sentences of the sheet nor the forms of names.
type LinkFacts struct {
	// SwitchPorts are, by new host, the ports of the built-in switch of its
	// new model (the ports with role: switch of the model of the pack).
	SwitchPorts map[string][]string `json:"switchPorts"`
	// VlanIf is, by new host, a name the new model gives the interface of a
	// VLAN on its switch, as an example (no entry: the model names none).
	VlanIf map[string]string `json:"vlanIf"`
	// Rows are the values of the rows of the sheet, by the row of the sheet.
	Rows map[int]LinkRow `json:"rows"`
}

// linkOld keeps the VLANs of the old interfaces while the files they are
// read from stay as they are: old host → interface → its values.
var linkOld struct {
	sync.Mutex
	dir, mark string
	rows      map[string]map[string]LinkRow
}

// linkMark is a mark of what the old interfaces are read from: the names,
// sizes and times of the old inputs, the choices of the files and the packs
// of the case.
func (e *Env) linkMark() string {
	h := sha256.New()
	for _, rel := range []string{"input/old", "state/sources.yaml", "packs", "project.yaml"} {
		_ = filepath.WalkDir(e.Proj.Path(rel), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			fmt.Fprintf(h, "%s|%d|%d|%v\n", path, info.Size(), info.ModTime().UnixNano(), d.IsDir())
			return nil
		})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// oldVlans reads the VLANs of the interfaces of the old devices (nil: there
// are no old inputs).
func (e *Env) oldVlans() (map[string]map[string]LinkRow, error) {
	paths, err := e.Proj.Inputs("old")
	if err != nil || len(paths) == 0 {
		return nil, err
	}
	mark := e.linkMark()
	linkOld.Lock()
	defer linkOld.Unlock()
	if linkOld.dir == e.Proj.Dir && linkOld.mark == mark {
		return linkOld.rows, nil
	}
	quiet := *e
	quiet.Tick = nil
	src, err := quiet.Import("old", "")
	if err != nil {
		return nil, err
	}
	rows := map[string]map[string]LinkRow{}
	if t := src.Data.Tables["interfaces"]; t != nil {
		for _, r := range t.Rows {
			host := r.Get("device")
			vlan, access := convert.IfVlans(src.Data, host, r)
			if vlan == "" && access == "" {
				continue
			}
			if rows[host] == nil {
				rows[host] = map[string]LinkRow{}
			}
			rows[host][r.Get("name")] = LinkRow{Vlan: vlan, Access: access}
		}
	}
	// The import may have kept the choice of a pack: the mark is taken after.
	linkOld.dir, linkOld.mark, linkOld.rows = e.Proj.Dir, e.linkMark(), rows
	return rows, nil
}

// LinkFacts tells what the table of the ports needs besides the sheets. It
// reads the old configurations when they changed since it was last asked.
func (e *Env) LinkFacts() (*LinkFacts, error) {
	out := &LinkFacts{SwitchPorts: map[string][]string{}, VlanIf: map[string]string{}, Rows: map[int]LinkRow{}}
	old, sheets, err := e.editSheets()
	if err != nil || old == nil {
		return out, err
	}
	col := func(es *book.EditSheet, key string) int {
		for i, c := range es.Columns {
			if c.Key == key {
				return i
			}
		}
		return -1
	}
	cell := func(r book.EditRow, i int) string {
		if i < 0 || i >= len(r.Cells) {
			return ""
		}
		return strings.TrimSpace(r.Cells[i])
	}
	olds := map[string][]string{} // new host → its old hosts, in order
	var ifs *book.EditSheet
	for _, es := range sheets {
		switch es.ID {
		case "@ifs":
			ifs = es
		case "@devices":
			oh, h, v, m := col(es, "old_host"), col(es, "new_host"), col(es, "new_vendor"), col(es, "new_model")
			for _, r := range es.Rows {
				host := cell(r, h)
				if host == "" || host == "-" {
					continue
				}
				if o := cell(r, oh); o != "" {
					olds[host] = append(olds[host], o)
				}
				md := e.Packs[cell(r, v)].Model(cell(r, m))
				if md == nil {
					continue
				}
				for _, p := range md.Ports {
					if p.Role != "switch" {
						continue
					}
					out.SwitchPorts[host] = append(out.SwitchPorts[host], p.Name)
					if out.VlanIf[host] == "" && p.VlanIf != "" {
						out.VlanIf[host] = p.VlanIf
					}
				}
			}
		}
	}
	if ifs == nil {
		return out, nil
	}
	now := col(ifs, "now")
	for _, r := range ifs.Rows {
		if r.Row > 0 && convert.BareNow(cell(r, now)) {
			out.Rows[r.Row] = LinkRow{Bare: true}
		}
	}
	rows, err := e.oldVlans()
	if err != nil || rows == nil {
		return out, err
	}
	h, o := col(ifs, "new_host"), col(ifs, "old_if")
	for _, r := range ifs.Rows {
		for _, host := range olds[cell(r, h)] {
			if f, ok := rows[host][cell(r, o)]; ok {
				f.Bare = out.Rows[r.Row].Bare
				out.Rows[r.Row] = f
				break
			}
		}
	}
	return out, nil
}
