package timer

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/assistant/timer"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/alerts"
	"github.com/ygelfand/LANovo/internal/feature/homeassistant"
	"github.com/ygelfand/LANovo/internal/hardware/speaker"
	"github.com/ygelfand/LANovo/internal/layout"
)

func init() {
	component.Register(sharedcomponent.Device, Get, sharedcomponent.Order(31))
}

var get = sync.OnceValue(func() *timer.Timers {
	t := timer.New(timer.Options{
		Alarm: func() func() {
			sound := speaker.Sound()
			sound.Backgrounds().Duck(true)
			return func() { sound.Backgrounds().Duck(false) }
		},
		Chime:   alerts.Get().RingTimer,
		RingFor: alerts.Get().RingFor,
		Home:    homeassistant.Get(),
		Node:    func() string { return layout.Slug(config.Get().Device.Name) },
	})
	homeassistant.Get().Linked.Listen(func(struct{}) { t.Recover() })
	return t
})

func Get() *timer.Timers { return get() }
