package fill

import (
	"regexp"
	"strings"

	"github.com/kojio145/configchief/internal/conftree"
	"github.com/kojio145/configchief/internal/pack"
)

// Matching a configuration with a sample filled for its device (appendix C
// 4.6): both are read with the pack's syntax, as for a change (spec 9.7.4),
// and the lines below the same parent are matched with their blanks made
// one. {{*}} matches one word and {{**}} the rest of the line.

// SampleDiff is what a configuration differs from a sample in.
type SampleDiff struct {
	// Missing are the lines of the sample the configuration does not have
	// (N-906), each with the lines of the sample it stands below. A line of
	// a block that is missing is given with each line below it.
	Missing []Item
	// Extra are the lines of the configuration in a {{#sync}} part of the
	// sample that the sample does not have (N-907), with the lines of the
	// configuration they stand below and their line.
	Extra []Item
}

// MatchSample matches a configuration with a sample filled for its device.
// The texts of the items have their blanks made one; the marks {{*}} and
// {{**}} stay as they are.
func MatchSample(out *Output, current string, p *pack.Pack) (*SampleDiff, error) {
	texts := make([]string, len(out.Lines))
	for i, l := range out.Lines {
		texts[i] = l.Text
	}
	st, err := conftree.Parse(p.Syntax, strings.Join(texts, "\n")+"\n", p.Options)
	if err != nil {
		return nil, err
	}
	ct, err := conftree.Parse(p.Syntax, current, p.Options)
	if err != nil {
		return nil, err
	}
	m := &matcher{out: out, pats: map[*conftree.Node]*regexp.Regexp{}, miss: map[[2]*conftree.Node]int{}, diff: &SampleDiff{}}
	m.all, m.prefixes = syncMarks(out, st, p.Syntax)
	m.walk(st.Root, ct.Root, false, nil, nil)
	return m.diff, nil
}

type matcher struct {
	out      *Output
	all      map[*conftree.Node]bool
	prefixes map[*conftree.Node][]string
	// pats are the patterns of the lines that hold a wild place (nil for a
	// line that is matched as it is).
	pats map[*conftree.Node]*regexp.Regexp
	miss map[[2]*conftree.Node]int
	diff *SampleDiff
}

// The patterns the wild places become: a word holds no blank; the rest of
// the line is one character or more. Neither crosses into the text of a
// block ("\x00", see key).
const (
	wordPattern = `[^ \t\x00\n]+`
	restPattern = `[^\x00\n]+`
)

// wild gives the pattern a line of the sample is matched by, nil when it
// holds no wild place.
func (m *matcher) wild(n *conftree.Node) *regexp.Regexp {
	if re, ok := m.pats[n]; ok {
		return re
	}
	var re *regexp.Regexp
	if m.isWild(n) {
		k := key(n)
		var sb strings.Builder
		sb.WriteString("^")
		at := 0
		for _, w := range wildRe.FindAllStringSubmatchIndex(k, -1) {
			sb.WriteString(regexp.QuoteMeta(k[at:w[0]]))
			if k[w[2]:w[3]] == "**" {
				sb.WriteString(restPattern)
			} else {
				sb.WriteString(wordPattern)
			}
			at = w[1]
		}
		sb.WriteString(regexp.QuoteMeta(k[at:]))
		sb.WriteString("$")
		re = regexp.MustCompile(sb.String())
	}
	m.pats[n] = re
	return re
}

// isWild tells a line (or a line of its block) that the filling marked.
func (m *matcher) isWild(n *conftree.Node) bool {
	at := func(line int) bool {
		i := line - 1
		return i >= 0 && i < len(m.out.Lines) && m.out.Lines[i].Wild
	}
	if at(n.Line) {
		return true
	}
	if n.Block != "" {
		for _, c := range n.Children {
			if c.Body && at(c.Line) {
				return true
			}
		}
	}
	return false
}

// pairs gives, for each line of the sample, the line of the configuration
// it stands for (nil = none). The lines written as they are take theirs
// first; then each line with a wild place takes, of the lines it matches
// that are left, the one that misses the fewest lines below it (the first
// of them on a tie).
func (m *matcher) pairs(sk, ck []*conftree.Node) []*conftree.Node {
	res := make([]*conftree.Node, len(sk))
	used := make([]bool, len(ck))
	for i, s := range sk {
		if m.wild(s) != nil {
			continue
		}
		k := key(s)
		for j, c := range ck {
			if !used[j] && key(c) == k {
				used[j] = true
				res[i] = c
				break
			}
		}
	}
	for i, s := range sk {
		re := m.wild(s)
		if re == nil {
			continue
		}
		best, least := -1, 0
		for j, c := range ck {
			if used[j] || !re.MatchString(key(c)) {
				continue
			}
			n := 0
			if s.Block == "" {
				n = m.missing(s, c)
			}
			if best < 0 || n < least {
				best, least = j, n
				if n == 0 {
					break
				}
			}
		}
		if best >= 0 {
			used[best] = true
			res[i] = ck[best]
		}
	}
	return res
}

// missing counts the lines below s that c does not have.
func (m *matcher) missing(s, c *conftree.Node) int {
	k := [2]*conftree.Node{s, c}
	if n, ok := m.miss[k]; ok {
		return n
	}
	sk := kids(s)
	n := 0
	for i, p := range m.pairs(sk, kids(c)) {
		switch {
		case p == nil:
			n += size(sk[i])
		case sk[i].Block == "":
			n += m.missing(sk[i], p)
		}
	}
	m.miss[k] = n
	return n
}

// size counts a line and the lines below it.
func size(n *conftree.Node) int {
	c := 1
	for _, k := range kids(n) {
		c += size(k)
	}
	return c
}

// walk matches the lines below s (the sample) and c (the configuration).
// synced: c's lines not in the sample are extra.
func (m *matcher) walk(s, c *conftree.Node, synced bool, spath, cpath []string) {
	sk, ck := kids(s), kids(c)
	pr := m.pairs(sk, ck)
	used := map[*conftree.Node]bool{}
	for i, sn := range sk {
		text := conftree.Normalize(sn.Text)
		cn := pr[i]
		if cn == nil {
			m.lack(sn, spath)
			continue
		}
		used[cn] = true
		if sn.Block != "" {
			continue
		}
		m.walk(sn, cn, synced || m.all[sn], add(spath, text), add(cpath, conftree.Normalize(cn.Text)))
	}
	words := m.prefixes[s]
	for _, cn := range ck {
		if used[cn] {
			continue
		}
		text := conftree.Normalize(cn.Text)
		if (synced && s.Line > 0) || hasWords(text, words) {
			m.diff.Extra = append(m.diff.Extra, Item{Path: cpath, Text: text, Line: cn.Line})
		}
	}
}

// lack gives a line of the sample that is missing, and the lines below it.
func (m *matcher) lack(n *conftree.Node, path []string) {
	text := conftree.Normalize(n.Text)
	m.diff.Missing = append(m.diff.Missing, Item{Path: path, Text: text})
	for _, k := range kids(n) {
		m.lack(k, add(path, text))
	}
}

func add(path []string, s string) []string {
	return append(path[:len(path):len(path)], s)
}
