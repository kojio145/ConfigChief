package ops

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/convert"
	"github.com/kojio145/configchief/internal/fsx"
	"github.com/kojio145/configchief/internal/packs"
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

// LinkFile keeps the VLANs of the old interfaces as the last import of the
// old configurations read them, with the mark of what they were read from
// (spec 14.31.7): the table of the ports does not read the configurations
// again when the tool is started anew. It is made again from the inputs
// whenever it is not there or its mark is not the one of now, so a case file
// does not carry it.
const LinkFile = "state/link_old.json"

// linkKept is what LinkFile holds.
type linkKept struct {
	Mark string                        `json:"mark"`
	Rows map[string]map[string]LinkRow `json:"rows"` // old host → interface → its values
}

// bundledMark is a mark of the packs the tool carries: another build of the
// tool may read other values from the same files.
var bundledMark = sync.OnceValue(func() string {
	h := sha256.New()
	for _, id := range packs.IDs() {
		fsys, err := packs.FS(id)
		if err != nil {
			continue
		}
		_ = fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			data, err := fs.ReadFile(fsys, path)
			if err != nil {
				return nil
			}
			fmt.Fprintf(h, "%s/%s|%d\n", id, path, len(data))
			h.Write(data)
			return nil
		})
	}
	return hex.EncodeToString(h.Sum(nil))
})

// linkMark is a mark of what the old interfaces are read from: the names,
// sizes and times of the old inputs, the choices of the files, the packs of
// the case and those of the tool.
func (e *Env) linkMark() string {
	h := sha256.New()
	fmt.Fprintf(h, "%s|%s\n", e.Version, bundledMark())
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

// linkRows gives the VLANs of the interfaces of an import of the old side:
// old host → interface → its values. An interface without a VLAN has no
// entry.
func linkRows(src *Source) map[string]map[string]LinkRow {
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
	return rows
}

// keepLinkRows keeps the VLANs an import of the old side read: for this run
// of the tool, and in LinkFile for the next one. The mark is taken now: the
// import may have kept the choice of a pack. A file that cannot be written
// only makes the next run read the configurations again; a case that is
// only read gets none.
func (e *Env) keepLinkRows(src *Source) map[string]map[string]LinkRow {
	rows, mark := linkRows(src), e.linkMark()
	linkOld.Lock()
	linkOld.dir, linkOld.mark, linkOld.rows = e.Proj.Dir, mark, rows
	linkOld.Unlock()
	if e.Proj.ReadOnly {
		return rows
	}
	if data, err := json.Marshal(linkKept{Mark: mark, Rows: rows}); err == nil {
		path := e.Proj.Path(LinkFile)
		if os.MkdirAll(filepath.Dir(path), 0o755) == nil {
			_ = fsx.WriteAtomic(path, append(data, '\n'), 0o644)
		}
	}
	return rows
}

// keptLinkRows reads LinkFile (nil: there is none, it cannot be read, or it
// is not of the inputs as they are now).
func (e *Env) keptLinkRows(mark string) map[string]map[string]LinkRow {
	data, err := os.ReadFile(e.Proj.Path(LinkFile))
	if err != nil {
		return nil
	}
	var k linkKept
	if json.Unmarshal(data, &k) != nil || k.Mark != mark || k.Rows == nil {
		return nil
	}
	return k.Rows
}

// linkImports counts how often oldVlans read the old configurations (for the
// tests).
var linkImports int

// oldVlans gives the VLANs of the interfaces of the old devices (nil: there
// are no old inputs): what this run of the tool read last, or what the last
// import kept in LinkFile, when the inputs are as they were then; if not,
// the old configurations are read again.
func (e *Env) oldVlans() (map[string]map[string]LinkRow, error) {
	paths, err := e.Proj.Inputs("old")
	if err != nil || len(paths) == 0 {
		return nil, err
	}
	mark := e.linkMark()
	linkOld.Lock()
	if linkOld.dir == e.Proj.Dir && linkOld.mark == mark {
		defer linkOld.Unlock()
		return linkOld.rows, nil
	}
	if rows := e.keptLinkRows(mark); rows != nil {
		linkOld.dir, linkOld.mark, linkOld.rows = e.Proj.Dir, mark, rows
		linkOld.Unlock()
		return rows, nil
	}
	linkImports++
	linkOld.Unlock()
	quiet := *e
	quiet.Tick = nil
	src, err := quiet.Import("old", "")
	if err != nil {
		return nil, err
	}
	return e.keepLinkRows(src), nil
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
					// The interface of the first VLAN group, as an example.
					if out.VlanIf[host] == "" && p.VlanIf != "" {
						out.VlanIf[host] = strings.ReplaceAll(p.VlanIf, "{g}", "1")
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
