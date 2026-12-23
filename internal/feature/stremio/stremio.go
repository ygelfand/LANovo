package stremio

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/audio/resample"
	"github.com/ygelfand/libcountertop/pkg/display/video"
	"github.com/ygelfand/libcountertop/pkg/media/playback"
	"github.com/ygelfand/libcountertop/pkg/media/stremio"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/LANovo/internal/board"
	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/playout"
	"github.com/ygelfand/LANovo/internal/feature/product"
	"github.com/ygelfand/LANovo/internal/hardware/display"
	"github.com/ygelfand/LANovo/internal/hardware/speaker"
)

var get = sync.OnceValue(func() *stremio.Service {
	return stremio.Build(product.Get(), config.StremioSection, stremio.PlayerOptions{
		Output: playout.New(),
		Target: func() playback.Target {
			return video.Target(display.Get(), board.Current().MaxFPS)
		},
		Resample: func(from int) func([]int16) []int16 {
			return resample.NewRational(from, speaker.Rate, speaker.Channels).Run
		},
	}, stremio.Limits{Tallest: board.Current().DecodeHeight})
})

func Get() *stremio.Service { return get() }

type componentService struct{ *stremio.Service }

func (s componentService) Restore(c config.Config) { s.Service.Restore(c.Stremio) }

func init() {
	component.Register(
		sharedcomponent.Network,
		func() componentService { return componentService{Get()} },
	)
}
