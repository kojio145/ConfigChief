package check

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode"

	"github.com/kojio145/configchief/internal/model"
	"github.com/kojio145/configchief/internal/schema"
	"github.com/kojio145/configchief/internal/tmpl"
)

// PackModels is what a vendor pack knows of its models (appendix B 6.1),
// for the checks of the model (appendix C 1.1: V-111, V-114, V-116, G-607).
type PackModels struct {
	// IDs are the IDs of the models; empty: the pack has no models.yaml.
	IDs []string
	// Fits tells whether a device of the model may have an interface of
	// that name: a port of the model, or a logical interface the pack knows.
	Fits func(model, ifname string) bool
	// Unsupported gives what the model does not have.
	Unsupported func(model string) []Unsupported
	// IfKind gives the kind of an interface of that name as the pack knows
	// its names ("" if it does not); nil = not known.
	IfKind func(ifname string) string
	// LocalAccessVLAN tells whether the access VLAN of the port of that
	// name is a number of the device only, not the VLAN ID of a frame
	// (X-384, X-389); nil = no port is.
	LocalAccessVLAN func(ifname string) bool
	// ACLConditionIgnoresAction: on the devices of the vendor, a list used
	// as a condition of QoS or of policy routing matches by its deny lines
	// too (V-292).
	ACLConditionIgnoresAction bool
	// Since are the functions the pack writes that came with a version of
	// the software (G-615, G-616); the versions are compared by Compare.
	Since []Since
	// Series are the series of the models of the vendor, apart from the
	// shape of the ports (G-607, G-617).
	Series []Series
	// Compare compares two versions (-1, 0, 1), false if either cannot be
	// read; nil: the versions are not compared.
	Compare func(a, b string) (int, bool)
}

// Since is a function that came with a version of the software of the
// vendor: the rows of Table whose Column has a value (any row if Column is
// empty) and for which When is true (any if When is empty) use it.
type Since struct {
	Name, Version, Table, Column, When string
}

// Series is a series of the models of a vendor: a device names it by ID or
// by one of Titles; Unsupported are what it does not have.
type Series struct {
	ID          string
	Titles      []string
	Unsupported []Unsupported
}

// TargetSeriesColumn is the column of the devices table that names the
// series of the device the configuration is for.
const TargetSeriesColumn = "target_series"

// seriesOf gives the series of the pack a device names (spaces around and
// upper and lower case do not matter), or nil.
func (pm *PackModels) seriesOf(name string) *Series {
	name = strings.TrimSpace(name)
	if pm == nil || name == "" {
		return nil
	}
	for i := range pm.Series {
		s := &pm.Series[i]
		if strings.EqualFold(s.ID, name) {
			return s
		}
		for _, t := range s.Titles {
			if strings.EqualFold(strings.TrimSpace(t), name) {
				return s
			}
		}
	}
	return nil
}

// packOf gives what the pack of a device knows; nil if nothing.
func (x *values) packOf(dev string) *PackModels {
	if x.in.Models == nil {
		return nil
	}
	if v := x.vendor(dev); v != "" {
		return x.in.Models(v)
	}
	return nil
}

// Unsupported is a function a model does not have: the rows of a table
// for which When is true (all of them if When is empty) use it. Hint says
// what to do instead (put behind the message; may be empty).
type Unsupported struct {
	Name, Table, When, Hint string
}

// The reasons the checks of the model give for a device they did not look
// at (appendix C 1.1).
const (
	whyNoModels   = "メーカーパックの機種の定義を読んでいません"
	whyNoPack     = "機器の「メーカー」に当たるメーカーパックがないため"
	whyNoVendor   = "機器の「メーカー」が空のため"
	whyModelUnset = "機種が空か、メーカーパックの機種の定義にないため"
)

// MaxModelTypo is the most single letters a model written may be away from
// an ID of the pack to count as a mistyped ID (V-116).
const MaxModelTypo = 2

// modelOf gives the device's model as the pack writes its ID ("" if the
// pack does not know it), the pack's models, and why the checks of the
// model do not look at the device ("" if they do, or if only the model is
// not known).
func (in Input) modelOf(dev *model.Row) (id string, pm *PackModels, why string) {
	vendor := dev.Get("vendor")
	switch {
	case in.Models == nil:
		return "", nil, whyNoModels
	case vendor == "":
		return "", nil, whyNoVendor
	case in.HasPack != nil && !in.HasPack(vendor):
		return "", nil, whyNoPack
	}
	pm = in.Models(vendor)
	if pm == nil {
		return "", nil, whyNoPack
	}
	written := strings.TrimSpace(dev.Get("model"))
	for _, m := range pm.IDs {
		if written != "" && strings.EqualFold(m, written) {
			return m, pm, ""
		}
	}
	return "", pm, ""
}

