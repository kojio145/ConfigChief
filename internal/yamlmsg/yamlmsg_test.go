package yamlmsg

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// sample is a file of settings as a person writes one.
type sample struct {
	Name  string            `yaml:"name"`
	Count int               `yaml:"count"`
	Rate  float64           `yaml:"rate"`
	On    bool              `yaml:"on"`
	List  []string          `yaml:"list"`
	Map   map[string]string `yaml:"map"`
	Sub   struct {
		A string `yaml:"a"`
	} `yaml:"sub"`
}

func decode(text string) error {
	var s sample
	dec := yaml.NewDecoder(bytes.NewReader([]byte(text)))
	dec.KnownFields(true)
	if err := dec.Decode(&s); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

// TestWhy reads broken files with the reader itself and looks at what is
// told of each: the line, Japanese words, and nothing of the reader's own.
func TestWhy(t *testing.T) {
	cases := []struct {
		name, text string
		want       []string
	}{
		{"an open bracket", "name: [\n", []string{"1 行目: 値の書き方が途中で終わっています。かっこや引用符が閉じているか確かめてください（誤りは、この行か、その下の行にあります）"}},
		{"a closing bracket alone", "name: x\ncount: ]\n", []string{"1 行目: 値の書き方が途中で終わっています", "この行か、その下の行"}},
		{"a line indented under a value", "name: rt-a01\n  count: 2\n", []string{"2 行目: 「:」を書けない所に「:」があります", "字下げ"}},
		{"a colon in a value", "name: site: east\n", []string{"1 行目: 「:」を書けない所に「:」があります", "引用符"}},
		{"a value that begins with @", "name: @rt-a01\n", []string{"1 行目: 値の先頭に書けない文字", "引用符"}},
		{"a tab before a name", "sub:\n\ta: x\n", []string{"2 行目: 値の先頭に書けない文字", "半角の空白"}},
		{"a name without a colon", "name: rt-a01\ncount\non: true\n", []string{"2 行目: 「名前: 値」の「:」が見つかりません"}},
		{"a line outside the list", "name: rt-a01\n- a\n", []string{"1 行目: 「名前: 値」の形になっていない所があります", "この行か、その下の行"}},
		{"a quote too many", "name: 'it's'\n", []string{"1 行目: 「名前: 値」の形になっていない所があります", "引用符"}},
		{"a double quote left open", "name: \"rt-a01\ncount: 2\n", []string{"3 行目: 引用符（\" や '）が閉じないまま、ファイルが終わっています"}},
		{"a single quote left open", "count: 2\nname: 'rt-a01\n", []string{"2 行目: 引用符（\" や '）が閉じないまま、ファイルが終わっています"}},
		{"a list left open", "list: [a, b\ncount: 2\n", []string{"1 行目: [ ] の並びが閉じていません"}},
		{"a map left open", "map: {a: b\ncount: 2\n", []string{"1 行目: { } の並びが閉じていません"}},
		{"a name in a list", "- a\nname: x\n", []string{"1 行目: 「- 」で始まる並びの途中に、「- 」で始まらない行があります"}},
		{"a tab as the indent", "name: x\n\tcount: 2\n", []string{"2 行目: 字下げ（行の頭の空白）にタブがあります"}},
		{"a backslash in double quotes", "name: \"^\\d+$\"\n", []string{"1 行目: 二重引用符（\" \"）の中の「\\」の後ろに、使えない文字があります", "一重引用符"}},
		{"a broken \\x", "name: \"a\\xZZ\"\n", []string{"1 行目: 二重引用符"}},
		{"a value that begins with *", "name: *abc\n", []string{"「*abc」は、そのままでは書けません", "引用符"}},
		{"words after |", "name: |x\n  a\n", []string{"1 行目: 「|」や「>」の後ろには何も書けません"}},
		{"a line that begins with %", "%foo\nname: x\n", []string{"1 行目: 「%」で始まる行は書けません"}},
		{"--- inside quotes", "name: \"abc\n---\n\"\n", []string{"2 行目: 引用符が閉じないうちに、「---」か「...」の行があります"}},
		{"a control character", "name: \x01\n", []string{"読めない文字があります", "UTF-8"}},
		{"not UTF-8", "name: \xff\n", []string{"読めない文字があります", "UTF-8"}},
		{"a merge key", "<<: x\n", []string{"「<<」という名前は使えません"}},

		{"a word for a number", "name: x\ncount: many\n", []string{"2 行目: 「many」は、ここには書けません。数を書いてください"}},
		{"a word for a rate", "rate: abc\n", []string{"1 行目: 「abc」は、ここには書けません。数を書いてください"}},
		{"a word for a switch", "on: maybe\n", []string{"1 行目: 「maybe」は、ここには書けません。true か false を書いてください"}},
		{"a long word is cut", "count: abcdefghijklmn\n", []string{"1 行目: 「abcdefg…」は、ここには書けません"}},
		{"a value for a list", "list: a\n", []string{"1 行目: 「a」は、ここには書けません。「- 」で始まる行を並べるか、[a, b] の形で書いてください"}},
		{"a list for a map", "map: [a]\n", []string{"1 行目: 並び（「- 」の行や [ ]）は、ここには書けません。「名前: 値」の形で書いてください"}},
		{"a value for a group", "sub: x\n", []string{"1 行目: 「x」は、ここには書けません。「名前: 値」の形で書いてください"}},
		{"a list for a value", "name: [a]\n", []string{"1 行目: 並び（「- 」の行や [ ]）は、ここには書けません。値を 1 つだけ書いてください"}},
		{"a map for a value", "name: {a: b}\n", []string{"1 行目: 「名前: 値」の並びは、ここには書けません。値を 1 つだけ書いてください"}},
		{"a list for a number", "count:\n  - 1\n", []string{"2 行目: 並び（「- 」の行や [ ]）は、ここには書けません。数を書いてください"}},
		{"a list at the top", "- a\n- b\n", []string{"1 行目: 並び（「- 」の行や [ ]）は、ここには書けません。「名前: 値」の形で書いてください"}},
		{"a mistyped name", "name: x\nnmae: y\n", []string{"2 行目: 「nmae」という名前の設定はありません。つづりと字下げを確かめてください"}},
		{"a name twice", "name: x\ncount: 1\nname: y\n", []string{"3 行目: 「name」が 2 回あります（1 回目は 1 行目）。1 つにまとめてください"}},
		{"two mistakes", "count: many\nnmae: y\n", []string{"1 行目: 「many」は、ここには書けません。数を書いてください ／ 2 行目: 「nmae」という名前の設定はありません"}},
	}
	for _, c := range cases {
		err := decode(c.text)
		if err == nil {
			t.Errorf("%s: %q is read without a mistake", c.name, c.text)
			continue
		}
		got := Why(err)
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: %q\n  got  %s\n  want %s\n  (the reader: %v)", c.name, c.text, got, w, err)
			}
		}
		if strings.Contains(got, Lead) || strings.Contains(got, "yaml:") || strings.Contains(got, "line ") || strings.HasSuffix(got, "。") {
			t.Errorf("%s: %q is told as %q (the reader: %v)", c.name, c.text, got, err)
		}
	}
}

