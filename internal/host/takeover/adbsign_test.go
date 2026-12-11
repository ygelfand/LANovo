package takeover

import "testing"

func TestADBLockedOnlyWhenInitMarkedIt(t *testing.T) {
	for _, c := range []struct {
		mark, debuggable string
		want             bool
	}{
		{"none", "0", true},
		{"none\n", "0\n", true},
		{"", "1", false},
		{"", "0", false},
		{"none", "1", false},
	} {
		if got := adbLocked(c.mark, c.debuggable); got != c.want {
			t.Errorf("adbLocked(%q, %q) = %v, want %v", c.mark, c.debuggable, got, c.want)
		}
	}
}
