package pack

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Model is one model of models.yaml (appendix B 6): the ports it has, how
// its logical interfaces are named, and numbers the templates read.
type Model struct {
	ID, Family string
	Title      map[string]string
	Ports      []Port
	Logical    map[string]string
	Limits     map[string]int
	// OtherNames are more forms of the names of interfaces the model may
	// have (V-111), besides its ports and the forms of Logical.
	OtherNames []string
	// Unsupported are what the model does not have (G-607).
	Unsupported []Unsupported
	// names are the forms of Logical and OtherNames as expressions.
	names []*regexp.Regexp
}

// Unsupported is a function a model does not have: the rows of a table
// (those for which When is true; all if When is empty) use it. Hint, if
// any, says what to do instead (put behind the finding).
type Unsupported struct {
	Name, Table, When, Hint string
}

// Since is a function the pack writes that came with a version of the
// software of the vendor (models.yaml, since; appendix B 6.1): the rows of
// Table use it whose Column has a value (any row if Column is empty) and
// for which When is true (any if When is empty).
type Since struct {
	Name, Version, Table, Column, When string
}

// Series is a series of the models of the vendor (models.yaml, series;
// appendix B 6.1), apart from the shape of the ports: a device names it in
// the column target_series of the devices table, by its ID or a title.
// Unsupported are what the series does not have (G-607).
type Series struct {
	ID          string
	Title       map[string]string
	Unsupported []Unsupported
}

// SeriesOf gives the series a device names (its ID or one of its titles;
// spaces around and upper and lower case do not matter), or nil.
func (p *Pack) SeriesOf(name string) *Series {
	name = strings.TrimSpace(name)
	if p == nil || name == "" {
		return nil
	}
	for _, s := range p.Series {
		if strings.EqualFold(s.ID, name) {
			return s
		}
		for _, t := range s.Title {
			if strings.EqualFold(strings.TrimSpace(t), name) {
				return s
			}
		}
	}
	return nil
}

// VersionNumbers gives the numbers of a version, left to right: the runs
// of digits ("Ver.10.4.16" gives 10, 4, 16). None: the text has no number.
func VersionNumbers(v string) []int {
	var out []int
	n, in := 0, false
	for _, c := range v + " " {
		if c >= '0' && c <= '9' {
			if n < 1_000_000 {
				n = n*10 + int(c-'0')
			}
			in = true
			continue
		}
		if in {
			out = append(out, n)
		}
		n, in = 0, false
	}
	return out
}

// CompareVersions compares two versions by their numbers from the left; a
// number that one of them does not have counts as 0 ("10.4" is "10.4.0").
// It gives -1, 0 or 1, and false if either has no number.
func CompareVersions(a, b string) (int, bool) {
	x, y := VersionNumbers(a), VersionNumbers(b)
	if len(x) == 0 || len(y) == 0 {
		return 0, false
	}
	for i := 0; i < len(x) || i < len(y); i++ {
		var p, q int
		if i < len(x) {
			p = x[i]
		}
		if i < len(y) {
			q = y[i]
		}
		switch {
		case p < q:
			return -1, true
		case p > q:
			return 1, true
		}
	}
	return 0, true
}

// Port is a physical port of a model.
type Port struct {
	Name string
	Role string // wan, lan, switch
	// Sub is the name its subinterfaces start with (the name itself if the
	// file does not say).
	Sub string
	// VlanIf is the form of the name of the interface of a VLAN group of
	// the switch this port is on, with {g} for the number of the group (1,
	// 2, ... in the order of the VLANs); "" where the vendor names such an
	// interface by the VLAN.
	VlanIf string
	// BaseIf is the base interface of the switch this port is on: the
	// interface of the one VLAN of a switch that has no VLAN groups (""
	// where the vendor has none).
	BaseIf string
}

