package pack

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/kojio145/configchief/internal/packs"
)

const m29Pack = `id: sample
version: 0.0.1
schema: 1
syntax: indent
end_marker: '^end$'
hostname: '^hostname (?P<name>\S+)$'
session:
  prompt: '^(?P<host>[\w.\-]+)[>#]'
  show_config: ['^show config$']
`

// loadErr loads a pack made of the files and gives what is wrong with it.
func loadErr(t *testing.T, files map[string]string) string {
	t.Helper()
	fsys := fstest.MapFS{"pack.yaml": {Data: []byte(m29Pack)}}
	for name, text := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(text)}
	}
	p, err := Load(fsys)
	if err != nil {
		return err.Error()
	}
	if p.Session == nil || p.Session.EndMark == nil {
		t.Error("the session does not know the end mark of the pack")
	}
	return ""
}

// A pattern of ignore.yaml that hits a part of a line is an error: it would
// take lines with settings out of sight (B8).
func TestIgnoreMustBeAnchored(t *testing.T) {
	for _, m := range []string{`shutdown`, `^no `, `nagle$`, `^price \$`} {
		got := loadErr(t, map[string]string{"ignore.yaml": "ignore:\n  - {match: '" + m + "', reason: sample}\n"})
		if !strings.Contains(got, "ignore.yaml 1 件目") || !strings.Contains(got, "^ で始めて $ で終えます") {
			t.Errorf("%q: %q", m, got)
		}
	}
	if got := loadErr(t, map[string]string{"ignore.yaml": "ignore:\n  - {match: '^service nagle$', reason: sample}\n"}); got != "" {
		t.Errorf("a whole-line pattern: %q", got)
	}
}

// Every bundled pack is read with these checks (its ignore.yaml, its
// expressions, its lexicon).
func TestBundledPacksLoad(t *testing.T) {
	for _, id := range packs.IDs() {
		fsys, err := packs.FS(id)
		if err != nil {
			t.Fatal(err)
		}
		p, err := Load(fsys)
		if err != nil {
			t.Errorf("%s: %v", id, err)
			continue
		}
		for _, r := range p.Ignore {
			if s := r.Match.String(); !strings.HasPrefix(s, "^") || !strings.HasSuffix(s, "$") {
				t.Errorf("%s %s: %s", id, r.ID, s)
			}
		}
	}
}

