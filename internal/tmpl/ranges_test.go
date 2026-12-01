package tmpl

import (
	"fmt"
	"testing"
)

// A list of numbers and ranges becomes the numbers, in order and once each.
func TestRanges(t *testing.T) {
	for _, c := range []struct {
		in   []string
		want string
	}{
		{[]string{"10", "30-32", "10"}, "[10 30 31 32]"},
		{[]string{"20,10 5-6"}, "[5 6 10 20]"},
		{[]string{"all"}, "[]"},
		{[]string{"ALL"}, "[]"},
		{[]string{"None", "10"}, "[10]"},
		{nil, "[]"},
	} {
		got, err := Ranges(c.in)
		if err != nil || fmt.Sprint(got) != c.want {
			t.Errorf("%v: %v, %v; want %s", c.in, got, err, c.want)
		}
	}
	for _, bad := range []string{"10-", "32-30", "a1", "1-9999", "add", "allx", "１０"} {
		if _, err := Ranges([]string{bad}); err == nil {
			t.Errorf("%q: no error", bad)
		}
	}
	e := New(Options{})
	if got, err := e.Expand("{{ ['10', '30-31'] | ranges | join(' ') }}", nil); err != nil || got != "10 30 31" {
		t.Errorf("the filter: %q, %v", got, err)
	}
	// A word that is no number stops the template, and the message names
	// the value when the template tells what it is (4-10).
	_, err := e.Expand("{{ ['10', 'add'] | ranges('sw-a01 の GigabitEthernet1/0/1 の「タグ付きで通す VLAN」') }}", nil)
	if err == nil || err.Error() != "sw-a01 の GigabitEthernet1/0/1 の「タグ付きで通す VLAN」: 「add」は、番号でも番号の範囲でも all・none でもありません" {
		t.Errorf("the filter with a name: %v", err)
	}
	if _, err := e.Expand("{{ ['add'] | ranges }}", nil); err == nil || err.Error() != "「add」は、番号でも番号の範囲でも all・none でもありません" {
		t.Errorf("the filter without a name: %v", err)
	}
	if _, err := e.Expand("{{ ['10'] | ranges('a', 'b') }}", nil); err == nil {
		t.Error("two arguments: no error")
	}
}
