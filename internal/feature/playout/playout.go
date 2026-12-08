package playout

import (
	"github.com/ygelfand/libcountertop/pkg/media/pcm"
	"github.com/ygelfand/libcountertop/pkg/media/playout"

	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/media"
	"github.com/ygelfand/LANovo/internal/hardware/speaker"
)

func New() *playout.Output {
	a := speaker.Sound().Backgrounds()
	return playout.New(
		playout.Options{
			Queue:    speaker.Get().Lane(config.StreamMedia),
			Rate:     speaker.Rate,
			Channels: speaker.Channels,
			Media:    func() playout.Media { return media.Get() },
			Took:     func(p pcm.Producer) { a.Took(p) },
			Gave:     func(p pcm.Producer) { a.Gave(p) },
			Paused:   a.Paused,
			Screen:   screen(),
		},
	)
}