// models runs V-111, V-114 and V-116 (appendix C 1.1).
func (x *values) models() {
	if x.in.Models == nil {
		for _, id := range []string{"V-111", "V-114", "V-116"} {
			x.tally.Skip(id, "", whyNoModels)
		}
		return
	}
	t := x.in.Schema.Table("devices")
	tab := x.in.Data.Tables["devices"]
	ifT := x.in.Schema.Table("interfaces")
	if t == nil || tab == nil {
		return
	}
	for _, id := range []string{"V-111", "V-114", "V-116"} {
		x.tally.Look(id, "", 0)
	}
	for _, r := range tab.Rows {
		h := r.Get("hostname")
		if h == "" {
			continue
		}
		id, pm, why := x.in.modelOf(r)
		if why != "" {
			for _, rule := range []string{"V-111", "V-114", "V-116"} {
				x.tally.Skip(rule, h, why)
			}
			continue
		}
		x.tally.Look("V-114", h, 1)
		x.tally.Look("V-116", h, 1)
		if id == "" {
			x.tally.Skip("V-111", h, whyModelUnset)
			x.unknownModel(r, pm)
			continue
		}
		if ifT == nil || pm.Fits == nil {
			continue
		}
		for _, i := range x.of("interfaces", h) {
			name := i.Get("name")
			if name == "" {
				continue
			}
			x.tally.Look("V-111", h, 1)
			if !pm.Fits(id, name) {
				x.add("V-111", ifT, i, "name", fmt.Sprintf("IF「%s」は、機種 %s のポートにも、メーカーパックが知っている論理 IF の名前の形にも当たりません", name, id),
					model.KV{Name: "値", Value: name}, model.KV{Name: "機種", Value: id})
			}
		}
	}
}

// unknownModel tells about a device whose model the pack does not know:
// a mistyped ID (V-116) or a model without a definition (V-114).
func (x *values) unknownModel(r *model.Row, pm *PackModels) {
	devT := x.in.Schema.Table("devices")
	written := strings.TrimSpace(r.Get("model"))
	vendor := r.Get("vendor")
	if written != "" {
		best, dist := "", MaxModelTypo+1
		for _, id := range pm.IDs {
			if d := editDistance(squash(written), squash(id)); d < dist {
				best, dist = id, d
			}
		}
		if best != "" {
			x.add("V-116", devT, r, "model", fmt.Sprintf("機種「%s」は、メーカーパック %s の機種の定義にありません。「%s」ではありませんか", written, vendor, best),
				model.KV{Name: "値", Value: written}, model.KV{Name: "似ている機種", Value: best})
			return
		}
	}
	var msg string
	switch {
	case written == "" && len(pm.IDs) == 0:
		msg = fmt.Sprintf("機種が空です（メーカーパック %s には機種の定義がありません）", vendor)
	case written == "":
		msg = fmt.Sprintf("機種が空です。メーカーパック %s の機種: %s", vendor, strings.Join(pm.IDs, "・"))
	case len(pm.IDs) == 0:
		msg = fmt.Sprintf("機種「%s」を確かめられません（メーカーパック %s には機種の定義がありません）", written, vendor)
	default:
		msg = fmt.Sprintf("機種「%s」は、メーカーパック %s の機種の定義にありません。定義のある機種: %s", written, vendor, strings.Join(pm.IDs, "・"))
	}
	ev := []model.KV{}
	if written != "" {
		ev = append(ev, model.KV{Name: "値", Value: written})
	}
	x.add("V-114", devT, r, "model", msg, ev...)
}

// squash keeps the letters and digits of a name, in small letters.
func squash(s string) []rune {
	var out []rune
	for _, c := range strings.ToLower(s) {
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			out = append(out, c)
		}
	}
	return out
}

// editDistance counts the single letters to add, take away or change to
// make a into b.
func editDistance(a, b []rune) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

