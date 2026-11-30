package twitch

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/audio/resample"
	"github.com/ygelfand/libcountertop/pkg/display/video"
	"github.com/ygelfand/libcountertop/pkg/media/playback"
	"github.com/ygelfand/libcountertop/pkg/media/twitch"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/LANovo/internal/board"
	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/playout"
	"github.com/ygelfand/LANovo/internal/feature/product"
	"github.com/ygelfand/LANovo/internal/hardware/display"
	"github.com/ygelfand/LANovo/internal/hardware/speaker"
)

var get = sync.OnceValue(func() *twitch.Service {
	return twitch.Build(product.Get(), config.TwitchSection, twitch.PlayerOptions{
		Output: playout.New(),
		Target: func() playback.Target {
			return video.Target(display.Get(), board.Current().MaxFPS)
		},
		Tallest: board.Current().DecodeHeight,
		Resample: func(from int) func([]int16) []int16 {
			return resample.NewRational(from, speaker.Rate, speaker.Channels).Run
		},
	})
})

func Get() *twitch.Service { return get() }

type componentService struct{ *twitch.Service }

func (s componentService) Restore(c config.Config) { s.Service.Restore(c.Twitch) }

func init() {
	component.Register(
		sharedcomponent.Network,
		func() componentService { return componentService{Get()} },
	)
}
