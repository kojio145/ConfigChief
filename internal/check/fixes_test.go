package check

import (
	"strings"
	"testing"
)

// Every check tells how its findings are put right, and no text is left
// over for a check that is gone.
func TestEveryRuleHasAFix(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range AllRules() {
		seen[r.ID] = true
		if r.Fix == "" {
			t.Errorf("%s has no fix", r.ID)
		}
		if got, _ := Lookup(r.ID); got.Fix != r.Fix {
			t.Errorf("%s: Lookup gives another fix", r.ID)
		}
	}
	for id := range fixes {
		if !seen[id] {
			t.Errorf("a fix for %s, which is not a check", id)
		}
	}
}

// The first sentence of a fix is what a person usually does (spec 14.30.6,
// 8): not "put the row right", and not why the finding is there.
func TestFixStartsWithWhatToDo(t *testing.T) {
	for id, fix := range fixes {
		first, _, _ := strings.Cut(fix, "。")
		for _, vague := range []string{"その行を直します", "ある列を直します"} {
			if strings.HasSuffix(first, vague) {
				t.Errorf("%s: the fix begins with %q, which tells nothing to do: %s", id, vague, fix)
			}
		}
		for _, why := range []string{"使われません", "確かめられません", "だけに書きます", "だけに書けます"} {
			if strings.HasSuffix(first, why) {
				t.Errorf("%s: the fix begins with why (%q), not with what to do: %s", id, why, fix)
			}
		}
	}
}
