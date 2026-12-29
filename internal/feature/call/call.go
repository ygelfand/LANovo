package call

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/display/callvideo"
	"github.com/ygelfand/libcountertop/pkg/display/callview"
	sharedcall "github.com/ygelfand/libcountertop/pkg/media/call"
	"github.com/ygelfand/libcountertop/pkg/media/call/ksintercom"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/discovery"
	"github.com/ygelfand/LANovo/internal/feature/homeassistant"
	"github.com/ygelfand/LANovo/internal/feature/livecam"
	"github.com/ygelfand/LANovo/internal/feature/media"
	"github.com/ygelfand/LANovo/internal/feature/message"
	"github.com/ygelfand/LANovo/internal/feature/privacy"
	"github.com/ygelfand/LANovo/internal/feature/shell"
	"github.com/ygelfand/LANovo/internal/feature/tones"
	"github.com/ygelfand/LANovo/internal/feature/web"
	"github.com/ygelfand/LANovo/internal/hardware/display"
)

type componentCall struct{ *sharedcall.Calls }

func (c *componentCall) Restore(v config.Config) { c.Calls.Restore(v.Call) }

var once sync.Once
var shared *sharedcall.Calls

var Kiosks = sync.OnceValue(func() *ksintercom.Intercom {
	return ksintercom.New(ksintercom.Options{
		Settings: config.CallSection,
		Self:     discovery.Get().Self,
	})
})

func Get() *sharedcall.Calls {
	once.Do(func() {
		shared = sharedcall.New(sharedcall.Dependencies{
			Settings: config.CallSection,
			Peers:    discovery.Get(),
			Port:     web.Port,
			Secure:   web.SecurePort,
			Client:   discovery.Client(),
			Privacy:  privacy.Get(),
			Media:    media.Get(),
			Sound:    device{},
			Tones:    tones.Get(),
			Stage:    callview.NewStage(shell.Get()),
			Video: callvideo.New(callvideo.Dependencies{
				Display: display.Get(),
				Camera:  callvideo.NewCamera(livecam.Get().Sessions(), livecam.Get().Profile()),
			}),
			Messages: message.Get(),
			Home:     homeassistant.Get(),
			Exchange: Kiosks(),
		})
		component.Settings.Add(shared.Controls())
	})
	return shared
}

func init() {
	component.Register(
		sharedcomponent.Network,
		func() *componentCall { return &componentCall{Get()} },
		sharedcomponent.Order(62),
	)
	web.HandlePeer("POST /call/offer", discovery.Home(Get().OfferHandler()))
	web.HandlePeer("POST /call/answer", discovery.Home(Get().AnswerHandler()))
	web.HandlePeer("POST /call/end", discovery.Home(Get().EndHandler()))
	// TODO: remove the plain-HTTP call routes once no device predates the secure port.
	web.Handle("POST /call/offer", discovery.Legacy(Get().OfferHandler()))
	web.Handle("POST /call/answer", discovery.Legacy(Get().AnswerHandler()))
	web.Handle("POST /call/end", discovery.Legacy(Get().EndHandler()))
}