type portY struct {
	Name   string `yaml:"name"`
	Range  string `yaml:"range"`
	Role   string `yaml:"role"`
	Sub    string `yaml:"sub"`
	VlanIf string `yaml:"vlan_if"`
	BaseIf string `yaml:"base_if"`
}

type namesY struct {
	VlanOf      string   `yaml:"vlan_of"`
	ParentIf    string   `yaml:"parent_if"`
	LocalVID    string   `yaml:"local_access_vlan"`
	Port        string   `yaml:"port"`
	PortBase    string   `yaml:"port_base"`
	PortColumns []string `yaml:"port_columns"`
	PortBoth    []string `yaml:"port_both"`
}

type modelsY struct {
	Names  namesY `yaml:"names"`
	Traits Traits `yaml:"traits"`
	Since  []struct {
		Name    string `yaml:"name"`
		Version string `yaml:"version"`
		Table   string `yaml:"table"`
		Column  string `yaml:"column"`
		When    string `yaml:"when"`
	} `yaml:"since"`
	Series []struct {
		ID          string            `yaml:"id"`
		Title       map[string]string `yaml:"title"`
		Unsupported []unsupportedY    `yaml:"unsupported"`
	} `yaml:"series"`
	Families []struct {
		ID    string `yaml:"id"`
		Title string `yaml:"title"`
	} `yaml:"families"`
	Models []struct {
		ID          string            `yaml:"id"`
		Title       map[string]string `yaml:"title"`
		Family      string            `yaml:"family"`
		Ports       []portY           `yaml:"ports"`
		Logical     map[string]string `yaml:"logical"`
		Limits      map[string]int    `yaml:"limits"`
		OtherNames  []string          `yaml:"other_names"`
		Unsupported []unsupportedY    `yaml:"unsupported"`
	} `yaml:"models"`
}

type unsupportedY struct {
	Name  string `yaml:"name"`
	Table string `yaml:"table"`
	When  string `yaml:"when"`
	Hint  string `yaml:"hint"`
}

var (
	reRange   = regexp.MustCompile(`^(.*)\[(\d+)-(\d+)\]$`)
	roles     = map[string]bool{"": true, "wan": true, "lan": true, "switch": true}
	logicals  = map[string]bool{"loopback": true, "tunnel": true, "subif": true, "pppoe": true, "vlan": true, "lag": true}
	reLogMark = regexp.MustCompile(`\{[^}]*\}`)
	logMarks  = map[string]bool{"{n}": true, "{parent}": true, "{vlan}": true, "{i}": true, "{j}": true}
)

