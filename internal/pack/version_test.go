package pack

import "testing"

// Versions are compared by their numbers from the left, whatever the vendor
// writes around them (checks G-615, G-616; appendix B 6.1).
func TestCompareVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
		ok   bool
	}{
		{"10.4", "10.4", 0, true},
		{"10.4", "10.4.0", 0, true},
		{"Ver.10.4.16", "10.4", 1, true},
		{"10.3.12", "10.4", -1, true},
		{"9.6", "10.4", -1, true},
		{"10.10", "10.9", 1, true},
		{"8.10", "8.9", 1, true},
		{"7.5.50", "7.5", 1, true},
		{"new", "10.4", 0, false},
		{"", "10.4", 0, false},
	} {
		got, ok := CompareVersions(c.a, c.b)
		if got != c.want || ok != c.ok {
			t.Errorf("CompareVersions(%q, %q) = %d, %v; want %d, %v", c.a, c.b, got, ok, c.want, c.ok)
		}
	}
}