// ModelFunctions runs G-607 for one device that was generated (appendix C
// 1.1): the rows that use a function its model, or the series it names
// (target_series), does not have, and a series the pack does not know.
func ModelFunctions(in Input, host string, tally *Tally) []Finding {
	var dev *model.Row
	if tab := in.Data.Tables["devices"]; tab != nil {
		for _, r := range tab.Rows {
			if r.Get("hostname") == host {
				dev = r
				break
			}
		}
	}
	if dev == nil {
		return nil
	}
	id, pm, why := in.modelOf(dev)
	if why != "" {
		tally.Skip("G-607", host, why)
		return nil
	}
	devT := in.Schema.Table("devices")
	var out []Finding
	// The series the device names (only for a pack that has series; a
	// pack without them is told of by G-617).
	written := strings.TrimSpace(dev.Get(TargetSeriesColumn))
	var ser *Series
	if written != "" && len(pm.Series) > 0 {
		if ser = pm.seriesOf(written); ser == nil && devT != nil {
			var ids []string
			for _, s := range pm.Series {
				ids = append(ids, s.ID)
			}
			f := New("G-607", Error, host, RefOf(devT, dev, TargetSeriesColumn),
				fmt.Sprintf("生成先のシリーズ「%s」は、メーカーパック %s のシリーズにありません。定義のあるシリーズ: %s（空にすると止めずに、シリーズによっては無い機能を書いた、と知らせます）", written, dev.Get("vendor"), strings.Join(ids, "・")),
				model.KV{Name: "値", Value: written})
			f.At = CellAt(dev, TargetSeriesColumn)
			out = append(out, f)
		}
	}
	var list []Unsupported
	if id != "" && pm.Unsupported != nil {
		list = pm.Unsupported(id)
	}
	switch {
	case len(out) > 0:
		tally.Look("G-607", host, 1)
	case id == "" && ser == nil:
		tally.Skip("G-607", host, whyModelUnset)
		return nil
	case len(list) == 0 && (ser == nil || len(ser.Unsupported) == 0):
		what := "機種の定義（" + id + "）"
		if id == "" {
			what = "シリーズ（" + ser.ID + "）"
		}
		tally.Skip("G-607", host, what+"に、対応していない機能を書いていません")
		return nil
	default:
		tally.Look("G-607", host, 1)
	}
	eng := tmpl.New(tmpl.Options{})
	out = append(out, unsupportedRows(in, eng, host, "機種 "+id, model.KV{Name: "機種", Value: id}, list)...)
	if ser != nil {
		out = append(out, unsupportedRows(in, eng, host, "シリーズ "+ser.ID, model.KV{Name: "シリーズ", Value: ser.ID}, ser.Unsupported)...)
	}
	return out
}

// unsupportedRows gives a finding of G-607 for each function of the list
// some rows of the device use; what names the model or the series.
func unsupportedRows(in Input, eng *tmpl.Engine, host, what string, whose model.KV, list []Unsupported) []Finding {
	var out []Finding
	for _, u := range list {
		t := in.Schema.Table(u.Table)
		if t == nil || in.Data.Tables[u.Table] == nil {
			continue
		}
		hits, err := rowsUsing(in, eng, t, host, "", u.When)
		if err != nil {
			out = append(out, New("G-607", Error, host, model.Ref{}, fmt.Sprintf("%s の「%s」の式を調べられません: %v", what, u.Name, err)))
			continue
		}
		if len(hits) == 0 {
			continue
		}
		first := hits[0]
		f := New("G-607", Error, host, RefOf(t, first, ""),
			fmt.Sprintf("%s には「%s」がありません。シート「%s」の %d 行が使っています", what, u.Name, t.Title.JA, len(hits))+hint(u.Hint),
			whose, model.KV{Name: "機能", Value: u.Name}, model.KV{Name: "行の数", Value: fmt.Sprint(len(hits))})
		f.At = CellAt(first, "")
		if u.When == "" {
			// The whole table is what the model does not have: the finding
			// stands for every row of it (the rewriting report puts each
			// line that made a row of it among those of G-607), and still
			// points at the first one.
			f.Ref.Key = ""
		}
		out = append(out, f)
	}
	return out
}

