package convert

import (
	"sort"
	"strconv"
	"strings"

	"github.com/kojio145/configchief/internal/book"
	"github.com/kojio145/configchief/internal/model"
)

// Shape is what a pack knows of a model (appendix B 6): its ports in the
// order they are handed out, and how its logical interfaces are named.
type Shape struct {
	ID      string
	Ports   []ShapePort
	Logical map[string]string
}

// ShapePort is a physical port of a model.
type ShapePort struct {
	Name, Role, Sub string
	// VlanIf is the form of the interface of a VLAN group of the switch the
	// port is on ({g}: the number of the group), BaseIf the base interface
	// of that switch ("" = none; appendix B 6.1).
	VlanIf, BaseIf string
}

// Shapes finds the model a row of 新旧対照表（機器） names (nil: not known).
type Shapes func(vendor, model string) *Shape

// BasisShape is the basis written for a proposal from a model.
func BasisShape(id string) string { return "機種の定義（" + id + "）による割り当て" }

// natLess orders names with their numbers as numbers: Fa2 before Fa10.
func natLess(a, b string) bool {
	for a != "" && b != "" {
		da, db := digits(a), digits(b)
		if da > 0 && db > 0 {
			x, _ := strconv.Atoi(a[:da])
			y, _ := strconv.Atoi(b[:db])
			if x != y {
				return x < y
			}
			a, b = a[da:], b[db:]
			continue
		}
		if a[0] != b[0] {
			return a[0] < b[0]
		}
		a, b = a[1:], b[1:]
	}
	return len(a) < len(b)
}

func digits(s string) int {
	n := 0
	for n < len(s) && s[n] >= 48 && s[n] <= 57 {
		n++
	}
	return n
}

// number gives the first number of a name: Tunnel12.0 → 12.
func number(name string) string {
	i := strings.IndexAny(name, "0123456789")
	if i < 0 {
		return ""
	}
	return name[i : i+digits(name[i:])]
}

