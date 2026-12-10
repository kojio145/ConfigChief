// Package yamlmsg tells a mistake in a YAML file a person wrote (the
// settings of a case, its rules, a column mapping, a file of a vendor pack)
// in Japanese: what is wrong and how to mend it, with the line the reader
// names (spec 14.48.4 item 7). The reader itself speaks English only.
package yamlmsg

import (
	"errors"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Lead begins what is told of a mistake this package has no words for; the
// words of the reader follow it in brackets.
const Lead = "書き方に誤りがあります"

// Why tells the mistake err names: "3 行目: …" for each one, several joined
// by " ／ ". A nil error gives "". A text that is Japanese already (a
// mistake the tool itself found while reading) stays as it is.
func Why(err error) string {
	if err == nil {
		return ""
	}
	var te *yaml.TypeError
	if errors.As(err, &te) && len(te.Errors) > 0 {
		out := make([]string, 0, len(te.Errors))
		for _, e := range te.Errors {
			out = append(out, one(e))
		}
		return strings.Join(out, " ／ ")
	}
	return one(err.Error())
}

var (
	reLine    = regexp.MustCompile(`(?s)^line (\d+): (.*)$`)
	reCannot  = regexp.MustCompile("(?s)^cannot unmarshal !!(\\S+?)(?: `(.*)`)? into (.+)$")
	reUnknown = regexp.MustCompile(`^field (\S+) not found in type `)
	reTwice   = regexp.MustCompile(`^mapping key "(.*)" already defined at line (\d+)$`)
	reSet     = regexp.MustCompile(`^field (\S+) already set in type `)
	reAnchor  = regexp.MustCompile(`^unknown anchor '(.*)' referenced$`)
)

// one tells one mistake, as the reader words it ("yaml: line 3: …").
func one(text string) string {
	text = strings.Join(strings.Fields(strings.TrimPrefix(strings.TrimSpace(text), "yaml: ")), " ")
	line := ""
	if m := reLine.FindStringSubmatch(text); m != nil {
		line, text = m[1], m[2]
	}
	if !ascii(text) {
		// Words of the tool itself, not of the reader.
		return at(line, text)
	}
	if msg, ok := typed(text); ok {
		return at(line, msg)
	}
	if msg, ok := syntax[text]; ok {
		// The reader names no line for a mistake in the first one.
		if line == "" {
			line = "1"
		}
		return at(line, msg)
	}
	if msg, ok := noLine[text]; ok {
		return at(line, msg)
	}
	if text == "" {
		return at(line, Lead)
	}
	return at(line, Lead+"（"+text+"）")
}

func at(line, msg string) string {
	if line == "" {
		return msg
	}
	return line + " 行目: " + msg
}

func ascii(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// The mistakes of the writing itself (the scanner and the parser of the
// reader), by what the reader says.
const (
	tab      = "字下げ（行の頭の空白）にタブがあります。タブを消して、半角の空白で書いてください"
	tag      = "「!」で始まる値は、そのままでは書けません。値を引用符（' '）で囲んでください"
	percent  = "「%」で始まる行は書けません。値なら引用符（' '）で囲み、要らない行なら消してください"
	escape   = "二重引用符（\" \"）の中の「\\」の後ろに、使えない文字があります。「\\」をそのまま書くときは、値を一重引用符（' '）で囲んでください"
	charset  = "読めない文字があります。ファイルを UTF-8 で保存し直し、目に見えない制御文字が混じっていないか確かめてください"
	blockEnd = "「|」や「>」の後ろには何も書けません。値は次の行から字下げして書くか、「|」「>」で始まる値を引用符（' '）で囲んでください"
)

// below is added to what the parser of the reader finds: the line it names
// for those is the one before the place it stopped at, or the one the
// group of lines begins in.
const below = "（誤りは、この行か、その下の行にあります）"

var syntax = map[string]string{
	"did not find expected node content":                           "値の書き方が途中で終わっています。かっこや引用符が閉じているか確かめてください" + below,
	"mapping values are not allowed in this context":               "「:」を書けない所に「:」があります。字下げ（行の頭の空白の数）が前後の行とそろっているか確かめ、値に「: 」を含むときは値を引用符（' '）で囲んでください",
	"found character that cannot start any token":                  "値の先頭に書けない文字（タブ・@・` など）があります。字下げは半角の空白で書き、記号で始まる値は引用符（' '）で囲んでください",
	"could not find expected ':'":                                  "「名前: 値」の「:」が見つかりません。「:」とその後ろの空白を書いたか、字下げが前後の行とそろっているか確かめてください",
	"did not find expected key":                                    "「名前: 値」の形になっていない所があります。字下げが前後の行とそろっているか、引用符やかっこが余ったり欠けたりしていないか確かめてください" + below,
	"found unexpected end of stream":                               "引用符（\" や '）が閉じないまま、ファイルが終わっています。開いたままの引用符を探して、閉じる引用符を書いてください",
	"did not find expected ',' or ']'":                             "[ ] の並びが閉じていません。閉じる「]」と、値の間の「,」を確かめてください" + below,
	"did not find expected ',' or '}'":                             "{ } の並びが閉じていません。閉じる「}」と、値の間の「,」を確かめてください" + below,
	"did not find expected '-' indicator":                          "「- 」で始まる並びの途中に、「- 」で始まらない行があります。行の頭に「- 」を書くか、字下げを直してください" + below,
	"block sequence entries are not allowed in this context":       "「- 」を書けない所に「- 」があります。「名前:」の行で改行し、次の行から字下げして「- 」を書いてください",
	"mapping keys are not allowed in this context":                 "「?」で始まる書き方は、ここでは使えません。「名前: 値」の形で書いてください",
	"did not find expected <document start>":                       "読めない行があります。字下げが前後の行とそろっているか、余分な記号が無いか確かめてください" + below,
	"did not find expected <stream-start>":                         "読めない行があります。字下げが前後の行とそろっているか、余分な記号が無いか確かめてください" + below,
	"found unexpected document indicator":                          "引用符が閉じないうちに、「---」か「...」の行があります。閉じる引用符を書いてください",
	"found a tab character that violates indentation":              tab,
	"found a tab character where an indentation space is expected": tab,
	"found unknown escape character":                               escape,
	"did not find expected hexdecimal number":                      escape,
	"found invalid Unicode character escape code":                  escape,
	"did not find expected comment or line break":                  blockEnd,
	"found an indentation indicator equal to 0":                    blockEnd,
	"did not find expected alphabetic or numeric character":        "「*」か「&」で始まる値は、そのままでは書けません。値を引用符（' '）で囲んでください",
	"found undefined tag handle":                                   tag,
	"did not find expected tag URI":                                tag,
	"did not find expected '!'":                                    tag,
	"did not find the expected '>'":                                tag,
	"did not find URI escaped octet":                               tag,
	"found unknown directive name":                                 percent,
	"found duplicate %YAML directive":                              percent,
	"found duplicate %TAG directive":                               percent,
	"found incompatible YAML document":                             percent,
	"found unexpected non-alphabetical character":                  percent,
	"did not find expected whitespace or line break":               percent,
	"did not find expected whitespace":                             percent,
	"did not find expected version number":                         percent,
	"did not find expected digit or '.' character":                 percent,
	"found extremely long version number":                          percent,
	"found an incorrect leading UTF-8 octet":                       charset,
	"found an incorrect trailing UTF-8 octet":                      charset,
}

// The mistakes the reader names no line for, wherever they are.
var noLine = map[string]string{
	"invalid leading UTF-8 octet":                             charset,
	"invalid trailing UTF-8 octet":                            charset,
	"incomplete UTF-8 octet sequence":                         charset,
	"invalid length of a UTF-8 sequence":                      charset,
	"invalid Unicode character":                               charset,
	"control characters are not allowed":                      charset,
	"map merge requires map or sequence of maps as the value": "「<<」という名前は使えません。ほかの名前で書くか、引用符（' '）で囲んでください",
	"unknown problem parsing YAML content":                    Lead,
}

// typed tells a value of the wrong kind, a name that is not known, and a
// name written twice.
func typed(text string) (string, bool) {
	if m := reCannot.FindStringSubmatch(text); m != nil {
		var got string
		switch {
		case m[1] == "seq":
			got = "並び（「- 」の行や [ ]）"
		case m[1] == "map":
			got = "「名前: 値」の並び"
		default:
			got = "「" + strings.Replace(m[2], "...", "…", 1) + "」"
		}
		return got + "は、ここには書けません。" + want(m[3]), true
	}
	if m := reUnknown.FindStringSubmatch(text); m != nil {
		return "「" + m[1] + "」という名前の設定はありません。つづりと字下げを確かめてください", true
	}
	if m := reTwice.FindStringSubmatch(text); m != nil {
		return "「" + m[1] + "」が 2 回あります（1 回目は " + m[2] + " 行目）。1 つにまとめてください", true
	}
	if m := reSet.FindStringSubmatch(text); m != nil {
		return "「" + m[1] + "」が 2 回あります。1 つにまとめてください", true
	}
	if m := reAnchor.FindStringSubmatch(text); m != nil {
		return "「*" + m[1] + "」は、そのままでは書けません。「*」で始まる値は引用符（' '）で囲んでください", true
	}
	return "", false
}

var reNumber = regexp.MustCompile(`^(u?int(8|16|32|64)?|float(32|64))$`)

// want tells what is to be written where a Go type is filled.
func want(typ string) string {
	typ = strings.TrimLeft(typ, "*")
	switch {
	case reNumber.MatchString(typ):
		return "数を書いてください"
	case typ == "bool":
		return "true か false を書いてください"
	case typ == "string":
		return "値を 1 つだけ書いてください（「: 」や記号を含む値は引用符（' '）で囲みます）"
	case strings.HasPrefix(typ, "["):
		return "「- 」で始まる行を並べるか、[a, b] の形で書いてください"
	}
	return "「名前: 値」の形で書いてください"
}
