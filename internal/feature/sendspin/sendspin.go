package sendspin

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/homeassistant/musicassistant"
	sharedplayer "github.com/ygelfand/libcountertop/pkg/media/sendspin"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/clock"
	"github.com/ygelfand/LANovo/internal/feature/media"
	"github.com/ygelfand/LANovo/internal/feature/product"
	"github.com/ygelfand/LANovo/internal/hardware/speaker"
)

type componentPlayer struct{ *sharedplayer.Player }

func (p *componentPlayer) Restore(c config.Config) { p.Player.Restore(c.Sendspin) }

var get = sync.OnceValue(func() *sharedplayer.Player {
	p := sharedplayer.New(sharedplayer.Dependencies{
		Output:      newOutput(),
		Arbitration: speaker.Sound().Backgrounds(),
		Device:      identity{},
		Settings:    config.SendspinSection,
		DeviceID:    component.DevicePlayback,
		Clock:       clock.Get(),
		Media:       media.Get(),
		Queue:       musicassistant.Build(product.Get(), ClientID, media.Get().Changed),
		Favorite:    musicassistant.BuildLikes(product.Get(), ClientID),
		Waveform:    musicassistant.BuildWaveforms(product.Get(), ClientID),
		Seeker:      musicassistant.BuildSeeker(product.Get(), ClientID),
	})
	component.Settings.Add(p.Settings())
	return p
})

func Get() *sharedplayer.Player { return get() }

func ClientID() string { return identity{}.Identity().ID }
func init() {
	component.Register(
		sharedcomponent.Device,
		func() *componentPlayer { return &componentPlayer{Get()} },
		sharedcomponent.Order(26),
	)
}
