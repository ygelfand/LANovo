package actions

import (
	"sync"

	esphome "github.com/ygelfand/go-esphome-device"

	shared "github.com/ygelfand/libcountertop/pkg/actions"
	sharedha "github.com/ygelfand/libcountertop/pkg/homeassistant"
	"github.com/ygelfand/libcountertop/pkg/homeassistant/yttv"
	"github.com/ygelfand/libcountertop/pkg/media/stremio"
	"github.com/ygelfand/libcountertop/pkg/media/xtream"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"
	"github.com/ygelfand/libcountertop/pkg/settings/schema"
	"github.com/ygelfand/libcountertop/pkg/voice"

	"github.com/ygelfand/LANovo/internal/board"
	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/activity"
	"github.com/ygelfand/LANovo/internal/feature/alarm"
	"github.com/ygelfand/LANovo/internal/feature/broadcast"
	"github.com/ygelfand/LANovo/internal/feature/call"
	"github.com/ygelfand/LANovo/internal/feature/discovery"
	"github.com/ygelfand/LANovo/internal/feature/homeassistant"
	"github.com/ygelfand/LANovo/internal/feature/iptv"
	"github.com/ygelfand/LANovo/internal/feature/media"
	"github.com/ygelfand/LANovo/internal/feature/recipes"
	"github.com/ygelfand/LANovo/internal/feature/states"
	featurestremio "github.com/ygelfand/LANovo/internal/feature/stremio"
	"github.com/ygelfand/LANovo/internal/feature/tv"
)

func init() { component.Register(sharedcomponent.Network, Get) }

type Actions struct{ reg shared.Registry }

var get = sync.OnceValue(func() *Actions {
	a := &Actions{}
	a.reg.Add(call.Get().Action(discovery.Get().Peers, board.Current().CameraWidth > 0))
	a.reg.Add(broadcast.Get().Action())
	a.reg.Add(alarm.Get().VoiceAction())
	a.reg.Add(activity.Get().VoiceAction())
	a.reg.Add(tv.Get().VoiceAction(tvService(schema.TVYouTube), xtream.Ending, stremio.Ending))
	a.reg.Add(iptv.Get().VoiceAction(tvService(schema.TVIPTV), yttv.Ending, stremio.Ending))
	a.reg.Add(featurestremio.Get().VoiceAction(func() bool { return false }))
	a.reg.Add(recipes.Get().VoiceAction())
	for _, action := range call.Get().ControlActions() {
		a.reg.Add(action)
	}
	component.Subscribed.Listen(func(struct{}) { a.Declare() })
	homeassistant.Get().Linked.Listen(func(struct{}) { a.Declare() })
	states.Get().Follow(sharedha.VersionEntity, "").Reported.Listen(func(string) { a.Declare() })
	media.Card().Changed.Listen(func(struct{}) { a.Declare() })
	return a
})

func Get() *Actions { return get() }

func tvService(s schema.TVService) func() bool {
	return func() bool { return media.Card().TV() == s }
}

func (a *Actions) Names() []string { return a.reg.Names() }
func (a *Actions) Declare() {
	voiced := config.Get().Voice.Action
	component.Fire.Emit(
		sharedcomponent.Event{
			Name: shared.Event,
			Data: a.reg.Declaration(voiced, voice.ActionSwitch, homeassistant.Get().Speaks),
		},
	)
}

func (a *Actions) Name() string { return "actions" }

func (a *Actions) Actions() []*esphome.Action { return a.reg.Actions() }