// byShape proposes the new names of the interfaces of one old device from
// the model of the new one (appendix B 6.3). An interface it has no answer
// for is not in the result; "-" stands for a port that is not in use.
// nm is what the pack of the old vendor tells of the names (nil: nothing; a
// subinterface then has no parent the tool could tell), nmNew what the pack
// of the new vendor tells.
func byShape(old *model.Dataset, host string, sh *Shape, nm, nmNew Names) (map[string]string, map[string]bool) {
	of := func(table string) []*model.Row {
		var out []*model.Row
		for _, r := range rows(old, table) {
			if r.Get("device") == host {
				out = append(out, r)
			}
		}
		return out
	}
	ifs := of("interfaces")
	byName := map[string]*model.Row{}
	hasVlanIf := false
	for _, i := range ifs {
		byName[i.Get("name")] = i
		if isVlanIf(i) {
			hasVlanIf = true
		}
	}
	sw := map[string]*model.Row{}
	for _, s := range of("switchports") {
		sw[s.Get("if_name")] = s
	}
	// The ports of the old vendor that have a row apart from their base
	// interface (spec 14.46): the base interface goes where its port goes.
	portBase := func(nm Names, name string) string {
		if nm == nil {
			return ""
		}
		return nm.PortBase(name)
	}
	baseOf, portOf := map[string]string{}, map[string]string{}
	for _, i := range ifs {
		name := i.Get("name")
		if b := portBase(nm, name); b != "" && b != name && byName[b] != nil {
			baseOf[name], portOf[b] = b, name
		}
	}
	// The parent of a subinterface and its number, as the pack of the old
	// vendor tells them from the name.
	parentOf := func(name string) (parent, n string) {
		if nm == nil {
			return "", ""
		}
		p, n := nm.SubifOf(name)
		if r := byName[p]; r != nil && p != name && r.Get("kind") == "physical" {
			if portOf[p] != "" {
				p = portOf[p]
			}
			return p, n
		}
		return "", n
	}
	hasSub, pppPhys, pppLogic := map[string]bool{}, map[string]bool{}, map[string]string{}
	for _, i := range ifs {
		if i.Get("kind") == "subif" {
			if p, _ := parentOf(i.Get("name")); p != "" {
				hasSub[p] = true
			}
		}
	}
	for _, p := range of("pppoe") {
		ph, lo := p.Get("physical_if"), p.Get("logical_if")
		if portOf[ph] != "" {
			ph = portOf[ph]
		}
		pppPhys[ph] = true
		if lo != "" && lo != ph && lo != p.Get("physical_if") {
			pppLogic[lo] = ph
		}
	}

	// The interfaces a line monitor names (spec 14.51): they are carried
	// over even when shut down or not in use, or the monitor loses what it
	// watches. A subinterface keeps its parent too.
	watched := map[string]bool{}
	for _, k := range of("tracks") {
		var names []string
		if k.Get("type") == "interface" {
			names = append(names, k.Get("target"))
		}
		if c := k.Cells["shutdown_ifs"]; c != nil {
			names = append(names, c.Values...)
		}
		for _, n := range names {
			if n == "" {
				continue
			}
			watched[n] = true
			if p, _ := parentOf(n); p != "" {
				watched[p] = true
			}
			if b := baseOf[n]; b != "" {
				watched[b] = true
			}
		}
	}

	out := map[string]string{}
	used := map[string]bool{}
	take := func(old, name string) {
		out[old] = name
		used[name] = true
	}

	port := map[string]*ShapePort{} // new name → the port
	var freeSw, freeL3 []*ShapePort
	apartNew := false // the new vendor keeps ports apart from their base interfaces
	grouped := false  // the switch of the new model has VLAN groups or a base interface
	for i := range sh.Ports {
		p := &sh.Ports[i]
		port[p.Name] = p
		if p.Role == "switch" {
			freeSw = append(freeSw, p)
			if p.VlanIf != "" || p.BaseIf != "" {
				grouped = true
			}
		} else {
			freeL3 = append(freeL3, p)
		}
		if portBase(nmNew, p.Name) != "" {
			apartNew = true
		}
	}

	// 1. The physical ports: those of the switch to the ports of the
	// switch, the others to the others, each in the order of their names.
	// A port with a row apart from its base interface is looked at with
	// that interface; one without it and without subinterfaces is not in
	// use (or the switch of the device): it keeps its name where the new
	// model has the same port, and is not carried over to a vendor without
	// such rows.
	var l2, l3 []string
	for _, i := range ifs {
		name := i.Get("name")
		if i.Get("kind") != "physical" || isVlanIf(i) || portOf[name] != "" {
			continue
		}
		b := byName[baseOf[name]]
		if portBase(nm, name) != "" && b == nil && !hasSub[name] && !pppPhys[name] && !watched[name] {
			switch {
			case port[name] != nil:
				take(name, name)
			case !apartNew:
				out[name] = "-"
			}
			continue
		}
		if !watched[name] && (i.Get("enabled") == "false" || (b != nil && b.Get("enabled") == "false" && !hasSub[name] && !pppPhys[name])) {
			out[name] = "-"
			continue
		}
		noL3 := func(r *model.Row) bool {
			return r == nil || (r.Get("ipv4") == "" && r.Get("ipv6") == "" && r.Get("bridge_group") == "")
		}
		s := sw[name]
		switch {
		case s != nil && s.Get("mode") != "routed":
			l2 = append(l2, name)
		case s == nil && hasVlanIf && noL3(i) && noL3(b) && !hasSub[name] && !pppPhys[name]:
			l2 = append(l2, name)
		default:
			l3 = append(l3, name)
		}
	}
	sort.SliceStable(l2, func(a, b int) bool { return natLess(l2[a], l2[b]) })
	sort.SliceStable(l3, func(a, b int) bool { return natLess(l3[a], l3[b]) })
	// A switch has no ports apart from those of the switch: a routed port of
	// the old device is one of them, in the order of all the names.
	if len(freeL3) == 0 {
		l2 = append(l2, l3...)
		l3 = nil
		sort.SliceStable(l2, func(a, b int) bool { return natLess(l2[a], l2[b]) })
	}

	// The VLANs a trunk of the old device carries, and the access ports of
	// each VLAN (a port of the switch without a row is in VLAN 1).
	trunkAll, trunked, access := false, map[string]bool{}, map[string][]string{}
	for _, name := range l2 {
		s := sw[name]
		mode, vlan := "", ""
		if s != nil {
			mode, vlan = s.Get("mode"), s.Get("access_vlan")
		}
		if mode == "trunk" {
			list := s.Cells["allowed_vlans"]
			if list == nil || len(list.Values) == 0 {
				trunkAll = true
				continue
			}
			for _, v := range list.Values {
				if v == "all" {
					trunkAll = true
				}
				for _, n := range expand(v) {
					trunked[n] = true
				}
			}
			continue
		}
		if mode == "" || mode == "access" {
			if vlan == "" {
				vlan = "1"
			}
			access[vlan] = append(access[vlan], name)
		}
	}
	vidOf := func(i *model.Row) string {
		if v := i.Get("vlan_id"); v != "" {
			return v
		}
		return number(i.Get("name"))
	}
	// 5 (first part). A switch with VLAN groups and a base interface (spec
	// 14.46): VLAN 1 is not carried over when no port is in it and its
	// interface has no address or is shut down; the VLANs in use, those
	// with access ports, are counted in the order of their numbers, and
	// their ports are handed out in that order, VLAN by VLAN.
	var inUse []string
	if grouped {
		seen := map[string]bool{}
		for _, i := range ifs {
			vid := vidOf(i)
			if !isVlanIf(i) || trunkAll || trunked[vid] {
				continue
			}
			if vid == "1" && !watched[i.Get("name")] && len(access["1"]) == 0 && ((i.Get("ipv4") == "" && i.Get("ipv6") == "") || i.Get("enabled") == "false") {
				out[i.Get("name")] = "-"
				continue
			}
			if len(access[vid]) > 0 && !seen[vid] {
				seen[vid] = true
				inUse = append(inUse, vid)
			}
		}
		sort.SliceStable(inUse, func(a, b int) bool { return natLess(inUse[a], inUse[b]) })
		var order []string
		put := map[string]bool{}
		for _, vid := range inUse {
			for _, name := range access[vid] {
				order = append(order, name)
				put[name] = true
			}
		}
		for _, name := range l2 {
			if !put[name] {
				order = append(order, name)
			}
		}
		l2 = order
	}

	// A port the new model has under the same name keeps its name; the
	// others take the ports that are left, in their order.
	hand := func(olds []string, free []*ShapePort) {
		var rest []string
		for _, name := range olds {
			same := false
			for _, p := range free {
				if p.Name == name {
					same = true
				}
			}
			if same {
				take(name, name)
			} else {
				rest = append(rest, name)
			}
		}
		n := 0
		for _, name := range rest {
			for n < len(free) && used[free[n].Name] {
				n++
			}
			if n < len(free) {
				take(name, free[n].Name)
			}
		}
	}
	hand(l2, freeSw)
	hand(l3, freeL3)
	// The base interface of a port goes with it: to the base interface of
	// the new port where the new vendor keeps the two apart, else to the
	// new port itself (the two rows become one).
	for b, p := range portOf {
		switch v, ok := out[p]; {
		case !ok:
		case v == "-":
			out[b] = "-"
		case portBase(nmNew, v) != "":
			take(b, portBase(nmNew, v))
		default:
			take(b, v)
		}
	}
	sub := func(oldParent string) string {
		if p := port[out[oldParent]]; p != nil {
			return p.Sub
		}
		return ""
	}
	// fill puts the values on a form of "logical"; "" if a mark has no
	// value, or if the name is taken.
	fill := func(form string, marks map[string]string) string {
		if form == "" {
			return ""
		}
		for k, v := range marks {
			if strings.Contains(form, k) {
				if v == "" {
					return ""
				}
				form = strings.ReplaceAll(form, k, v)
			}
		}
		for _, c := range []struct {
			mark string
			from int
		}{{"{i}", 1}, {"{j}", 0}} {
			if !strings.Contains(form, c.mark) {
				continue
			}
			for n := c.from; n < c.from+5000; n++ {
				if name := strings.ReplaceAll(form, c.mark, strconv.Itoa(n)); !used[name] {
					form = name
					break
				}
			}
		}
		if strings.Contains(form, "{") || used[form] {
			return ""
		}
		return form
	}

	// The VLANs in use that kept a port of the switch: the interface of the
	// only one is the base interface of the switch, those of two or more
	// are the interfaces of the VLAN groups 1, 2, ... (spec 14.46).
	groupIf := map[string]string{}
	var kept []string
	firstPort := map[string]*ShapePort{}
	for _, vid := range inUse {
		for _, a := range access[vid] {
			if p := port[out[a]]; p != nil && p.Role == "switch" {
				firstPort[vid] = p
				kept = append(kept, vid)
				break
			}
		}
	}
	for g, vid := range kept {
		p := firstPort[vid]
		switch {
		case len(kept) == 1 && p.BaseIf != "":
			groupIf[vid] = p.BaseIf
		case p.VlanIf != "":
			groupIf[vid] = strings.ReplaceAll(p.VlanIf, "{g}", strconv.Itoa(g+1))
		}
	}

	for _, i := range ifs {
		name, kind := i.Get("name"), i.Get("kind")
		if _, done := out[name]; done {
			continue
		}
		var got string
		switch {
		case pppLogic[name] != "":
			got = fill(sh.Logical["pppoe"], map[string]string{"{parent}": sub(pppLogic[name]), "{n}": number(name)})
		case isVlanIf(i):
			vid := vidOf(i)
			if g := groupIf[vid]; g != "" && !trunkAll && !trunked[vid] && !used[g] {
				got = g
			}
			if got == "" {
				got = fill(sh.Logical["vlan"], map[string]string{"{vlan}": vid, "{n}": number(name)})
			}
		case kind == "subif":
			parent, n := parentOf(name)
			got = fill(sh.Logical["subif"], map[string]string{"{parent}": sub(parent), "{vlan}": i.Get("encap_vlan"), "{n}": n})
		case kind == "loopback" || kind == "tunnel" || kind == "lag":
			got = fill(sh.Logical[kind], map[string]string{"{n}": number(name)})
		}
		if got != "" {
			take(name, got)
		}
	}
	return out, watched
}

