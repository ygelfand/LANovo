package tap

import (
	"log/slog"
	"sync"
	"time"

	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/LANovo/internal/board"
	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/feature/alarm"
	"github.com/ygelfand/LANovo/internal/feature/voice"
	"github.com/ygelfand/LANovo/internal/hardware/buttons"
	"github.com/ygelfand/LANovo/internal/hardware/motion"
)

func init() {
	component.Register(sharedcomponent.Device, Get, sharedcomponent.Order(10))
}

type Gesture int

const (
	Single Gesture = iota + 1
	Double
	Triple
)

func (g Gesture) String() string {
	switch g {
	case Single:
		return "single"
	case Double:
		return "double"
	case Triple:
		return "triple"
	}
	return "unknown"
}

const window = 400 * time.Millisecond

type Taps struct {
	window time.Duration
	repeat time.Duration
	act    func(Gesture)

	mu     sync.Mutex
	last   time.Time
	count  int
	settle *time.Timer
}

var Get = sync.OnceValue(func() *Taps {
	b := board.Current()
	t := newTaps(window, b.TapRepeat, act)
	if b.TapThreshold > 0 {
		if err := motion.SetTapThreshold(b.TapThreshold); err != nil {
			slog.Warn("tap sensitivity left as the driver had it", "err", err)
		}
	}
	buttons.Get().Events.Listen(func(e buttons.Event) {
		if e.Button == buttons.Tap && e.Pressed {
			t.Tapped(time.Now())
		}
	})
	return t
})

func newTaps(window, repeat time.Duration, act func(Gesture)) *Taps {
	return &Taps{window: window, repeat: repeat, act: act}
}

func (t *Taps) Name() string { return "taps" }

func (t *Taps) Tapped(at time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.last.IsZero() && at.Sub(t.last) < t.repeat {
		return
	}
	t.last = at
	t.count = min(t.count+1, int(Triple))
	if t.settle != nil {
		t.settle.Stop()
	}
	t.settle = time.AfterFunc(t.window, t.done)
}

func (t *Taps) done() {
	t.mu.Lock()
	g := Gesture(t.count)
	t.count, t.settle = 0, nil
	t.mu.Unlock()
	if g > 0 {
		t.act(g)
	}
}

func act(g Gesture) {
	slog.Debug("tap", "gesture", g)
	if g != Single {
		return
	}
	if a := alarm.Get(); a.Ringing() {
		if !a.Snooze() {
			a.Stop()
		}
		return
	}
	voice.Get().Interrupt()
}