// SeriesFunctions runs G-617 for one device that was generated (appendix C
// 2.1): without the series of the device written, one notice of the
// functions written that some series of the pack does not have.
func SeriesFunctions(in Input, host string, tally *Tally) []Finding {
	var dev *model.Row
	if tab := in.Data.Tables["devices"]; tab != nil {
		for _, r := range tab.Rows {
			if r.Get("hostname") == host {
				dev = r
				break
			}
		}
	}
	devT := in.Schema.Table("devices")
	if dev == nil || devT == nil {
		return nil
	}
	_, pm, why := in.modelOf(dev)
	if why != "" {
		tally.Skip("G-617", host, why)
		return nil
	}
	written := strings.TrimSpace(dev.Get(TargetSeriesColumn))
	switch {
	case len(pm.Series) == 0 && written == "":
		tally.Skip("G-617", host, "メーカーパックに、シリーズの違いを書いていません")
		return nil
	case len(pm.Series) == 0:
		tally.Look("G-617", host, 1)
		f := New("G-617", Info, host, RefOf(devT, dev, TargetSeriesColumn),
			fmt.Sprintf("メーカーパック %s にはシリーズの定義がありません（「生成先のシリーズ」の「%s」は見ていません）", dev.Get("vendor"), written),
			model.KV{Name: "値", Value: written})
		f.At = CellAt(dev, TargetSeriesColumn)
		return []Finding{f}
	case written != "":
		tally.Skip("G-617", host, "生成先のシリーズが書いてあるため（そのシリーズに無い機能を見ました）")
		return nil
	}
	tally.Look("G-617", host, 1)
	eng := tmpl.New(tmpl.Options{})
	var parts, ev []string
	var out []Finding
	for _, s := range pm.Series {
		var names []string
		for _, u := range s.Unsupported {
			hits, err := rowsUsing(in, eng, in.Schema.Table(u.Table), host, "", u.When)
			if err != nil {
				out = append(out, New("G-617", Info, host, model.Ref{}, fmt.Sprintf("シリーズ %s の「%s」の式を調べられません: %v", s.ID, u.Name, err)))
				continue
			}
			if len(hits) > 0 && !slices.Contains(names, u.Name) {
				names = append(names, u.Name)
			}
		}
		if len(names) > 0 {
			parts = append(parts, fmt.Sprintf("%s に無い「%s」", s.ID, strings.Join(names, "」「")))
			ev = append(ev, s.ID+":"+strings.Join(names, "・"))
		}
	}
	if len(parts) > 0 {
		f := New("G-617", Info, host, RefOf(devT, dev, TargetSeriesColumn),
			"生成先のシリーズが空です。シリーズによっては無い機能を書きました: "+strings.Join(parts, "、")+"。シート「機器」の「生成先のシリーズ」にシリーズを書くと、そのシリーズに無い機能を誤りとして止めます（全部あるシリーズなら、この知らせは出なくなります）",
			model.KV{Name: "機能", Value: strings.Join(ev, " ")})
		f.At = CellAt(dev, TargetSeriesColumn)
		out = append(out, f)
	}
	return out
}

// TargetVersionColumn is the column of the devices table that has the
// version of the software of the device the configuration is for.
const TargetVersionColumn = "target_os_version"