func isVlanIf(i *model.Row) bool {
	return i.Get("vlan_id") != "" || i.Get("kind") == "vlan"
}

// expand gives the numbers of "10,20,30-32" as texts.
func expand(list string) []string {
	var out []string
	for _, part := range strings.Split(list, ",") {
		a, b, isRange := strings.Cut(strings.TrimSpace(part), "-")
		from, err := strconv.Atoi(a)
		if err != nil {
			continue
		}
		to := from
		if isRange {
			if to, err = strconv.Atoi(b); err != nil || to-from > 4094 {
				continue
			}
		}
		for n := from; n <= to; n++ {
			out = append(out, strconv.Itoa(n))
		}
	}
	return out
}

// ProposeWith is Propose with the models of the packs: the new names of the
// interfaces of a device whose new vendor and model are known come from
// the model first (appendix B 6.3). names tells what the names of the old
// interfaces say (the parent of a subinterface).
func ProposeWith(old, new *model.Dataset, have []book.DeviceMap, shapes Shapes, names Namers) (dev []book.DeviceMap, ifs []book.IfMap) {
	dev, ifs = Propose(old, new, have)
	if shapes == nil {
		return dev, ifs
	}
	byHost := map[string]book.DeviceMap{} // new host → the row
	for _, d := range append(append([]book.DeviceMap{}, have...), dev...) {
		if _, dup := byHost[d.NewHost]; !dup && d.NewHost != "" {
			byHost[d.NewHost] = d
		}
	}
	vendorOf := map[string]string{} // old host → its vendor
	for _, r := range rows(old, "devices") {
		vendorOf[r.Get("hostname")] = r.Get("vendor")
	}
	byOld := map[string]map[string]string{}
	for i := range ifs {
		m := &ifs[i]
		d := byHost[m.NewHost]
		sh := shapes(d.NewVendor, d.NewModel)
		if sh == nil {
			continue
		}
		if byOld[d.OldHost] == nil {
			byOld[d.OldHost], _ = byShape(old, d.OldHost, sh, names.of(vendorOf[d.OldHost]), names.of(d.NewVendor))
		}
		if name := byOld[d.OldHost][m.OldIf]; name != "" {
			m.NewIf, m.Basis = name, BasisShape(sh.ID)
		}
	}
	return dev, ifs
}

