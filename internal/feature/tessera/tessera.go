package tessera

import (
	"path/filepath"
	"sync"

	"github.com/ygelfand/libcountertop/pkg/display/theme"
	"github.com/ygelfand/libcountertop/pkg/display/widgets"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"
	"github.com/ygelfand/libcountertop/pkg/settings/timezone"
	"github.com/ygelfand/libcountertop/pkg/tessera/firmwarerelay"
	"github.com/ygelfand/libcountertop/pkg/tessera/firmwareview"

	"github.com/ygelfand/LANovo/internal/board"
	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/homeassistant"
	"github.com/ygelfand/LANovo/internal/feature/homecontrol"
	"github.com/ygelfand/LANovo/internal/feature/shell"
	"github.com/ygelfand/LANovo/internal/feature/states"
	"github.com/ygelfand/LANovo/internal/hardware/display"
	"github.com/ygelfand/LANovo/internal/layout"
)

func init() {
	component.Register(sharedcomponent.Network, Firmware, sharedcomponent.Order(96))
}

var firmware = sync.OnceValue(func() *firmwareview.View {
	v := firmwareview.New(firmwareview.Options{
		Helper:   layout.TesseraHelper,
		Screen:   screens(),
		Panel:    display.Get().Size,
		Diagonal: board.Current().Diagonal,
		Language: func() string { return config.Get().Screen.Language },
		Grid: func() (int, int) {
			g := homecontrol.Get().Grid()
			return g.Columns, g.Rows
		},
		Theme:   func() theme.Theme { return widgets.Palette(config.Get().Screen) },
		Themed:  homecontrol.Get().Themed,
		Turn:    homecontrol.Get().Turn,
		Bottom:  homecontrol.Get().Bottom,
		Follow:  homecontrol.Get().Follow,
		Product: layout.Manufacturer,
		Board:   board.Current().Tessera.Board,
		Redraw:  shell.Get().Redraw,
	})
	home := homecontrol.Get()
	home.Redrawn.Listen(func(on bool) {
		v.Set(on)
		component.Reconnect.Emit(struct{}{})
	})
	display.Get().Attached.Listen(func(struct{}) { v.Set(home.Firmware()) })
	v.Set(home.Firmware())
	return v
})

func Firmware() *firmwareview.View { return firmware() }

func screens() func(upright bool) firmwareview.Screen {
	screen := func(word string, device uint32, port int) firmwareview.Screen {
		return firmwareview.Screen{
			Dir: filepath.Join(layout.TesseraFirmwareDir, word),
			Relay: firmwarerelay.New(firmwarerelay.Options{
				Word:    word,
				Device:  device,
				Port:    port,
				Node:    func() string { return layout.Slug(config.Get().Device.Name) },
				Zone:    func() string { return timezone.Spec(config.Get().Time) },
				Home:    homeassistant.Get(),
				States:  states.Get(),
				Changed: func() { component.Reconnect.Emit(struct{}{}) },
			}),
		}
	}
	if !board.Current().Motion {
		dashboard := screen("dashboard", component.DeviceDashboard, layout.TesseraPort)
		return func(bool) firmwareview.Screen { return dashboard }
	}
	wide := screen("landscape", component.DeviceLandscape, layout.TesseraPort)
	tall := screen("portrait", component.DevicePortrait, layout.TesseraPort+1)
	return func(upright bool) firmwareview.Screen {
		if upright {
			return tall
		}
		return wide
	}
}