// models reads models.yaml, if the pack has one.
func (l *loader) models() {
	var y modelsY
	if !l.read("models.yaml", &y, false) {
		return
	}
	l.ifNames(y.Names)
	l.p.Traits = y.Traits
	for i, v := range y.Since {
		where := fmt.Sprintf("models.yaml since %d 番目", i+1)
		if strings.TrimSpace(v.Name) == "" || strings.TrimSpace(v.Table) == "" || strings.TrimSpace(v.Version) == "" {
			l.errf("%s: since の行には name・version・table を書きます", where)
			continue
		}
		if len(VersionNumbers(v.Version)) == 0 {
			l.errf("%s: version「%s」に数がありません（例 \"10.4\"）", where, v.Version)
			continue
		}
		l.p.Since = append(l.p.Since, Since{Name: v.Name, Version: v.Version, Table: v.Table, Column: v.Column, When: v.When})
	}
	seenSeries := map[string]bool{}
	for i, v := range y.Series {
		id := strings.ToLower(strings.TrimSpace(v.ID))
		if id == "" || seenSeries[id] {
			l.errf("models.yaml series %d 番目: id「%s」が空か、重なっています", i+1, v.ID)
			continue
		}
		seenSeries[id] = true
		out := &Series{ID: strings.TrimSpace(v.ID), Title: v.Title}
		for _, u := range v.Unsupported {
			if strings.TrimSpace(u.Name) == "" || strings.TrimSpace(u.Table) == "" {
				l.errf("models.yaml series %s: unsupported の行には name と table を書きます", v.ID)
				continue
			}
			out.Unsupported = append(out.Unsupported, Unsupported{Name: u.Name, Table: u.Table, When: u.When, Hint: u.Hint})
		}
		l.p.Series = append(l.p.Series, out)
	}
	if y.Names.LocalVID != "" {
		if re := l.re("models.yaml names.local_access_vlan", y.Names.LocalVID); re != nil {
			if l.p.Names == nil {
				l.p.Names = &IfNames{}
			}
			l.p.Names.LocalAccessVLAN = re
		}
	}
	families := map[string]bool{}
	for _, f := range y.Families {
		families[f.ID] = true
	}
	seen := map[string]bool{}
	for _, m := range y.Models {
		where := "models.yaml " + m.ID
		id := strings.ToLower(m.ID)
		if id == "" || seen[id] {
			l.errf("models.yaml: 機種の id「%s」が空か、重なっています", m.ID)
			continue
		}
		seen[id] = true
		if m.Family != "" && !families[m.Family] {
			l.errf("%s: family「%s」が families にありません", where, m.Family)
		}
		out := &Model{ID: m.ID, Title: m.Title, Family: m.Family, Logical: m.Logical, Limits: m.Limits, OtherNames: m.OtherNames}
		for _, u := range m.Unsupported {
			if strings.TrimSpace(u.Name) == "" || strings.TrimSpace(u.Table) == "" {
				l.errf("%s: unsupported の行には name と table を書きます", where)
				continue
			}
			out.Unsupported = append(out.Unsupported, Unsupported{Name: u.Name, Table: u.Table, When: u.When, Hint: u.Hint})
		}
		names := map[string]bool{}
		for _, p := range m.Ports {
			if !roles[p.Role] {
				l.errf("%s: role「%s」は書けません（wan・lan・switch）", where, p.Role)
			}
			if (p.Name == "") == (p.Range == "") {
				l.errf("%s: ports の行には name か range のどちらか 1 つを書きます", where)
				continue
			}
			for _, f := range []struct{ key, v string }{{"vlan_if", p.VlanIf}, {"base_if", p.BaseIf}} {
				for _, mark := range reLogMark.FindAllString(f.v, -1) {
					if f.key == "base_if" || mark != "{g}" {
						l.errf("%s: ports の %s「%s」の印「%s」は使えません（vlan_if は {g} だけ、base_if は印なし）", where, f.key, f.v, mark)
					}
				}
			}
			if p.VlanIf != "" && !strings.Contains(p.VlanIf, "{g}") {
				l.errf("%s: ports の vlan_if「%s」に {g}（VLAN グループの番号）がありません", where, p.VlanIf)
			}
			if p.Name != "" {
				out.Ports = append(out.Ports, Port{Name: p.Name, Role: p.Role, Sub: p.Sub, VlanIf: p.VlanIf, BaseIf: p.BaseIf})
				continue
			}
			g := reRange.FindStringSubmatch(p.Range)
			if g == nil {
				l.errf("%s: range「%s」が読めません（終わりを [1-8] の形にします）", where, p.Range)
				continue
			}
			from, _ := strconv.Atoi(g[2])
			to, _ := strconv.Atoi(g[3])
			if to < from || to-from > 1000 {
				l.errf("%s: range「%s」の番号が逆か、多すぎます", where, p.Range)
				continue
			}
			for n := from; n <= to; n++ {
				num := strconv.Itoa(n)
				out.Ports = append(out.Ports, Port{Name: g[1] + num, Role: p.Role, Sub: strings.ReplaceAll(p.Sub, "{p}", num), VlanIf: p.VlanIf, BaseIf: p.BaseIf})
			}
		}
		for i := range out.Ports {
			pt := &out.Ports[i]
			if names[pt.Name] {
				l.errf("%s: ポート「%s」が重なっています", where, pt.Name)
			}
			names[pt.Name] = true
			if pt.Sub == "" {
				pt.Sub = pt.Name
			}
		}
		if len(out.Ports) == 0 {
			l.errf("%s: ports がありません", where)
		}
		for k, v := range m.Logical {
			if !logicals[k] {
				l.errf("%s: logical「%s」は書けません（loopback・tunnel・subif・pppoe・vlan・lag）", where, k)
			}
			for _, mark := range reLogMark.FindAllString(v, -1) {
				if !logMarks[mark] {
					l.errf("%s: logical %s の印「%s」は使えません（{n}・{parent}・{vlan}・{i}・{j}）", where, k, mark)
				}
			}
		}
		for i, v := range m.OtherNames {
			for _, mark := range reLogMark.FindAllString(v, -1) {
				if mark != "{n}" && mark != "{parent}" {
					l.errf("%s: other_names %d 番目の印「%s」は使えません（{n}・{parent}）", where, i+1, mark)
				}
			}
		}
		out.names = nameForms(out)
		l.p.Models = append(l.p.Models, out)
	}
}

