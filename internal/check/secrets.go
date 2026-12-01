package check

import (
	"fmt"
	"strings"

	"github.com/kojio145/configchief/internal/model"
	"github.com/kojio145/configchief/internal/schema"
)

// SavedSecret tells whether a secret is in the form a device saved it
// (appendix A 3.26): "<kind> <value>", as the device shows it. The kind is
// one short word of small letters or digits, then one space, then a value
// without a space. The tool knows no vendor: it cannot tell more than the
// shape, so a plain secret of that very shape counts as saved too (the pair
// is then told as one that cannot be compared, never passed in silence).
func SavedSecret(v string) bool {
	kind, val, ok := strings.Cut(v, " ")
	if !ok || kind == "" || val == "" || len(kind) > 8 || strings.ContainsAny(val, " \t\r\n") {
		return false
	}
	for _, r := range kind {
		if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// sameSecret compares the secrets of two ends. Two equal texts are the same
// secret. Two texts that differ are told apart only when both are plain: a
// saved form of one secret differs from device to device, so known is false.
func sameSecret(a, b string) (same, known bool) {
	switch {
	case a == b:
		return true, true
	case a != "" && b != "" && (SavedSecret(a) || SavedSecret(b)):
		return false, false
	}
	return false, true
}

// sealed is the evidence of a pair of secrets: who has which, sealed. The
// key of the finding changes with either value, and with the other end.
func sealed(wa, a, wb, b string) []model.KV {
	return []model.KV{{Name: wa, Value: orNone(Seal(a))}, {Name: wb, Value: orNone(Seal(b))}}
}

func orNone(v string) string {
	if v == "" {
		return "（空）"
	}
	return v
}

// savedPair is a pair of secrets that cannot be compared: one of them is in
// the form a device saved it.
type savedPair struct {
	t            *schema.Table
	r            *model.Row
	col, what    string
	wa, a, wb, b string
}

// maxSavedPairs is how many pairs one finding of X-365 holds at most: the
// evidence of a finding has to fit a cell of the report.
const maxSavedPairs = 50

// secrets compares the secrets of two ends (wa has a, wb has b) and tells
// what it found: rule with differ when they are known to differ; when a
// saved form keeps the tool from knowing, the pair is kept for X-365
// (tellSaved). what names the secret.
func (c *cross) secrets(rule string, t *schema.Table, r *model.Row, col, what, differ, wa, a, wb, b string) {
	dev := device(t, r)
	c.tally.Look("X-365", dev, 1)
	switch same, known := sameSecret(a, b); {
	case same:
	case !known:
		if _, ok := c.saved[dev]; !ok {
			c.savedOrder = append(c.savedOrder, dev)
		}
		c.saved[dev] = append(c.saved[dev], savedPair{t, r, col, what, wa, a, wb, b})
	default:
		c.add(rule, t, r, col, differ, sealed(wa, a, wb, b)...)
	}
}

// tellSaved tells the pairs of secrets that could not be compared (X-365):
// one finding for a device, with every pair in its evidence (appendix C,
// spec 14.31.3). A renewal that keeps the vendor has such a pair wherever
// two devices share a key, since each device saves the key in its own way:
// a finding for every pair is more than a person reads. The finding is on
// the first cell; a pair that comes, goes or changes makes it another
// finding. A device with one pair is told as that pair.
func (c *cross) tellSaved() {
	for _, dev := range c.savedOrder {
		all := c.saved[dev]
		if len(all) == 1 {
			p := all[0]
			c.add("X-365", p.t, p.r, p.col, fmt.Sprintf("%sが、機器が保存した形（種別と値）なので、%s と同じ値かどうかを比べられません", p.what, p.wb), sealed(p.wa, p.a, p.wb, p.b)...)
			continue
		}
		for len(all) > 0 {
			part := all
			if len(part) > maxSavedPairs {
				part = part[:maxSavedPairs]
			}
			all = all[len(part):]
			var whats []string
			var ev []model.KV
			seen := map[string]bool{}
			for _, p := range part {
				if !seen[p.what] {
					seen[p.what] = true
					whats = append(whats, p.what)
				}
				ev = append(ev, model.KV{Name: fmt.Sprintf("%s（%s と %s）", p.what, p.wa, p.wb), Value: orNone(Seal(p.a)) + " と " + orNone(Seal(p.b))})
			}
			first := part[0]
			c.add("X-365", first.t, first.r, first.col, fmt.Sprintf("%s の鍵・パスワード %d 組が、機器が保存した形（種別と値）なので、相手と同じ値かどうかを比べられません（%s）",
				dev, len(part), strings.Join(whats, "・")), ev...)
		}
	}
}