// An expression or a template that cannot be read is told when the pack is
// loaded, with its file, its line and the id of its rule (C9).
func TestExpressionsAreChecked(t *testing.T) {
	rules := `rules:
  - id: host
    match: '^hostname (?P<name>\S+)$'
    row: {table: devices, key: {}}
  - id: if
    match: '^interface (?P<name>\S+)$'
    when: "name ==="
    row: {table: interfaces, key: {name: "{{ name | }}"}}
    children:
      - id: if.mtu
        match: '^mtu (?P<n>\d+)$'
        set: {mtu: "{{ n if }}"}
derive:
  - id: bind
    for: x_bind
    as: b
    let: {p: "lookup('x_profile', name=b.profile"}
    each: {m: "b.members |"}
    when: "p and"
    row: {table: interfaces, key: {name: "{{ b.if_name }}"}}
    set: {description: "{% if %}"}
`
	adapt := `adapt:
  - id: tidy
    for: interfaces
    as: i
    when: "i.mtu >"
    note: "{{ i.name ~ }}"
`
	got := loadErr(t, map[string]string{"import/10_rules.yaml": rules, "adapt.yaml": adapt,
		"defaults.yaml": "defaults:\n  - {table: interfaces, column: enabled, value: true, when: \"row.kind ==\"}\n"})
	for _, want := range []string{
		"import/10_rules.yaml:5 if: when「name ===」が読めません",
		"import/10_rules.yaml:5 if: key name「{{ name | }}」が読めません",
		"import/10_rules.yaml:10 if.mtu: set mtu「{{ n if }}」が読めません",
		"import/10_rules.yaml:14 bind: let p「lookup('x_profile', name=b.profile」が読めません",
		"import/10_rules.yaml:14 bind: each m「b.members |」が読めません",
		"import/10_rules.yaml:14 bind: when「p and」が読めません",
		"import/10_rules.yaml:14 bind: set description「{% if %}」が読めません",
		"adapt.yaml:2 tidy: when「i.mtu >」が読めません",
		"adapt.yaml:2 tidy: note「{{ i.name ~ }}」が読めません",
		"defaults.yaml:2 defaults interfaces.enabled: when「row.kind ==」が読めません",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
}

// What a step does not use is an error, not a line left out without a word:
// the items of adapt.yaml in a derive, set without a row, each with remove.
func TestUnusedItemsOfSteps(t *testing.T) {
	rules := `rules:
  - id: host
    match: '^hostname (?P<name>\S+)$'
    row: {table: devices, key: {}}
derive:
  - id: noted
    for: interfaces
    as: i
    row: {table: interfaces, key: {name: "{{ i.name }}"}}
    set: {description: sample}
    note: "sample"
    clear: [mtu]
  - id: gone
    for: interfaces
    as: i
    when: "i.mtu"
    remove: true
    each: {m: "[1]"}
`
	adapt := `adapt:
  - id: told
    for: interfaces
    as: i
    when: "i.mtu"
    note: "sample"
    set: {description: sample}
`
	got := loadErr(t, map[string]string{"import/10_rules.yaml": rules, "adapt.yaml": adapt})
	for _, want := range []string{
		"import/10_rules.yaml:6 noted: clear・note・replace・drop は adapt.yaml の手順にだけ書けます",
		"import/10_rules.yaml:13 gone: remove の derive に each は書けません",
		"adapt.yaml:2 told: set・append は row のある手順にだけ書けます",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
}

// A key the format does not know is still an error inside a rule and a
// step, where the lines are read by this package itself.
func TestUnknownKeys(t *testing.T) {
	for _, c := range []struct{ text, want string }{
		{"rules:\n  - id: host\n    match: '^hostname (?P<name>\\S+)$'\n    row: {table: devices, key: {}}\n    childern: []\n", "line 5: field childern not found"},
		{"rules:\n  - id: host\n    match: '^hostname (?P<name>\\S+)$'\n    row: {table: devices, keys: {}}\n", "line 4: field keys not found"},
		{"rules:\n  - id: host\n    match: '^hostname (?P<name>\\S+)$'\n    emit:\n      - {table: x_host, key: {}, sets: {}}\n", "field sets not found"},
		{"derive:\n  - id: step\n    for: interfaces\n    as: i\n    rows: {table: interfaces, key: {}}\n", "line 5: field rows not found"},
	} {
		if got := loadErr(t, map[string]string{"import/10_rules.yaml": c.text}); !strings.Contains(got, c.want) {
			t.Errorf("no %q in %q", c.want, got)
		}
	}
}

// A word of the lexicon that stands twice is an error: the second would
// never be used.
func TestLexiconDoubles(t *testing.T) {
	rules := "rules:\n  - id: host\n    match: '^hostname (?P<name>\\S+)$'\n    row: {table: devices, key: {}}\n"
	got := loadErr(t, map[string]string{"import/10_rules.yaml": rules, "lexicon.yaml": `mode:
  gre: gre
  ipsec: ipsec
  ipsec: {out: ipsec, aliases: [ipsec-v2]}
role:
  admin: {out: administrator, aliases: [root, root]}
  guest: root
`})
	for _, want := range []string{
		"lexicon.yaml:4 mode: 中立の語「ipsec」が 2 回あります",
		"lexicon.yaml:6 role.admin: 別名「root」が 2 回あります",
		"lexicon.yaml:7 role: メーカーの語「root」に中立の語が 2 つ当たります（admin と guest）",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
}

// same_as names a rule that puts the values; the rule itself may only write
// what its own line says.
func TestSameAsRules(t *testing.T) {
	head := "rules:\n  - id: lines\n    match: '^lines 0$'\n    row: {table: remote_access, key: {}}\n"
	for _, c := range []struct{ more, want string }{
		{"  - id: more\n    match: '^lines 5$'\n    same_as: lines\n", ""},
		{"  - id: more\n    match: '^lines 5$'\n    same_as: nowhere\n", "import/10_rules.yaml:5 more: same_as の規則「nowhere」がありません"},
		{"  - id: more\n    match: '^lines 5$'\n    same_as: more\n", "same_as には、値を入れる規則を書きます"},
		{"  - id: more\n    match: '^lines 5$'\n    same_as: lines\n    row: {table: remote_access, key: {}}\n    append: {lines: '5'}\n", ""},
		{"  - id: more\n    match: '^lines 5$'\n    same_as: lines\n    ignore: 見本\n", "same_as の規則に書けるのは id・match・when と、その行そのものが言う値"},
	} {
		got := loadErr(t, map[string]string{"import/10_rules.yaml": head + c.more})
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%q: %q, want %q", c.more, got, c.want)
		}
	}
}