// IfNames is what the names of the interfaces of a vendor tell (models.yaml,
// names; appendix B 6.1). The tool itself knows no form of a name.
type IfNames struct {
	// VlanOf fits the name of an interface that tells its VLAN: the group
	// "vlan" is the number.
	VlanOf *regexp.Regexp
	// ParentIf is the name of the interface a subinterface is under, with
	// {parent} for the parent interfaces.subif of pack.yaml gives ("" = the
	// parent as it is).
	ParentIf string
	// LocalAccessVLAN fits the name of a port whose access VLAN is a number
	// of the device only, not the VLAN ID of a frame (checks X-384, X-389).
	LocalAccessVLAN *regexp.Regexp
	// Port fits the name of a port that has a row apart from its base
	// interface; PortBase is the name of that interface, with {port} for
	// the name of the port (spec 14.46). PortColumns are the columns of the
	// row of the port, PortBoth the columns that are on both rows when the
	// settings of a port of another vendor are parted.
	Port        *regexp.Regexp
	PortBase    string
	PortColumns []string
	PortBoth    []string
}

// Traits are what the devices of a vendor do that a check of the tool has
// to know (models.yaml, traits; appendix B 6.1).
type Traits struct {
	// ACLConditionIgnoresAction: a list used as a condition of QoS or of
	// policy routing matches by its deny lines too (check V-292).
	ACLConditionIgnoresAction bool `yaml:"acl_condition_ignores_action"`
}

// LocalAccessVLAN tells whether the access VLAN of the port of that name is
// a number of the device only (false if the pack does not say).
func (p *Pack) LocalAccessVLAN(name string) bool {
	return p != nil && p.Names != nil && p.Names.LocalAccessVLAN != nil && p.Names.LocalAccessVLAN.MatchString(strings.TrimSpace(name))
}

