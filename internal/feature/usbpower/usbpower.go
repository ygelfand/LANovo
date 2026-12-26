package usbpower

import (
	"context"
	"log/slog"
	"sync"
	"time"

	esphome "github.com/ygelfand/go-esphome-device"

	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"
	"github.com/ygelfand/libcountertop/pkg/runtime/service"
	"github.com/ygelfand/libcountertop/pkg/say"
	setting "github.com/ygelfand/libcountertop/pkg/settings"
	"github.com/ygelfand/libcountertop/pkg/settings/storage"

	"github.com/ygelfand/LANovo/internal/board"
	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/hardware/usbport"
)

func init() {
	component.Register(sharedcomponent.Device, Get, sharedcomponent.Order(17),
		component.Needs(board.USBPower),
		sharedcomponent.Supervise(service.Restart(5*time.Second, time.Minute)))
}

const Group setting.Group = "USB"

func NewTable() *setting.Table[config.USB] {
	return setting.NewTable("usb", []setting.Group{Group}, []setting.Setting[config.USB]{
		setting.Flag(
			setting.Setting[config.USB]{
				Name:  "power",
				Group: Group,
				Icon:  "mdi:usb-port",
				Local: true,
			},
			func(c *config.USB) *bool { return &c.Power },
		),
	}, setting.Messages{Text: say.T, Missing: say.Missing})
}

type port interface {
	Computer() (bool, error)
	Power(on bool) error
	Watch(ctx context.Context, changed func()) error
}

type Power struct {
	port     port
	settings storage.Section[config.USB]
	controls *setting.Controls[config.USB]
	mu       sync.Mutex
}

var Get = sync.OnceValue(func() *Power {
	p := New(usbport.New(board.Current().USBPower), config.USBSection)
	component.Settings.Add(p.controls)
	return p
})

func New(port port, settings storage.Section[config.USB]) *Power {
	p := &Power{port: port, settings: settings}
	p.controls = &setting.Controls[config.USB]{
		Table: NewTable(),
		Read:  settings.Read,
		Save: func(s setting.Setting[config.USB], v string) error {
			err := setting.Store(settings, s, v)
			p.apply()
			return err
		},
	}
	return p
}

func (p *Power) Name() string               { return "usb power" }
func (p *Power) Entities() []esphome.Entity { return p.controls.Entities() }
func (p *Power) Restore(config.Config)      { p.controls.Publish() }
func (p *Power) On() bool                   { return p.settings.Read().Power }
func (p *Power) Set(on bool) error          { return p.controls.Change("power", setting.OnOff(on)) }

func (p *Power) Run(ctx context.Context) error {
	err := p.port.Watch(ctx, p.apply)
	if err != nil {
		p.switchTo(false)
	}
	return err
}

func (p *Power) apply() {
	computer, err := p.port.Computer()
	if err != nil {
		slog.Error("reading the usb port failed", "err", err)
	}
	p.switchTo(p.On() && !computer && err == nil)
}

func (p *Power) switchTo(on bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.port.Power(on); err != nil {
		slog.Error("switching usb power failed", "on", on, "err", err)
		return
	}
	slog.Info("usb power", "on", on, "wanted", p.On())
}
