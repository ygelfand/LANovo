package dock

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"sync"
	"sync/atomic"
	"time"

	esphome "github.com/ygelfand/go-esphome-device"

	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/LANovo/internal/board"
	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/alarm"
	"github.com/ygelfand/LANovo/internal/feature/timer"
	"github.com/ygelfand/LANovo/internal/hardware/chargebase"
)

func init() {
	component.Register(sharedcomponent.Device, Get, sharedcomponent.Order(16),
		component.Needs(board.Dock))
}

// A phone takes 7 to 10 seconds from being set down to charging.
const pollEvery = 3 * time.Second

// flashEvery is each half of the flash: on this long, then off as long.
const flashEvery = 700 * time.Millisecond

type base interface {
	Light(level int) error
	Status() (chargebase.Status, error)
	Close() error
}

type Dock struct {
	light    *esphome.Light
	charging *esphome.BinarySensor
	docked   *esphome.BinarySensor
	flash    *esphome.Switch

	id      string
	open    func(string) (base, error)
	ringing func() bool

	mu     sync.Mutex
	base   base
	closed bool

	// reached is whether the base last answered: the clock can be lifted
	// off it.
	reached atomic.Bool
	pad     chargebase.Pad

	// flashing and lit belong to Run.
	flashing, lit bool
}

var errClosed = errors.New("dock: closed")

var Get = sync.OnceValue(func() *Dock {
	return build(board.Current().ChargeBase, func(id string) (base, error) {
		return chargebase.Open(id)
	}, func() bool { return alarm.Get().Ringing() || timer.Get().Ringing() })
})

func build(id string, open func(string) (base, error), ringing func() bool) *Dock {
	d := &Dock{id: id, open: open, ringing: ringing}
	d.light = &esphome.Light{
		Base: esphome.Base{
			ObjectID: "night_light",
			Name:     "Night light",
			Icon:     "mdi:lightbulb-night",
		},
		SupportedColorModes: []esphome.ColorMode{esphome.ColorModeBrightness},
		OnCommand:           d.lightCommand,
	}
	d.charging = &esphome.BinarySensor{
		Base: esphome.Base{
			ObjectID: "charging",
			Name:     "Charging",
		},
		DeviceClass: "battery_charging",
	}
	d.docked = &esphome.BinarySensor{
		Base: esphome.Base{
			ObjectID: "docked",
			Name:     "Docked",
			Icon:     "mdi:power-plug",
		},
		DeviceClass: "plug",
	}
	d.flash = &esphome.Switch{
		Base: esphome.Base{
			ObjectID: "night_light_alarm_flash",
			Name:     "Flash night light for alarms",
			Icon:     "mdi:alarm-light",
			Category: esphome.CategoryConfig,
		},
		OnCommand: d.flashCommand,
	}
	return d
}

func (d *Dock) Name() string { return "dock" }

func (d *Dock) Entities() []esphome.Entity {
	return []esphome.Entity{d.light, d.charging, d.docked, d.flash}
}

func (d *Dock) Restore(cfg config.Config) {
	d.publishLight(cfg.Dock.Light)
	d.flash.Set(cfg.Dock.Flash)
}

// A missing base is not a failure: the clock may be off it.
func (d *Dock) Start(context.Context) error {
	if err := d.setLight(lightLevel(config.Get().Dock.Light)); err != nil {
		slog.Warn("the charging base is unreachable", "err", err)
		d.docked.Set(false)
		return nil
	}
	d.reached.Store(true)
	d.docked.Set(true)
	return nil
}

func (d *Dock) Run(ctx context.Context) error {
	tick := time.NewTicker(pollEvery)
	defer tick.Stop()
	blink := time.NewTicker(flashEvery)
	defer blink.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
			d.poll()
		case <-blink.C:
			d.blink()
		}
	}
}