// VersionFunctions runs G-615 and G-616 for one device that was generated
// (appendix C 2.1): with the version of the software of the device written,
// the rows that use a function of a later version (G-615); without it, one
// notice of the functions written that came with a version (G-616).
func VersionFunctions(in Input, host string, tally *Tally) []Finding {
	var dev *model.Row
	if tab := in.Data.Tables["devices"]; tab != nil {
		for _, r := range tab.Rows {
			if r.Get("hostname") == host {
				dev = r
				break
			}
		}
	}
	devT := in.Schema.Table("devices")
	if dev == nil || devT == nil {
		return nil
	}
	_, pm, why := in.modelOf(dev)
	if why == "" && (pm == nil || len(pm.Since) == 0 || pm.Compare == nil) {
		why = "メーカーパックに、OS の版で入った機能を書いていません"
	}
	if why != "" {
		tally.Skip("G-615", host, why)
		tally.Skip("G-616", host, why)
		return nil
	}
	target := strings.TrimSpace(dev.Get(TargetVersionColumn))
	if target == "" {
		tally.Skip("G-615", host, "生成先の OS 版が空のため（版によっては無い機能を書いたかを見ました）")
		tally.Look("G-616", host, 1)
	} else {
		tally.Look("G-615", host, 1)
		tally.Skip("G-616", host, "生成先の OS 版が書いてあるため（その版に無い機能を見ました）")
		if _, ok := pm.Compare(target, target); !ok {
			f := New("G-615", Error, host, RefOf(devT, dev, TargetVersionColumn),
				fmt.Sprintf("生成先の OS 版「%s」を読めません（数を . で区切って書きます。例 10.4）", target),
				model.KV{Name: "値", Value: target})
			f.At = CellAt(dev, TargetVersionColumn)
			return []Finding{f}
		}
	}
	eng := tmpl.New(tmpl.Options{})
	var out []Finding
	// The functions written, by the version they came with (G-616).
	written := map[string][]string{}
	var versions []string
	for _, v := range pm.Since {
		if target != "" {
			if c, ok := pm.Compare(target, v.Version); ok && c >= 0 {
				continue
			}
		}
		t := in.Schema.Table(v.Table)
		hits, err := rowsUsing(in, eng, t, host, v.Column, v.When)
		if err != nil {
			out = append(out, New("G-615", Error, host, model.Ref{}, fmt.Sprintf("版 %s からの「%s」の式を調べられません: %v", v.Version, v.Name, err)))
			continue
		}
		if len(hits) == 0 {
			continue
		}
		if target == "" {
			if _, ok := written[v.Version]; !ok {
				versions = append(versions, v.Version)
			}
			if !slices.Contains(written[v.Version], v.Name) {
				written[v.Version] = append(written[v.Version], v.Name)
			}
			continue
		}
		first := hits[0]
		f := New("G-615", Error, host, RefOf(t, first, v.Column),
			fmt.Sprintf("生成先の OS 版 %s には「%s」がありません（版 %s から）。シート「%s」の %d 行が使っています。OS を版 %s 以降にするか、この機能を使わない設計に変えてください", target, v.Name, v.Version, t.Title.JA, len(hits), v.Version),
			model.KV{Name: "版", Value: target}, model.KV{Name: "機能", Value: v.Name}, model.KV{Name: "要る版", Value: v.Version}, model.KV{Name: "行の数", Value: fmt.Sprint(len(hits))})
		f.At = CellAt(first, v.Column)
		if v.Column == "" && v.When == "" {
			// The whole table came with the version (as for G-607).
			f.Ref.Key = ""
		}
		out = append(out, f)
	}
	if target == "" && len(versions) > 0 {
		// The newest first; the same input gives the same text.
		sort.SliceStable(versions, func(i, j int) bool {
			c, _ := pm.Compare(versions[i], versions[j])
			if c == 0 {
				return versions[i] < versions[j]
			}
			return c > 0
		})
		var parts, ev []string
		for _, ver := range versions {
			parts = append(parts, fmt.Sprintf("版 %s から「%s」", ver, strings.Join(written[ver], "」「")))
			ev = append(ev, ver+":"+strings.Join(written[ver], "・"))
		}
		f := New("G-616", Info, host, RefOf(devT, dev, TargetVersionColumn),
			"生成先の OS 版が空です。OS の版によっては無い機能を書きました: "+strings.Join(parts, "、")+"。シート「機器」の「生成先の OS 版」に版を書くと、その版に無い機能を誤りとして止めます（全部ある版なら、この知らせは出なくなります）",
			model.KV{Name: "機能", Value: strings.Join(ev, " ")})
		f.At = CellAt(dev, TargetVersionColumn)
		out = append(out, f)
	}
	return out
}

// rowsUsing gives the rows of the device in a table whose column has a
// value (any row if column is empty) and for which the expression is true
// (any row if it is empty).
func rowsUsing(in Input, eng *tmpl.Engine, t *schema.Table, host, column, when string) ([]*model.Row, error) {
	if t == nil {
		return nil, nil
	}
	tab := in.Data.Tables[t.Name]
	if tab == nil {
		return nil, nil
	}
	var hits []*model.Row
	for _, r := range tab.Rows {
		if device(t, r) != host {
			continue
		}
		if column != "" && strings.TrimSpace(r.Get(column)) == "" {
			continue
		}
		if when != "" {
			v, err := eng.Eval(when, map[string]any{"row": rowRec{t, r}})
			if err != nil {
				return nil, err
			}
			if !tmpl.Truth(v) {
				continue
			}
		}
		hits = append(hits, r)
	}
	return hits, nil
}

// hint puts what the pack says to do instead behind a message of G-607.
func hint(h string) string {
	if h = strings.TrimSpace(h); h == "" {
		return ""
	}
	return "。" + strings.TrimSuffix(h, "。")
}
