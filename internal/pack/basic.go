package pack

import (
	"bytes"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/kojio145/configchief/internal/caserule"
	"github.com/kojio145/configchief/internal/schema"
	"github.com/kojio145/configchief/internal/tmpl"
)

// lintBasic checks rules.yaml, the rules bundled with a pack (appendix C
// 4.7): written the way a rule of a case is (caserule.ParseBasic), with IDs
// that begin with "B-", for the devices of the pack only, rules of lines
// only (a generation does not run them, and the design data of a new
// configuration is not what the vendor's advice speaks of), and each with
// the public document it rests on (note).
func lintBasic(p *Pack, sc *schema.Set, eng *tmpl.Engine) []string {
	if p.BasicRules == nil {
		return nil
	}
	const file = "rules.yaml"
	rules, problems := caserule.ParseBasic(file, p.BasicRules, sc, eng)
	problems = append(problems, caserule.Doubled(rules)...)
	for _, r := range rules {
		if !strings.HasPrefix(r.ID, "B-") {
			problems = append(problems, fmt.Sprintf("%s の %s: 同梱の基本ルールの id は B- で始めます", file, r.ID))
		}
		if len(r.Devices) != 1 || r.Devices[0] != "vendor:"+p.ID {
			problems = append(problems, fmt.Sprintf("%s の %s: devices は「vendor:%s」だけを書きます", file, r.ID, p.ID))
		}
		if !r.OfLines() {
			problems = append(problems, fmt.Sprintf("%s の %s: 同梱の基本ルールは、行のルール（require_line・forbid_line）だけです", file, r.ID))
		}
	}
	// The notes: caserule reads them and keeps nothing of them.
	var notes struct {
		Rules []struct {
			ID   string `yaml:"id"`
			Note string `yaml:"note"`
		} `yaml:"rules"`
	}
	if err := yaml.NewDecoder(bytes.NewReader(p.BasicRules)).Decode(&notes); err == nil {
		for i, r := range notes.Rules {
			if strings.TrimSpace(r.Note) == "" {
				name := fmt.Sprintf("%d 件目", i+1)
				if r.ID != "" {
					name = r.ID
				}
				problems = append(problems, fmt.Sprintf("%s の %s: note に、根拠の公開資料（資料の名前と章）を書きます", file, name))
			}
		}
	}
	return problems
}
