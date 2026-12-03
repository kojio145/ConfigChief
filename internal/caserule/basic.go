package caserule

import (
	"github.com/kojio145/configchief/internal/schema"
	"github.com/kojio145/configchief/internal/tmpl"
)

// ParseBasic reads the bundled rules of a pack (appendix C 4.7): the same
// way as Parse, but the IDs are those that begin with "B-", and only those,
// which a rule of a case cannot have.
func ParseBasic(file string, data []byte, sc *schema.Set, eng *tmpl.Engine) ([]*Rule, []string) {
	return parseYAML(file, data, sc, eng, true)
}
