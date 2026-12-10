package buttons

import (
	"testing"
	"time"
)

// The repeats seen on a Smart Clock 2: one knock reported 0.51 s apart, and
// separate knocks 4.75 s apart.
func TestOneKnockIsOneTap(t *testing.T) {
	var b Buttons
	start := time.Unix(1000, 0)
	for _, c := range []struct {
		after time.Duration
		want  bool
	}{
		{0, true},
		{510 * time.Millisecond, false},
		{5260 * time.Millisecond, true},
		{5770 * time.Millisecond, false},
		{6780 * time.Millisecond, true},
	} {
		if got := b.newTap(start.Add(c.after)); got != c.want {
			t.Errorf("tap at +%v: new %v, want %v", c.after, got, c.want)
		}
	}
}
