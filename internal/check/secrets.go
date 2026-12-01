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

// secrets compares the secrets of two ends (wa has a, wb has b) and tells
// what it found: rule with differ when they are known to differ, X-365 when
// a saved form keeps the tool from knowing. what names the secret.
func (c *cross) secrets(rule string, t *schema.Table, r *model.Row, col, what, differ, wa, a, wb, b string) {
	c.tally.Look("X-365", device(t, r), 1)
	switch same, known := sameSecret(a, b); {
	case same:
	case !known:
		c.add("X-365", t, r, col, fmt.Sprintf("%sが、機器が保存した形（種別と値）なので、%s と同じ値かどうかを比べられません", what, wb), sealed(wa, a, wb, b)...)
	default:
		c.add(rule, t, r, col, differ, sealed(wa, a, wb, b)...)
	}
}