// ifNames reads the names of models.yaml.
func (l *loader) ifNames(y namesY) {
	if y.VlanOf == "" && y.ParentIf == "" && y.Port == "" && y.PortBase == "" && len(y.PortColumns)+len(y.PortBoth) == 0 {
		return
	}
	n := &IfNames{ParentIf: y.ParentIf}
	if y.VlanOf != "" {
		if re := l.re("models.yaml names.vlan_of", y.VlanOf); re != nil {
			if re.SubexpIndex("vlan") < 0 {
				l.errf("models.yaml names.vlan_of: (?P<vlan>…) が要ります（VLAN の番号に当たる所）")
			} else {
				n.VlanOf = re
			}
		}
	}
	if y.ParentIf != "" {
		if strings.Count(y.ParentIf, "{parent}") != 1 || len(reLogMark.FindAllString(y.ParentIf, -1)) != 1 {
			l.errf("models.yaml names.parent_if: 「%s」は書けません（{parent} を 1 つだけ書きます。例 \"{parent}.0\"）", y.ParentIf)
		}
		if l.p.Subif == nil || l.p.Subif.SubexpIndex("parent") < 0 {
			l.errf("models.yaml names.parent_if: pack.yaml の interfaces.subif に (?P<parent>…) が要ります")
		}
	}
	switch {
	case (y.Port == "") != (y.PortBase == ""):
		l.errf("models.yaml names: port と port_base は、両方を書くか、どちらも書きません")
	case y.Port != "":
		if strings.Count(y.PortBase, "{port}") != 1 || len(reLogMark.FindAllString(y.PortBase, -1)) != 1 {
			l.errf("models.yaml names.port_base: 「%s」は書けません（{port} を 1 つだけ書きます。例 \"{port}.0\"）", y.PortBase)
		} else if re := l.re("models.yaml names.port", y.Port); re != nil {
			n.Port, n.PortBase = re, y.PortBase
		}
	}
	if y.Port == "" && len(y.PortColumns)+len(y.PortBoth) > 0 {
		l.errf("models.yaml names: port_columns・port_both は、port と port_base を書いたときだけ書けます")
	}
	seen := map[string]bool{}
	for _, c := range append(append([]string{}, y.PortColumns...), y.PortBoth...) {
		if seen[c] {
			l.errf("models.yaml names: 列「%s」が port_columns・port_both に 2 度あります", c)
		}
		seen[c] = true
	}
	n.PortColumns, n.PortBoth = y.PortColumns, y.PortBoth
	l.p.Names = n
}

// PortBase gives the name of the base interface of a port, for a vendor
// whose ports have rows apart from their base interfaces ("" if the pack
// does not say so, or the name is not that of a port).
func (p *Pack) PortBase(port string) string {
	port = strings.TrimSpace(port)
	if p == nil || p.Names == nil || p.Names.Port == nil || !p.Names.Port.MatchString(port) {
		return ""
	}
	return strings.ReplaceAll(p.Names.PortBase, "{port}", port)
}

// PortOf gives the port whose base interface a name is ("" if the name is
// not that of a base interface of a port; spec 14.46).
func (p *Pack) PortOf(base string) string {
	base = strings.TrimSpace(base)
	if p == nil || p.Names == nil || p.Names.Port == nil {
		return ""
	}
	head, tail, _ := strings.Cut(p.Names.PortBase, "{port}")
	if len(base) <= len(head)+len(tail) || !strings.HasPrefix(base, head) || !strings.HasSuffix(base, tail) {
		return ""
	}
	if port := base[len(head) : len(base)-len(tail)]; p.PortBase(port) == base {
		return port
	}
	return ""
}

// PortColumns gives the columns of the row of a port (stay) and those that
// are on both rows (both), for a vendor whose ports have rows apart from
// their base interfaces.
func (p *Pack) PortColumns() (stay, both []string) {
	if p == nil || p.Names == nil {
		return nil, nil
	}
	return p.Names.PortColumns, p.Names.PortBoth
}

// VlanOfIf gives the number of the VLAN the name of an interface tells (""
// if the pack does not say, or the name is not of that form).
func (p *Pack) VlanOfIf(name string) string {
	if p == nil || p.Names == nil || p.Names.VlanOf == nil {
		return ""
	}
	g := p.Names.VlanOf.FindStringSubmatch(strings.TrimSpace(name))
	if g == nil {
		return ""
	}
	return g[p.Names.VlanOf.SubexpIndex("vlan")]
}

// SubifOf gives the name of the interface a subinterface is under, as the
// devices of the vendor name it, and the number of the subinterface ("" if
// the name is not that of a subinterface).
func (p *Pack) SubifOf(name string) (parent, n string) {
	if p == nil || p.Subif == nil {
		return "", ""
	}
	g := p.Subif.FindStringSubmatch(strings.TrimSpace(name))
	i := p.Subif.SubexpIndex("parent")
	if g == nil || i < 0 {
		return "", ""
	}
	parent = g[i]
	if p.Names != nil && p.Names.ParentIf != "" {
		parent = strings.ReplaceAll(p.Names.ParentIf, "{parent}", parent)
	}
	if j := p.Subif.SubexpIndex("n"); j >= 0 {
		n = g[j]
	}
	return parent, n
}

