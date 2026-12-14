package frontend

import (
	"context"
	"image"
	"net/http"
	"sync"

	sharedtimer "github.com/ygelfand/libcountertop/pkg/assistant/timer"
	"github.com/ygelfand/libcountertop/pkg/display/desktop"
	"github.com/ygelfand/libcountertop/pkg/homeassistant/people"
	"github.com/ygelfand/libcountertop/pkg/input/textentry"
	"github.com/ygelfand/libcountertop/pkg/input/touch"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"
	"github.com/ygelfand/libcountertop/pkg/runtime/control/screencmd"
	"github.com/ygelfand/libcountertop/pkg/runtime/webapi"
	"github.com/ygelfand/libcountertop/pkg/runtime/webui"

	"github.com/ygelfand/LANovo/internal/board"
	"github.com/ygelfand/LANovo/internal/brand"
	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/alarm"
	"github.com/ygelfand/LANovo/internal/feature/alerts"
	"github.com/ygelfand/LANovo/internal/feature/api"
	"github.com/ygelfand/LANovo/internal/feature/apps"
	"github.com/ygelfand/LANovo/internal/feature/broadcast"
	"github.com/ygelfand/LANovo/internal/feature/call"
	"github.com/ygelfand/LANovo/internal/feature/dashboards"
	"github.com/ygelfand/LANovo/internal/feature/dhcp"
	"github.com/ygelfand/LANovo/internal/feature/discovery"
	"github.com/ygelfand/LANovo/internal/feature/feedback"
	"github.com/ygelfand/LANovo/internal/feature/firmware"
	"github.com/ygelfand/LANovo/internal/feature/homeassistant"
	"github.com/ygelfand/LANovo/internal/feature/network"
	"github.com/ygelfand/LANovo/internal/feature/timer"
	"github.com/ygelfand/LANovo/internal/feature/voicematch"
	"github.com/ygelfand/LANovo/internal/feature/web"
	"github.com/ygelfand/LANovo/internal/hardware/display"
	hwtouch "github.com/ygelfand/LANovo/internal/hardware/touch"
	"github.com/ygelfand/LANovo/internal/layout"
	"github.com/ygelfand/LANovo/internal/update"
)

type componentFrontend struct{ *webapi.API }

func (c componentFrontend) Restore(cfg config.Config) { c.API.Restore(cfg.Frontend) }

var get = sync.OnceValue(func() *webapi.API {
	input := &textentry.Controller{}
	a := webapi.New(webapi.Options{
		Settings: config.FrontendSection,
		Registry: &component.Settings,
		States:   api.Get(),
		Device:   device,
		DeviceID: component.DeviceFrontend,
		Logo:     webapi.Logo{Light: brand.LogoLight, Dark: brand.LogoDark},
		Pages: map[string]http.Handler{
			"alarms":    alarm.Get().Handler(alerts.Get().Tones),
			"timers":    sharedtimer.Handler(timer.Get()),
			"call":      call.Get().Handler(discovery.Get().Peers),
			"broadcast": broadcast.Get().WebHandler(),
			"voices":    voicematch.Get().Handler(householdPeople),
			"desktop": desktop.New(
				display.Get(),
				func(c touch.Contact) { hwtouch.Get().Feed(c) },
				input,
			),
		},
		LogTag: layout.LogTag,
		Screen: func() (image.Image, error) { return screencmd.Composed(display.Get()) },
		Input:  input,
		Fired:  &component.Fire,
		Address: func() string {
			if lease := dhcp.Get().Lease(); lease != nil {
				return lease.Address.IP.String()
			}
			return ""
		},
		Wifi:     network.Get().Wifi(),
		Firmware: firmware.Get(),
		Sounds: map[string]webapi.Sounds{
			"feedback": feedback.Get(),
			"alerts":   alerts.Get(),
		},
		Tones:     alerts.Get(),
		AppGroups: apps.Get(),
		Restart:   restarter{},
	})
	component.Settings.Add(a.Controls())
	return a
})

func Get() *webapi.API { return get() }

var handler = sync.OnceValue(func() http.Handler { return Get().Handler() })

func init() {
	component.Register(
		sharedcomponent.Network,
		func() componentFrontend { return componentFrontend{Get()} },
	)
	web.Get().HandlePublic(
		webapi.Prefix+"/*",
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handler().ServeHTTP(w, r)
		}),
	)
	web.Get().PublicRoot(webui.Handler())
}

func householdPeople(ctx context.Context) ([]people.Person, error) {
	return people.List(ctx, homeassistant.Get())
}

func device() webapi.Device {
	b := board.Current()
	return webapi.Device{
		ID:      discovery.ID(),
		Name:    config.Get().Device.Name,
		Model:   b.Model,
		Board:   b.Name,
		Version: layout.Version,
	}
}

// restarter restarts LANovo, which custom dashboards wait on to show their changes.
type restarter struct{}

func (restarter) Needed() bool       { return dashboards.Get().Stale() }
func (restarter) Restart(why string) { update.Restart(why) }
