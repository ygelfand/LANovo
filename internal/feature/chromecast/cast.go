package chromecast

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/ygelfand/LANovo/internal/feature/message"

	"github.com/ygelfand/libcountertop/pkg/audio/resample"
	"github.com/ygelfand/libcountertop/pkg/audio/timed"
	sharedvolume "github.com/ygelfand/libcountertop/pkg/audio/volume"
	"github.com/ygelfand/libcountertop/pkg/display/surface"
	"github.com/ygelfand/libcountertop/pkg/display/video"
	"github.com/ygelfand/libcountertop/pkg/media/cast"
	"github.com/ygelfand/libcountertop/pkg/media/cast/engine"
	"github.com/ygelfand/libcountertop/pkg/media/cast/protocols/webreceiver"
	"github.com/ygelfand/libcountertop/pkg/media/castreceiver"
	"github.com/ygelfand/libcountertop/pkg/media/castto"
	"github.com/ygelfand/libcountertop/pkg/media/playback"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"
	"github.com/ygelfand/libcountertop/pkg/runtime/control/castcmd"
	sharedclock "github.com/ygelfand/libcountertop/pkg/system/clock"

	"github.com/ygelfand/LANovo/internal/board"
	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/clock"
	"github.com/ygelfand/LANovo/internal/feature/dhcp"
	"github.com/ygelfand/LANovo/internal/feature/media"
	"github.com/ygelfand/LANovo/internal/feature/playout"
	"github.com/ygelfand/LANovo/internal/feature/volume"
	"github.com/ygelfand/LANovo/internal/feature/web"
	"github.com/ygelfand/LANovo/internal/hardware/display"
	"github.com/ygelfand/LANovo/internal/hardware/speaker"
	"github.com/ygelfand/LANovo/internal/layout"
	"github.com/ygelfand/LANovo/internal/ui"
)

func init() {
	component.Register(sharedcomponent.Device, Engine, sharedcomponent.Order(59))
	component.Register(sharedcomponent.Device, Get, sharedcomponent.Order(60))
	web.HandlePeerOpen(
		"GET /setup/*",
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) { Get().Setup().ServeHTTP(w, r) },
		),
	)
}

var Preferences = castreceiver.Preferences("lanovo", config.CastSection)

var get = sync.OnceValue(build)

func Get() *castreceiver.Receiver { return get() }

var tuning = sync.OnceValue(func() *engine.Tuning {
	t := engine.NewTuning(config.DiagSection)
	component.Settings.Add(t.Controls())
	return t
})

func Tuning() *engine.Tuning { return tuning() }

var host = sync.OnceValue(func() *engine.Host {
	return engine.NewHost(engine.HostOptions{
		Dir:         layout.CastEngineDir,
		State:       layout.CastEngineState,
		Args:        webreceiver.EngineArgs(),
		Nameservers: nameservers,
		Network:     func(ctx context.Context) bool { return dhcp.Get().Wait(ctx) },
		Screen: func() (int, int) {
			t := video.Target(display.Get(), board.Current().MaxFPS)
			return t.Width, t.Height
		},
		WatchZone: clock.Get().WatchZone,
		Tuning:    Tuning(),
		Driver:    engine.FindDriver(),
		Sound:     speaker.Get().Lane(config.StreamMedia),
		Rate:      speaker.Rate,
	})
})

func Engine() *engine.Host { return host() }

func helper() *surface.Client { return display.Get().Helper() }

var page castPage

type castPage struct {
	mu sync.Mutex
	r  *webreceiver.Receiver
}

func (p *castPage) keep(r *webreceiver.Receiver) {
	p.mu.Lock()
	p.r = r
	p.mu.Unlock()
}

func Page() castcmd.Page {
	page.mu.Lock()
	defer page.mu.Unlock()
	if page.r == nil {
		return nil
	}
	return page.r
}