// PickWatched gives a port of the new model for a physical port of an old
// device that a line monitor watches and that 新旧対照表（ポート） does not carry
// over (spec 14.53): what the proposal gives for it, else the first port
// apart from those of the built-in switch. taken tells a name the new
// device has in use already. The name is that of the base interface where
// the new vendor keeps ports apart from them; "" = none is free, or the old
// interface is not a physical port.
func PickWatched(old *model.Dataset, host, oldIf string, sh *Shape, nm, nmNew Names, taken func(string) bool) string {
	if sh == nil {
		return ""
	}
	physical := false
	for _, r := range rows(old, "interfaces") {
		if r.Get("device") == host && r.Get("name") == oldIf {
			physical = r.Get("kind") == "physical" && !isVlanIf(r)
		}
	}
	if !physical {
		return ""
	}
	name := func(port string) string {
		if nmNew != nil {
			if b := nmNew.PortBase(port); b != "" {
				return b
			}
		}
		return port
	}
	free := func(port string) bool {
		return port != "" && port != "-" && !taken(port) && !taken(name(port))
	}
	isPort := map[string]bool{}
	for _, p := range sh.Ports {
		if p.Role != "switch" {
			isPort[p.Name] = true
		}
	}
	out, _ := byShape(old, host, sh, nm, nmNew)
	if p := out[oldIf]; isPort[p] && free(p) {
		return name(p)
	}
	for _, p := range sh.Ports {
		if p.Role != "switch" && free(p.Name) {
			return name(p.Name)
		}
	}
	return ""
}
