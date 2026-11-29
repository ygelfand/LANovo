package chromecast

import (
	"context"
	"sync"

	"github.com/ygelfand/libcountertop/pkg/audio/resample"
	"github.com/ygelfand/libcountertop/pkg/display/video"
	"github.com/ygelfand/libcountertop/pkg/media/cast/protocols/youtube/unplugged"
	"github.com/ygelfand/libcountertop/pkg/media/dialreceiver"
	"github.com/ygelfand/libcountertop/pkg/media/playback"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/LANovo/internal/board"
	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/dhcp"
	"github.com/ygelfand/LANovo/internal/feature/playout"
	"github.com/ygelfand/LANovo/internal/hardware/display"
	"github.com/ygelfand/LANovo/internal/hardware/speaker"
	"github.com/ygelfand/LANovo/internal/layout"
)

func init() {
	component.Register(sharedcomponent.Device, Dial, sharedcomponent.Order(62))
}

var dialGet = sync.OnceValue(func() *dialreceiver.Receiver {
	r := dialreceiver.New(dialreceiver.Options{
		Settings:     config.DialSection,
		Cast:         config.CastSection,
		DeviceID:     component.DevicePlayback,
		Network:      func(ctx context.Context) bool { return dhcp.Get().Wait(ctx) },
		Prefix:       "lanovo",
		Name:         deviceName,
		Manufacturer: layout.Manufacturer,
		Model:        board.Current().Model,
		Volume:       mediaVolume{},
		Video: func() playback.Target {
			return video.Target(display.Get(), board.Current().MaxFPS)
		},
		Output: func(ended func()) playback.Output {
			o := playout.New()
			o.SetEnded(ended)
			return o
		},
		Resample: func(from int) func([]int16) []int16 {
			return resample.NewRational(from, speaker.Rate, speaker.Channels).Run
		},
		TV: unplugged.TV(helper),
	})
	component.Settings.Add(r.Settings())
	return r
})

func Dial() *dialreceiver.Receiver { return dialGet() }