func build() *castreceiver.Receiver {
	r := castreceiver.NewReceiver(castreceiver.ReceiverOptions{
		DeviceID: component.DevicePlayback,
		Settings: config.CastSection,
		Network:  func(ctx context.Context) bool { return dhcp.Get().Wait(ctx) },
		Server: castreceiver.Config{
			Name:            deviceName,
			Manufacturer:    layout.Manufacturer,
			Model:           board.Current().Model,
			Version:         layout.Version,
			Hardware:        hardware,
			Host:            layout.Slug,
			Logo:            ui.Logo().PNG,
			Address:         func() string { return config.Get().Network.Address },
			Timezone:        func() string { return config.Get().Time.Chosen },
			CredentialsPath: layout.CastCredentialsPath,
			BundlePath:      layout.CastBundlePath,
			AuthorityPath:   layout.CastAuthorityPath,
			AppDir:          layout.CastAppDir,
			Synced: func(do func()) func() {
				return clock.Get().Synced.Listen(func(sharedclock.Sync) { do() })
			},
			Volume: mediaVolume{},
			GroupOutput: timed.NewOutput("cast group", groupSink{speaker.Get()}, timed.Controls{
				Volume: sharedvolume.Muting(volume.Get(), config.StreamMedia),
				Media:  media.Get(),
			}),
			GroupTurns: speaker.Sound().Backgrounds(),
			GroupMedia: media.Get(),
			Video: func() playback.Target {
				t := video.Target(display.Get(), board.Current().MaxFPS)
				t.DecodeWidth, t.DecodeHeight = board.Current().DecodeWidth, board.Current().DecodeHeight
				return t
			},
			Output: func(ended func()) playback.Output {
				o := playout.New()
				o.SetEnded(ended)
				return o
			},
			Resample: func(from int) func([]int16) []int16 {
				return resample.NewRational(from, speaker.Rate, speaker.Channels).Run
			},
			Apps: []cast.Maker{
				webreceiver.Maker(webreceiver.Options{
					Engine: Engine(),
					Helper: helper,
					Built:  page.keep,
				}),
			},
			Preferences: Preferences,
			Notice: func(title, body string) {
				message.Get().Quiet(title, body, castreceiver.NoticeFor)
			},
		},
	})
	component.Settings.Add(r.Settings())
	return r
}

func nameservers() []string {
	if l := dhcp.Get().Lease(); l != nil {
		return l.Nameservers()
	}
	return nil
}

type groupSink struct{ p *speaker.Speaker }

func (s groupSink) Attach(r timed.Renderer)    { s.p.Attach(r) }
func (s groupSink) FrameAt(t time.Time) uint64 { return s.p.Engine().FrameAt(t) }

type mediaVolume struct{}

func (mediaVolume) Level() int { return volume.Get().Level(config.StreamMedia) }

func (mediaVolume) SetLevel(level int) { volume.Get().Set(config.StreamMedia, level) }

func (mediaVolume) Mute(on bool) { volume.Get().Mute(config.StreamMedia, on) }

func (mediaVolume) Muted() bool { return volume.Get().Muted(config.StreamMedia) }

func (mediaVolume) Listen(changed func(int)) func() {
	return volume.Get().Changed.Listen(func(c volume.Change) {
		if c.Stream == config.StreamMedia {
			changed(c.Level)
		}
	})
}

func deviceName() string {
	if name := config.Get().Device.Name; name != "" {
		return name
	}
	return layout.DefaultName
}

func hardware() string {
	raw, err := os.ReadFile(layout.MACPath)
	if err != nil {
		slog.Warn("the cast identity has no hardware address to come from", "err", err)
		return ""
	}
	return layout.MAC(string(raw))
}

var castID = sync.OnceValue(func() string {
	if mac := hardware(); mac != "" {
		return cast.IDFor(mac)
	}
	return ""
})

func ID() string { return castID() }

var caster = sync.OnceValue(func() *castto.Caster {
	return castto.New(castto.Options{
		Self:   ID,
		Media:  func() castto.Media { return media.Get() },
		Volume: sharedvolume.Muting(volume.Get(), config.StreamMedia),
	})
})

func Caster() *castto.Caster { return caster() }
