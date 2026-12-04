package ops

import (
	"sort"
	"strings"

	"github.com/kojio145/configchief/internal/tmpl"
)

// The table of the pairs of old and new devices on the screen of the check
// of new configurations (spec 14.40.3): shown as soon as the files are put,
// before a check, so that a person sets the pairs where the check is.

// PairRow is one new configuration and the old device it is set beside.
type PairRow struct {
	New string
	Old string // "" = none
	How string // PairMapping, PairPicked, PairSame; "" = none
	// Refused is a new device a person set beside none (PairNone).
	Refused bool
	// Hints is the old devices of a like name, the likest first (at most
	// 3): offered, never put in by themselves.
	Hints []string
}

// PairTable is the pairs as the next check sets them.
type PairTable struct {
	Rows []PairRow // no pair first, then by new host name
	// Old is the old devices a person can choose: all but those
	// 新旧対照表 sets (to a new device or to none).
	Old []string
	// OldAlone is the old devices no new one is set beside.
	OldAlone []string
	// Unread is the files that could not be read (not in the table).
	Unread int
}

// ConfigCheckPairs reads input/new and input/old and tells how the next
// check sets the new devices beside the old ones. Nothing is written. Nil
// when one side has no file.
func (e *Env) ConfigCheckPairs() (*PairTable, error) {
	news, err := e.Proj.Inputs("new")
	if err != nil || len(news) == 0 {
		return nil, err
	}
	olds, err := e.Proj.Inputs("old")
	if err != nil || len(olds) == 0 {
		return nil, err
	}
	nw, err := e.Import("new", "")
	if err != nil {
		return nil, err
	}
	old, err := e.Import("old", "")
	if err != nil {
		return nil, err
	}
	_, bk, err := e.readBook()
	if err != nil {
		bk = nil
	}
	picks, err := e.Proj.CcPairs()
	if err != nil {
		return nil, err
	}
	t := &PairTable{Old: []string{}, OldAlone: []string{}}
	for _, f := range append(append([]*File{}, nw.Files...), old.Files...) {
		if f.Err != "" && f.Left == "" {
			t.Unread++
		}
	}
	newSet := map[string]bool{}
	var hosts []string
	for _, h := range bookHosts(nw) {
		if !newSet[h] {
			newSet[h] = true
			hosts = append(hosts, h)
		}
	}
	pr := pairUp(bk, old.Data, nw.Data, newSet, picks)
	byNew := map[string]string{}
	for _, d := range pr.have {
		if d.NewHost != "" {
			byNew[d.NewHost] = d.OldHost
		}
	}
	bookTaken := map[string]bool{}
	if bk != nil {
		oldSet := map[string]bool{}
		for _, h := range pr.oldHosts {
			oldSet[h] = true
		}
		for _, d := range bk.Devices {
			if oldSet[d.OldHost] && (d.Out || d.NewHost != "") {
				bookTaken[d.OldHost] = true
			}
		}
	}
	for _, h := range pr.oldHosts {
		if !bookTaken[h] {
			t.Old = append(t.Old, h)
		}
		if !pr.taken[h] {
			t.OldAlone = append(t.OldAlone, h)
		}
	}
	sort.Slice(t.Old, func(i, j int) bool { return tmpl.NaturalLess(t.Old[i], t.Old[j]) })
	sort.Slice(t.OldAlone, func(i, j int) bool { return tmpl.NaturalLess(t.OldAlone[i], t.OldAlone[j]) })
	refused := map[string]bool{}
	for _, p := range picks {
		if p.Old == PairNone {
			refused[p.New] = true
		}
	}
	for _, h := range hosts {
		r := PairRow{New: h, How: pr.how[h]}
		if r.How != "" {
			r.Old = byNew[h]
		} else {
			r.Refused = refused[h]
			if !r.Refused {
				r.Hints = LikeNames(h, t.OldAlone, 3)
			}
		}
		t.Rows = append(t.Rows, r)
	}
	sort.SliceStable(t.Rows, func(i, j int) bool {
		a, b := t.Rows[i], t.Rows[j]
		if (a.How == "") != (b.How == "") {
			return a.How == ""
		}
		return tmpl.NaturalLess(a.New, b.New)
	})
	return t, nil
}

// bookHosts is the host names of the devices a source read.
func bookHosts(s *Source) []string {
	var out []string
	if s == nil || s.Data == nil {
		return nil
	}
	if t := s.Data.Tables["devices"]; t != nil {
		for _, r := range t.Rows {
			if h := r.Get("hostname"); h != "" {
				out = append(out, h)
			}
		}
	}
	return out
}

// LikeNames gives the names of list most like name, the likest first, at
// most n: those that share at least half of the longer name (by the edit
// distance, letters of any case alike). The same input gives the same
// output.
func LikeNames(name string, list []string, n int) []string {
	type cand struct {
		name string
		dist int
	}
	a := strings.ToLower(name)
	var cs []cand
	for _, x := range list {
		b := strings.ToLower(x)
		long := len([]rune(a))
		if l := len([]rune(b)); l > long {
			long = l
		}
		if long == 0 {
			continue
		}
		d := editDistance(a, b)
		if d*2 > long {
			continue
		}
		cs = append(cs, cand{x, d})
	}
	sort.SliceStable(cs, func(i, j int) bool {
		if cs[i].dist != cs[j].dist {
			return cs[i].dist < cs[j].dist
		}
		return tmpl.NaturalLess(cs[i].name, cs[j].name)
	})
	var out []string
	for i := 0; i < len(cs) && i < n; i++ {
		out = append(out, cs[i].name)
	}
	return out
}

func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			c := 1
			if ra[i-1] == rb[j-1] {
				c = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+c)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}
