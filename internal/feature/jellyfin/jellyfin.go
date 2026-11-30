package jellyfin

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/audio/resample"
	"github.com/ygelfand/libcountertop/pkg/display/video"
	"github.com/ygelfand/libcountertop/pkg/media/jellyfin"
	"github.com/ygelfand/libcountertop/pkg/media/playback"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/LANovo/internal/board"
	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/playout"
	"github.com/ygelfand/LANovo/internal/feature/product"
	"github.com/ygelfand/LANovo/internal/hardware/display"
	"github.com/ygelfand/LANovo/internal/hardware/speaker"
)

var get = sync.OnceValue(func() *jellyfin.Service {
	return jellyfin.Build(product.Get(), config.JellyfinSection, jellyfin.PlayerOptions{
		Output: playout.New(),
		Target: func() playback.Target {
			return video.Target(display.Get(), board.Current().MaxFPS)
		},
		Decoder: jellyfin.Decoder{
			Width:  board.Current().DecodeWidth,
			Height: board.Current().DecodeHeight,
		},
		Resample: func(from int) func([]int16) []int16 {
			return resample.NewRational(from, speaker.Rate, speaker.Channels).Run
		},
	}, config.Get().Device.Name)
})

func Get() *jellyfin.Service { return get() }

type componentService struct{ *jellyfin.Service }

func (s componentService) Restore(c config.Config) { s.Service.Restore(c.Jellyfin) }

func init() {
	component.Register(
		sharedcomponent.Network,
		func() componentService { return componentService{Get()} },
	)
}
