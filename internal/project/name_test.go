package project

import (
	"strings"
	"testing"
)

func TestCleanName(t *testing.T) {
	for in, want := range map[string]string{
		"  拠点ルータ更改 ":    "拠点ルータ更改",
		"rt-a01 update": "rt-a01 update",
		"CONSOLE":       "CONSOLE",
		"案件.v2":         "案件.v2",
	} {
		if got, err := CleanName(in); err != nil || got != want {
			t.Errorf("%q: %q, %v (want %q)", in, got, err, want)
		}
	}
	for in, word := range map[string]string{
		"":                       "入れてください",
		"   ":                    "入れてください",
		"a/b":                    "「/」",
		`a\b`:                    `「\」`,
		"a:b":                    "「:」",
		"what?":                  "「?」",
		"a|b":                    "「|」",
		"end.":                   "「.」で終え",
		"..":                     "使えません",
		"con":                    "Windows",
		"COM1.txt":               "Windows",
		"lpt9":                   "Windows",
		"a\tb":                   "制御文字",
		strings.Repeat("あ", 101): "長すぎ",
	} {
		if _, err := CleanName(in); err == nil || !strings.Contains(err.Error(), word) {
			t.Errorf("%q: %v (want %q)", in, err, word)
		}
	}
}

// A name that would make the path of the delivery set too long for Windows
// is refused with the length that fits (spec 14.30).
func TestCheckPathLength(t *testing.T) {
	place := `C:\ConfigChief\projects`
	if err := CheckPathLength(place, "拠点ルータ更改"); err != nil {
		t.Errorf("a short name: %v", err)
	}
	long := strings.Repeat("あ", 90)
	err := CheckPathLength(place, long)
	if err == nil || !strings.Contains(err.Error(), "案件名が長すぎます") || !strings.Contains(err.Error(), "文字まで") {
		t.Errorf("a long name: %v", err)
	}
	if err := CheckPathLength(place+`\`+strings.Repeat("d", 200), "a"); err == nil || !strings.Contains(err.Error(), "置き場所") {
		t.Errorf("a deep place: %v", err)
	}
}
