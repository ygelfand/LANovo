package gui

import (
	"sync"
	"time"

	"github.com/ygelfand/LANovo/internal/hardware/gpu"

	gogui "github.com/go-gui-org/go-gui/gui"
	sharedalarm "github.com/ygelfand/libcountertop/pkg/assistant/alarm"
	sharedvolume "github.com/ygelfand/libcountertop/pkg/audio/volume"
	"github.com/ygelfand/libcountertop/pkg/display/agenda"
	"github.com/ygelfand/libcountertop/pkg/display/airplayview"
	"github.com/ygelfand/libcountertop/pkg/display/alarms"
	"github.com/ygelfand/libcountertop/pkg/display/browserapp"
	"github.com/ygelfand/libcountertop/pkg/display/callview"
	"github.com/ygelfand/libcountertop/pkg/display/cameraview"
	"github.com/ygelfand/libcountertop/pkg/display/dawnview"
	"github.com/ygelfand/libcountertop/pkg/display/doorbellview"
	"github.com/ygelfand/libcountertop/pkg/display/forecastview"
	"github.com/ygelfand/libcountertop/pkg/display/geometry"
	"github.com/ygelfand/libcountertop/pkg/display/homealarmview"
	"github.com/ygelfand/libcountertop/pkg/display/iptvapp"
	"github.com/ygelfand/libcountertop/pkg/display/jellyfinapp"
	"github.com/ygelfand/libcountertop/pkg/display/mirror"
	"github.com/ygelfand/libcountertop/pkg/display/musicapp"
	"github.com/ygelfand/libcountertop/pkg/display/photosview"
	"github.com/ygelfand/libcountertop/pkg/display/plexapp"
	"github.com/ygelfand/libcountertop/pkg/display/radarview"
	"github.com/ygelfand/libcountertop/pkg/display/recipes"
	"github.com/ygelfand/libcountertop/pkg/display/screens"
	sharedsettings "github.com/ygelfand/libcountertop/pkg/display/settings"
	"github.com/ygelfand/libcountertop/pkg/display/shell"
	"github.com/ygelfand/libcountertop/pkg/display/shopping"
	"github.com/ygelfand/libcountertop/pkg/display/stremioapp"
	"github.com/ygelfand/libcountertop/pkg/display/syncview"
	"github.com/ygelfand/libcountertop/pkg/display/thermostatview"
	"github.com/ygelfand/libcountertop/pkg/display/timerapp"
	"github.com/ygelfand/libcountertop/pkg/display/tuner"
	"github.com/ygelfand/libcountertop/pkg/display/tvapp"
	"github.com/ygelfand/libcountertop/pkg/display/twitchapp"
	"github.com/ygelfand/libcountertop/pkg/display/widgets"
	"github.com/ygelfand/libcountertop/pkg/fetch"
	"github.com/ygelfand/libcountertop/pkg/homeassistant/musicassistant"
	"github.com/ygelfand/libcountertop/pkg/media/lyrics"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"
	"github.com/ygelfand/libcountertop/pkg/runtime/service"
	"github.com/ygelfand/libcountertop/pkg/say"
	"github.com/ygelfand/libcountertop/pkg/settings/schema"

	"github.com/ygelfand/LANovo/internal/board"
	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/a2dp"
	"github.com/ygelfand/LANovo/internal/feature/airplay"
	"github.com/ygelfand/LANovo/internal/feature/alarm"
	"github.com/ygelfand/LANovo/internal/feature/alerts"
	"github.com/ygelfand/LANovo/internal/feature/apps"
	"github.com/ygelfand/LANovo/internal/feature/assistant"
	"github.com/ygelfand/LANovo/internal/feature/broadcast"
	featurebrowser "github.com/ygelfand/LANovo/internal/feature/browser"
	"github.com/ygelfand/LANovo/internal/feature/calendar"
	"github.com/ygelfand/LANovo/internal/feature/call"
	"github.com/ygelfand/LANovo/internal/feature/cameras"
	"github.com/ygelfand/LANovo/internal/feature/chromecast"
	"github.com/ygelfand/LANovo/internal/feature/commands"
	"github.com/ygelfand/LANovo/internal/feature/configsync"
	"github.com/ygelfand/LANovo/internal/feature/dashboard"
	"github.com/ygelfand/LANovo/internal/feature/dashboards"
	"github.com/ygelfand/LANovo/internal/feature/discovery"
	"github.com/ygelfand/LANovo/internal/feature/doorbell"
	"github.com/ygelfand/LANovo/internal/feature/drawer"
	"github.com/ygelfand/LANovo/internal/feature/firmware"
	"github.com/ygelfand/LANovo/internal/feature/frontend"
	"github.com/ygelfand/LANovo/internal/feature/homealarm"
	"github.com/ygelfand/LANovo/internal/feature/homeassistant"
	"github.com/ygelfand/LANovo/internal/feature/homecontrol"
	"github.com/ygelfand/LANovo/internal/feature/idle"
	featureiptv "github.com/ygelfand/LANovo/internal/feature/iptv"
	featurejellyfin "github.com/ygelfand/LANovo/internal/feature/jellyfin"
	"github.com/ygelfand/LANovo/internal/feature/lock"
	"github.com/ygelfand/LANovo/internal/feature/lovelace"
	"github.com/ygelfand/LANovo/internal/feature/media"
	"github.com/ygelfand/LANovo/internal/feature/message"
	"github.com/ygelfand/LANovo/internal/feature/nws"
	"github.com/ygelfand/LANovo/internal/feature/photos"
	featureplex "github.com/ygelfand/LANovo/internal/feature/plex"
	"github.com/ygelfand/LANovo/internal/feature/poster"
	"github.com/ygelfand/LANovo/internal/feature/privacy"
	"github.com/ygelfand/LANovo/internal/feature/product"
	"github.com/ygelfand/LANovo/internal/feature/radar"
	"github.com/ygelfand/LANovo/internal/feature/radio"
	featurerecipes "github.com/ygelfand/LANovo/internal/feature/recipes"
	"github.com/ygelfand/LANovo/internal/feature/screen"
	"github.com/ygelfand/LANovo/internal/feature/sendspin"
	"github.com/ygelfand/LANovo/internal/feature/sensors"
	"github.com/ygelfand/LANovo/internal/feature/settings"
	featureshell "github.com/ygelfand/LANovo/internal/feature/shell"
	featurestremio "github.com/ygelfand/LANovo/internal/feature/stremio"
	"github.com/ygelfand/LANovo/internal/feature/tessera"
	"github.com/ygelfand/LANovo/internal/feature/thermostat"
	"github.com/ygelfand/LANovo/internal/feature/timer"
	"github.com/ygelfand/LANovo/internal/feature/todo"
	featuretv "github.com/ygelfand/LANovo/internal/feature/tv"
	featuretwitch "github.com/ygelfand/LANovo/internal/feature/twitch"
	"github.com/ygelfand/LANovo/internal/feature/visuals"
	"github.com/ygelfand/LANovo/internal/feature/voicematch"
	"github.com/ygelfand/LANovo/internal/feature/voicematch/panel"
	"github.com/ygelfand/LANovo/internal/feature/volume"
	"github.com/ygelfand/LANovo/internal/feature/weather"
	"github.com/ygelfand/LANovo/internal/feature/web"
	"github.com/ygelfand/LANovo/internal/hardware/display"
	hwtouch "github.com/ygelfand/LANovo/internal/hardware/touch"
	wakelib "github.com/ygelfand/LANovo/internal/lib/wake"
	lanovoui "github.com/ygelfand/LANovo/internal/ui"
	"github.com/ygelfand/LANovo/internal/ui/theme"
)

