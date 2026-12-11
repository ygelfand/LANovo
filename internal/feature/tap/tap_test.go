package tap

import (
	"testing"
	"time"
)

func rig(t *testing.T, repeat time.Duration) (*Taps, chan Gesture) {
	t.Helper()
	got := make(chan Gesture, 4)
	return newTaps(20*time.Millisecond, repeat, func(g Gesture) { got <- g }), got
}

func next(t *testing.T, got chan Gesture) Gesture {
	t.Helper()
	select {
	case g := <-got:
		return g
	case <-time.After(time.Second):
		t.Fatal("no gesture")
		return 0
	}
}

func TestTapsWithinTheWindowMakeOneGesture(t *testing.T) {
	for want, taps := range map[Gesture]int{Single: 1, Double: 2, Triple: 3} {
		tp, got := rig(t, 0)
		at := time.Now()
		for i := range taps {
			tp.Tapped(at.Add(time.Duration(i) * time.Millisecond))
		}
		if g := next(t, got); g != want {
			t.Errorf("%d taps made %v, want %v", taps, g, want)
		}
	}
}

func TestMoreThanThreeTapsStayATriple(t *testing.T) {
	tp, got := rig(t, 0)
	at := time.Now()
	for i := range 5 {
		tp.Tapped(at.Add(time.Duration(i) * time.Millisecond))
	}
	if g := next(t, got); g != Triple {
		t.Errorf("five taps made %v", g)
	}
}

func TestARepeatedKnockCountsOnce(t *testing.T) {
	tp, got := rig(t, time.Second)
	at := time.Now()
	tp.Tapped(at)
	tp.Tapped(at.Add(500 * time.Millisecond))
	if g := next(t, got); g != Single {
		t.Errorf("a knock and its repeat made %v", g)
	}
}