// TestWhyOther: what the table does not have keeps the words of the reader
// in brackets; the words of the tool itself stay as they are.
func TestWhyOther(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{nil, ""},
		{errors.New("yaml: line 4: something new of a later version"), "4 行目: 書き方に誤りがあります（something new of a later version）"},
		{errors.New("yaml: something without a line"), "書き方に誤りがあります（something without a line）"},
		{errors.New("yaml: unknown problem parsing YAML content"), "書き方に誤りがあります"},
		{errors.New("line 5: field childern not found in type pack.ruleY"), "5 行目: 「childern」という名前の設定はありません。つづりと字下げを確かめてください"},
		{errors.New("yaml: line 2: 加工の名前が空です"), "2 行目: 加工の名前が空です"},
		{errors.New("列の名前が空です"), "列の名前が空です"},
		{fmt.Errorf("rules/a.yaml: %w", &yaml.TypeError{Errors: []string{"line 3: cannot unmarshal !!map into []string", "line 7: field x already set in type main.T"}}),
			"3 行目: 「名前: 値」の並びは、ここには書けません。「- 」で始まる行を並べるか、[a, b] の形で書いてください ／ 7 行目: 「x」が 2 回あります。1 つにまとめてください"},
	}
	for _, c := range cases {
		if got := Why(c.err); got != c.want {
			t.Errorf("%v:\n  got  %s\n  want %s", c.err, got, c.want)
		}
	}
}