func init() {
	component.Register(sharedcomponent.Device, Get, sharedcomponent.Order(36),
		sharedcomponent.Supervise(service.Restart(time.Second, time.Minute)))
}

var Get = sync.OnceValue(func() *screens.App {
	look := widgets.NewUI(config.ScreenSection)
	calls := callview.New(callview.Options{
		UI:     look,
		Shell:  featureshell.Get(),
		Calls:  call.Get(),
		Peers:  call.Get(),
		Voice:  sharedvolume.For(volume.Get(), config.StreamVoice),
		Camera: board.Current().HasCamera(),
		Muted:  privacy.Get().MicMuted,

		Broadcast: broadcast.Get(),
	})
	apps.Get().Add(calls.App())
	apps.Get().Add(cameras.Get().App())
	apps.Get().Add(doorbell.View().App())
	photosApp := photosview.New(photosview.Options{
		Shell:    featureshell.Get(),
		Photos:   photos.Get(),
		Settings: config.PhotosSection,
		Palette:  look.Palette,
		Page:     func() shell.View { return settings.Visuals().Photos() },
		GPU:      gpu.Get(),
		Display:  display.Get(),
	})
	apps.Get().Add(photosApp.App())
	alarmPanel := homealarm.NewView(look)
	apps.Get().Add(alarmPanel.App())
	climate := thermostat.NewView(look)
	apps.Get().Add(climate.App())
	for _, a := range homecontrol.Get().Apps() {
		apps.Get().Add(a)
	}
	var mirrors []func(shell.View) *screens.Screen
	if board.Current().CameraWidth > 0 {
		m := mirror.New(
			mirror.Options{UI: look, Shell: featureshell.Get(), Camera: settings.Preview()},
		)
		apps.Get().Add(m.App())
		commands.Get().Listen(m.Command())
		mirrors = append(mirrors, m.Screen)
	}
	syncs := syncview.New(syncview.Options{
		UI:    look,
		Shell: featureshell.Get(),
		Sync:  configsync.Get(),
		Peers: discovery.Get(),
		Logo:  sharedsettings.Themed(lanovoui.Logo().Light, lanovoui.Logo().Dark),
	})
	codes := airplayview.New(airplayview.Options{UI: look, Shell: featureshell.Get()})
	airplay.Get().ShowCodes(codes.Show)
	var app *screens.App
	shop := shopping.New(shopping.Options{
		UI:       look,
		Shell:    featureshell.Get(),
		Todo:     todo.Get().Todo,
		Gate:     func(w *gogui.Window) gogui.View { return app.Gate(w) },
		Settings: func() *shell.Page { return app.TodoLists() },
	})
	apps.Get().Add(shop.App())
	diary := agenda.New(agenda.Options{
		UI:       look,
		Shell:    featureshell.Get(),
		Calendar: calendar.Get().Calendar,
		Forecast: weather.Get(),
		Gate:     func(w *gogui.Window) gogui.View { return app.Gate(w) },
		TwentyFour: func() bool {
			return config.Get().Screen.Hours == schema.TwentyFourHour
		},
		Settings: func() *shell.Page { return app.CalendarPage() },
	})
	apps.Get().Add(diary.App())
	dial := tuner.New(tuner.Options{
		UI:     look,
		Shell:  featureshell.Get(),
		Radio:  radio.Get(),
		Player: media.Get(),
		Gate:   func(w *gogui.Window) gogui.View { return app.Gate(w) },
		Redraw: func() { featureshell.Get().Redraw() },
	})
	apps.Get().Add(dial.App())
	music := musicapp.New(musicapp.Options{
		UI:     look,
		Shell:  featureshell.Get(),
		Music:  musicassistant.BuildMusic(product.Get(), sendspin.ClientID),
		Peers:  discovery.Get(),
		Logo:   sharedsettings.Themed(lanovoui.Logo().Light, lanovoui.Logo().Dark),
		Site:   homeassistant.Site().URL,
		Client: fetch.Client(musicapp.FetchTime),
		Gate:   func(w *gogui.Window) gogui.View { return app.Gate(w) },
		Redraw: func() { featureshell.Get().Redraw() },
		Player: media.Card(),
	})
	apps.Get().Add(music.App())
	tv := tvapp.New(tvapp.Options{
		UI:      look,
		Shell:   featureshell.Get(),
		Guide:   featuretv.Get(),
		Player:  media.Get(),
		Loud:    func() { volume.Get().Show(config.StreamMedia) },
		Client:  fetch.Client(musicapp.FetchTime),
		Gate:    func(w *gogui.Window) gogui.View { return app.Gate(w) },
		Clock24: func() bool { return config.Get().Screen.Hours == schema.TwentyFourHour },
		Redraw:  func() { featureshell.Get().Redraw() },
	})
	apps.Get().Add(tv.App())
	kitchen := recipes.New(recipes.Options{
		UI:      look,
		Shell:   featureshell.Get(),
		Kitchen: featurerecipes.Get(),
		Voice:   commands.Get(),
		Redraw:  func() { featureshell.Get().Redraw() },
	})
	apps.Get().Add(kitchen.App())
	movies := plexapp.New(plexapp.Options{
		UI:     look,
		Shell:  featureshell.Get(),
		Plex:   featureplex.Get(),
		Redraw: func() { featureshell.Get().Redraw() },
	})
	apps.Get().Add(movies.App())
	jellyfinApp := jellyfinapp.New(jellyfinapp.Options{
		UI:       look,
		Shell:    featureshell.Get(),
		Jellyfin: featurejellyfin.Get(),
		Redraw:   func() { featureshell.Get().Redraw() },
	})
	apps.Get().Add(jellyfinApp.App())
	twitchApp := twitchapp.New(twitchapp.Options{
		UI:     look,
		Shell:  featureshell.Get(),
		Twitch: featuretwitch.Get(),
		Redraw: func() { featureshell.Get().Redraw() },
	})
	apps.Get().Add(twitchApp.App())
	iptvApp := iptvapp.New(iptvapp.Options{
		UI:      look,
		Shell:   featureshell.Get(),
		IPTV:    featureiptv.Get(),
		Clock24: func() bool { return config.Get().Screen.Hours == schema.TwentyFourHour },
		Redraw:  func() { featureshell.Get().Redraw() },
	})
	apps.Get().Add(iptvApp.App())
	stremioApp := stremioapp.New(stremioapp.Options{
		UI:      look,
		Shell:   featureshell.Get(),
		Stremio: featurestremio.Get(),
		Redraw:  func() { featureshell.Get().Redraw() },
	})
	apps.Get().Add(stremioApp.App())
	browser := browserapp.New(browserapp.Options{
		UI:      look,
		Shell:   featureshell.Get(),
		Browser: featurebrowser.Get(),
		Apps:    apps.Get().Apps,
		Redraw:  func() { featureshell.Get().Redraw() },
	})
	apps.Get().Add(browser.App())
	yt := youTube(look)
	apps.Get().Add(yt.App())
	sky := radarview.New(radarview.Options{
		UI:       look,
		Shell:    featureshell.Get(),
		Radar:    radar.Get(),
		Settings: config.WeatherSection,
		Clock24: func() bool {
			return config.Get().Screen.Hours == schema.TwentyFourHour
		},
		Again: func(w *gogui.Window, after time.Duration) { app.Again(w, after) },
		Gate:  func(w *gogui.Window) gogui.View { return app.Gate(w) },
	})
	apps.Get().Add(sky.App())
	commands.Get().Listen(sky.Command())
	outlook := forecastview.New(forecastview.Options{
		UI:          look,
		Shell:       featureshell.Get(),
		GPU:         gpu.Get(),
		Orientation: func() geometry.Orientation { return display.Get().Orientation() },
		Weather:     weather.Get(),
		Home:        homeassistant.Get().Home,
		Visual:      config.VisualSection,
		Clock24: func() bool {
			return config.Get().Screen.Hours == schema.TwentyFourHour
		},
		Again:    func(w *gogui.Window, after time.Duration) { app.Again(w, after) },
		Gate:     func(w *gogui.Window) gogui.View { return app.Gate(w) },
		Settings: func() shell.View { return settings.WeatherPage() },
	})
	apps.Get().Add(outlook.App())
	wake := alarms.New(alarms.Options{
		Shell:  featureshell.Get(),
		Alarms: alarm.Get(),
		Tones:  alerts.Get().Tones,
		UI:     look,
	})
	apps.Get().Add(wake.App())
	timers := timerapp.New(
		timerapp.Options{UI: look, Shell: featureshell.Get(), Timers: timer.Get()},
	)
	apps.Get().Add(timers.App())
	light := dawnview.NewLight(
		featureshell.Get(),
		alarm.Get(),
		visuals.Show(dawnview.NewSource(dawnview.Options{
			Alarms:  alarm.Get(),
			Look:    func() schema.WakeLook { return alerts.Get().Current().Wake },
			Clock24: func() bool { return config.Get().Screen.Hours == schema.TwentyFourHour },
		})),
		idle.Get(),
	)
	alarm.Get().Dawning.Listen(func(sharedalarm.Dawn) { light.Check() })
	alarm.Get().Changed.Listen(func(struct{}) {
		if alarm.Get().Ringing() {
			idle.Get().Wake()
		}
		light.Check()
		featureshell.Get().Redraw()
	})
	sensors.Get().Rising(func() (float64, bool) {
		if d := alarm.Get().Dawn(); d.Rising() {
			return d.Share(time.Now()), true
		}
		return 1, dawnview.Showing(alarm.Get())
	})
	panel.Follow()
	app = screens.New(screens.Options{
		Name:       "lanovo",
		UISize:     board.Current().UISize,
		DeviceName: func() string { return config.Get().Device.Name },
		Settings: func() screens.Settings {
			c := config.Get()
			return screens.Settings{
				Screen:  c.Screen,
				Clock:   c.Clock,
				Idle:    c.Idle,
				Weather: c.Weather,
				Media:   c.Media,
			}
		},
		UI:           look,
		Weather:      config.WeatherSection,
		Media:        config.MediaSection,
		Brand:        theme.Brand,
		Logo:         lanovoui.Logo().Light,
		Night:        lanovoui.Logo().Dark,
		Offering:     web.Get().Offering,
		Input:        frontend.Get().Input(),
		KeyboardPair: frontend.Get().KeyboardPair,

		Display:   display.Get(),
		GPU:       gpu.Get(),
		Touch:     hwtouch.Get(),
		Turned:    &sensors.Get().Turned,
		Shell:     featureshell.Get(),
		Screen:    screen.Get().Screen,
		Messages:  message.Get(),
		Assistant: assistant.Get(),
		Stage:     assistant.Stage(),
		Badge:     panel.People().Badge,
		Timers:    timer.Get(),
		Poster:    poster.Get(),
		Drawer:    drawer.Get(),
		Tabs:      dashboard.Tabs(),
		Boards: map[string]screens.Board{
			cameraview.TabKind:     {Glyph: cameras.Get().Glyph, Draw: cameras.Get().Board},
			doorbellview.TabKind:   {Glyph: doorbell.View().Glyph, Draw: doorbell.View().Board},
			homealarmview.TabKind:  {Glyph: alarmPanel.Glyph, Draw: alarmPanel.Board},
			thermostatview.TabKind: {Glyph: climate.Glyph, Draw: climate.Board},
		},
		Home:      homecontrol.Get(),
		HomeHA:    homeassistant.Get(),
		Adopted:   func() bool { return config.Get().API.Adopted },
		Saver:     idle.Get(),
		Visuals:   settings.Visuals(),
		Firmware:  tessera.Firmware(),
		Lovelace:  lovelace.Get(),
		Forecast:  weather.Get(),
		Warnings:  nws.Get(),
		Alarms:    alarm.Get(),
		OpenRadar: sky.Open,

		OpenForecast: outlook.Open,

		WeatherPage:    func() shell.View { return settings.WeatherPage() },
		Todo:           todo.Get().Todo,
		Calendar:       calendar.Get().Calendar,
		CamerasPage:    func() shell.View { return cameras.Get().Page() },
		DoorbellPage:   func() shell.View { return doorbell.View().Page() },
		HomeAlarmPage:  func() shell.View { return alarmPanel.Page() },
		ThermostatPage: func() shell.View { return climate.Page() },
		YouTubeTVPage:  func() shell.View { return tv.Page() },
		Player:         media.Get(),
		PlayerPage:     media.Page,
		Music:          music.OpenHere,
		BluetoothSources: func() shell.View {
			return sharedsettings.BluetoothSourcesPage(a2dp.Get(), featureshell.Get())
		},
		Caster:   chromecast.Caster(),
		Channels: iptvApp,
		Lyrics:   lyrics.Build(product.Get()),
		Volume:   volume.Get(),
		Streams:  config.Streams(),

		Upgrade: func() widgets.Upgrade {
			if up := firmware.Get().Upgrade(); up.Active() {
				return widgets.Upgrade{Active: true, At: up.At, Version: up.Version}
			}
			if in := chromecast.Engine().Installation(); in.Active {
				return widgets.Upgrade{Active: true, At: in.At, Label: say.T("upgrade.engine")}
			}
			p := wakelib.Lib().Preparation()
			return widgets.Upgrade{Active: p.Active(), At: p.At, Label: p.Phrase}
		},
		Upgrading: screens.All(
			screens.On(&firmware.Get().Upgrading),
			screens.On(&chromecast.Engine().Installing),
			screens.On(&wakelib.Lib().Preparing),
		),
		Marks: func() screens.Marks {
			m := privacy.Get().Current()
			return screens.Marks{Mic: m.MicMuted, Camera: m.CameraBlocked}
		},
		Redraws: []screens.Watch{
			screens.On(&firmware.Get().Offered),
			screens.On(&firmware.Get().Listed),
			screens.On(&privacy.Get().Changed),
			screens.On(&web.Get().Offered),
			screens.On(&voicematch.Get().Changed),
		},

		VideoLayers: []func(w *gogui.Window, vw, vh int, shown bool) gogui.View{
			twitchApp.VideoLayer,
		},
		Views: append([]func(shell.View) *screens.Screen{
			calls.Screen,
			syncs.Screen,
			codes.Screen,
			panel.Get().Screen,
			lock.Get().Gate().Views(look),
			shop.Screen,
			diary.Screen,
			dial.Screen,
			music.Screen,
			tv.Screen,
			kitchen.Screen,
			movies.Screen,
			jellyfinApp.Screen,
			twitchApp.Screen,
			iptvApp.Screen,
			stremioApp.Screen,
			browser.Screen,
			yt.Screen,
			sky.Screen,
			outlook.Screen,
			cameras.Get().Screen,
			doorbell.View().Screen,
			photosApp.Screen,
			alarmPanel.Screen,
			timers.Screen,
			wake.Screen,
			climate.Screen,
			dashboards.Get().Screens(look),
			apps.Get().Screens(look),
		}, mirrors...),
	})
	apps.Get().Add(app.CastApp())
	return app
})
