package buttons

import (
	"log/slog"
	"sync"
	"time"

	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/LANovo/internal/board"
	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/feature/alarm"
	"github.com/ygelfand/LANovo/internal/feature/voice"
	"github.com/ygelfand/LANovo/internal/feature/volume"
	"github.com/ygelfand/LANovo/internal/hardware/buttons"
	"github.com/ygelfand/LANovo/internal/hardware/motion"
)

func init() {
	component.Register(sharedcomponent.Device, Get, sharedcomponent.Order(10))
}

type Buttons struct {
	mu      sync.Mutex
	lastTap time.Time
}

// The driver checks every half second and can report one knock twice.
const tapRepeat = time.Second

// newTap reports whether a tap at now is a new knock rather than a repeat.
func (b *Buttons) newTap(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.lastTap.IsZero() && now.Sub(b.lastTap) < tapRepeat {
		return false
	}
	b.lastTap = now
	return true
}

var (
	once   sync.Once
	shared *Buttons
)

func Get() *Buttons {
	once.Do(func() {
		shared = &Buttons{}
		if v := board.Current().TapThreshold; v > 0 {
			if err := motion.SetTapThreshold(v); err != nil {
				slog.Warn("tap sensitivity left as the driver had it", "err", err)
			} else {
				slog.Info("tap threshold", "active_th", v)
			}
		}
		buttons.Get().Events.Listen(shared.on)
	})
	return shared
}

func (b *Buttons) Name() string { return "button actions" }

func (b *Buttons) on(e buttons.Event) {
	slog.Debug("button", "which", e.Button, "pressed", e.Pressed)

	if !e.Pressed {
		return
	}

	switch e.Button {
	case buttons.VolumeUp:
		volume.Get().Adjust(volume.Get().Target(), 1)
	case buttons.VolumeDown:
		volume.Get().Adjust(volume.Get().Target(), -1)
	case buttons.Tap:
		if !b.newTap(time.Now()) {
			slog.Debug("tap repeated, ignored")
			return
		}
		// A ringing alarm snoozes, as the stock tap did; else it stops, like the stop word.
		if a := alarm.Get(); a.Ringing() {
			if !a.Snooze() {
				a.Stop()
			}
			return
		}
		voice.Get().Interrupt()
	}
}