// blink flashes the night light at full while an alarm or timer rings, and
// puts the saved light back once nothing does.
func (d *Dock) blink() {
	want := d.ringing() && config.Get().Dock.Flash && d.reached.Load()
	if !want && !d.flashing {
		return
	}
	if !want {
		d.flashing, d.lit = false, false
		if err := d.setLight(lightLevel(config.Get().Dock.Light)); err != nil {
			slog.Warn("restoring the night light after the alarm failed", "err", err)
		}
		return
	}
	if !d.flashing {
		slog.Info("flashing the night light for the alarm")
	}
	d.flashing, d.lit = true, !d.lit
	level := 0
	if d.lit {
		level = chargebase.MaxLevel
	}
	if err := d.with(func(b base) error { return b.Light(level) }); err != nil {
		slog.Debug("flashing the night light failed", "err", err)
	}
}

func (d *Dock) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.closed = true
	if d.base == nil {
		return nil
	}
	err := d.base.Close()
	d.base = nil
	return err
}

func (d *Dock) poll() {
	var st chargebase.Status
	err := d.with(func(b base) (err error) {
		st, err = b.Status()
		return err
	})
	if err != nil {
		if d.reached.Swap(false) {
			slog.Info("the charging base is gone", "err", err)
			d.charging.Set(false)
			d.docked.Set(false)
		}
		return
	}
	if !d.reached.Swap(true) {
		slog.Info("the charging base is back")
		d.docked.Set(true)
	}

	// A base replugged, or reset, comes back dark. While the light flashes
	// for an alarm, blink owns it.
	want := lightLevel(config.Get().Dock.Light)
	if !d.flashing && st.Light != want && st.Light != chargebase.Blinking {
		slog.Info("the night light is not as set, setting it again", "at", st.Light, "want", want)
		if err := d.setLight(want); err != nil {
			slog.Warn("restoring the night light failed", "err", err)
		}
	}

	if st.Pad != d.pad {
		slog.Info("charging pad", "state", st.Pad)
		d.pad = st.Pad
	}
	d.charging.Set(st.Pad.Charging())
}

func (d *Dock) lightCommand(s esphome.LightState) {
	saved := config.Get().Dock.Light
	next := saved
	next.On = s.On && s.Brightness > 0
	if next.On {
		next.Level = levelFor(s.Brightness)
	}

	if err := d.setLight(lightLevel(next)); err != nil {
		slog.Warn("setting the night light failed", "err", err)
		d.publishLight(saved)
		return
	}
	if err := config.Set().Dock().Light(next); err != nil {
		slog.Warn("saving the night light failed", "err", err)
	}
	d.publishLight(next)
}

func (d *Dock) flashCommand(on bool) {
	if err := config.Set().Dock().Flash(on); err != nil {
		slog.Warn("saving the alarm flash failed", "err", err)
		d.flash.Set(!on)
		return
	}
	d.flash.Set(on)
}

func (d *Dock) setLight(level int) error {
	if err := d.with(func(b base) error { return b.Light(level) }); err != nil {
		return err
	}
	slog.Info("night light", "level", level)
	return nil
}

// with runs f on the open base. A base that was unplugged and replugged
// leaves the old port dead, so a failure reopens it once.
func (d *Dock) with(f func(base) error) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed {
		return errClosed
	}
	if d.base != nil {
		err := f(d.base)
		if err == nil {
			return nil
		}
		slog.Debug("the charging base did not answer, reopening it", "err", err)
		_ = d.base.Close()
		d.base = nil
	}

	b, err := d.open(d.id)
	if err != nil {
		return err
	}
	d.base = b
	return f(b)
}

func (d *Dock) publishLight(s config.NightLight) {
	d.light.Set(esphome.LightState{
		On:         s.On,
		Brightness: float32(clampLevel(s.Level)) / config.NightLightLevelMax,
		ColorMode:  esphome.ColorModeBrightness,
	})
}

func lightLevel(s config.NightLight) int {
	if !s.On {
		return 0
	}
	return clampLevel(s.Level)
}

// Home Assistant's brightness comes back rounded to 1/255, so a level read
// back from what was published must land on itself.
func levelFor(brightness float32) int {
	return clampLevel(int(math.Round(float64(brightness) * config.NightLightLevelMax)))
}

func clampLevel(l int) int {
	return max(config.NightLightLevelMin, min(l, config.NightLightLevelMax))
}