// nameForms turns the forms of Logical and OtherNames into expressions:
// {parent} is the name a port's subinterfaces start with, the other marks
// stand for a number. Upper and lower case do not matter.
func nameForms(m *Model) []*regexp.Regexp {
	var parents []string
	seen := map[string]bool{}
	for _, p := range m.Ports {
		for _, n := range []string{p.Name, p.Sub} {
			if n != "" && !seen[n] {
				seen[n] = true
				parents = append(parents, regexp.QuoteMeta(n))
			}
		}
	}
	parent := "(?:" + strings.Join(parents, "|") + ")"
	keys := make([]string, 0, len(m.Logical))
	for k := range m.Logical {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	forms := make([]string, 0, len(keys)+len(m.OtherNames))
	for _, k := range keys {
		forms = append(forms, m.Logical[k])
	}
	forms = append(forms, m.OtherNames...)
	for _, p := range m.Ports {
		if p.VlanIf != "" && !seen["\x00"+p.VlanIf] {
			seen["\x00"+p.VlanIf] = true
			forms = append(forms, p.VlanIf)
		}
	}
	var out []*regexp.Regexp
	for _, f := range forms {
		if f == "" {
			continue
		}
		var b strings.Builder
		rest := f
		for rest != "" {
			loc := reLogMark.FindStringIndex(rest)
			if loc == nil {
				b.WriteString(regexp.QuoteMeta(rest))
				break
			}
			b.WriteString(regexp.QuoteMeta(rest[:loc[0]]))
			if rest[loc[0]:loc[1]] == "{parent}" {
				if len(parents) == 0 {
					b.WriteString(`[^\s\S]`) // no port: nothing fits
				} else {
					b.WriteString(parent)
				}
			} else {
				b.WriteString(`\d+`)
			}
			rest = rest[loc[1]:]
		}
		if re, err := regexp.Compile("(?i)^" + b.String() + "$"); err == nil {
			out = append(out, re)
		}
	}
	return out
}

// FitsModel tells whether a device of the model may have an interface of
// that name (V-111, appendix C 1.1): a port of the model or the interface of
// a VLAN on it, a name of a form of Logical or OtherNames, an interface the
// pack knows as not physical (pack.yaml, interfaces.types), or a
// subinterface of one of these. Upper and lower case do not matter.
func (p *Pack) FitsModel(m *Model, name string) bool {
	return p.fits(m, strings.TrimSpace(name), 0)
}

func (p *Pack) fits(m *Model, name string, depth int) bool {
	if m == nil || name == "" || depth > 3 {
		return false
	}
	for _, pt := range m.Ports {
		if strings.EqualFold(pt.Name, name) || (pt.BaseIf != "" && strings.EqualFold(pt.BaseIf, name)) {
			return true
		}
		if b := p.PortBase(pt.Name); b != "" && strings.EqualFold(b, name) {
			return true
		}
	}
	for _, re := range m.names {
		if re.MatchString(name) {
			return true
		}
	}
	switch kind := p.IfKind(name); kind {
	case "subif":
		if g := p.Subif.FindStringSubmatch(name); g != nil {
			if i := p.Subif.SubexpIndex("parent"); i > 0 {
				return p.fits(m, g[i], depth+1)
			}
		}
		return false
	case "", "physical":
		return false
	default:
		return true
	}
}

// Model gives the model with that ID (upper and lower case do not matter),
// or nil.
func (p *Pack) Model(id string) *Model {
	id = strings.TrimSpace(id)
	if p == nil || id == "" {
		return nil
	}
	for _, m := range p.Models {
		if strings.EqualFold(m.ID, id) {
			return m
		}
	}
	return nil
}
