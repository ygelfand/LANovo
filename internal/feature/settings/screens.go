package settings

import (
	gogui "github.com/go-gui-org/go-gui/gui"

	sharedvolume "github.com/ygelfand/libcountertop/pkg/audio/volume"
	"github.com/ygelfand/libcountertop/pkg/display/browserapp"
	"github.com/ygelfand/libcountertop/pkg/display/iptvapp"
	"github.com/ygelfand/libcountertop/pkg/display/jellyfinapp"
	"github.com/ygelfand/libcountertop/pkg/display/plexapp"
	sharedrecipes "github.com/ygelfand/libcountertop/pkg/display/recipes"
	sharedsettings "github.com/ygelfand/libcountertop/pkg/display/settings"
	sharedshell "github.com/ygelfand/libcountertop/pkg/display/shell"
	"github.com/ygelfand/libcountertop/pkg/display/stremioapp"
	"github.com/ygelfand/libcountertop/pkg/display/twitchapp"
	"github.com/ygelfand/libcountertop/pkg/say"

	"github.com/ygelfand/LANovo/internal/board"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/a2dp"
	"github.com/ygelfand/LANovo/internal/feature/airplay"
	"github.com/ygelfand/LANovo/internal/feature/bluetooth"
	"github.com/ygelfand/LANovo/internal/feature/browser"
	"github.com/ygelfand/LANovo/internal/feature/certs"
	"github.com/ygelfand/LANovo/internal/feature/chromecast"
	"github.com/ygelfand/LANovo/internal/feature/dhcp"
	"github.com/ygelfand/LANovo/internal/feature/frontend"
	"github.com/ygelfand/LANovo/internal/feature/homeassistant"
	"github.com/ygelfand/LANovo/internal/feature/homecontrol"
	"github.com/ygelfand/LANovo/internal/feature/iptv"
	"github.com/ygelfand/LANovo/internal/feature/jellyfin"
	"github.com/ygelfand/LANovo/internal/feature/network"
	"github.com/ygelfand/LANovo/internal/feature/plex"
	"github.com/ygelfand/LANovo/internal/feature/recipes"
	"github.com/ygelfand/LANovo/internal/feature/sendspin"
	"github.com/ygelfand/LANovo/internal/feature/sensors"
	"github.com/ygelfand/LANovo/internal/feature/shell"
	"github.com/ygelfand/LANovo/internal/feature/stremio"
	"github.com/ygelfand/LANovo/internal/feature/triggers"
	"github.com/ygelfand/LANovo/internal/feature/twitch"
	"github.com/ygelfand/LANovo/internal/feature/volume"
	"github.com/ygelfand/LANovo/internal/hardware/wifi"
	"github.com/ygelfand/LANovo/internal/layout"
)

func root() *sharedshell.Page {
	return sharedsettings.RootPage(sharedsettings.RootDependencies{
		Network:      wifi.Get(),
		Screen:       config.ScreenSection,
		Basic:        basicPages(),
		Assistants:   assistantPages(),
		Home:         homecontrol.Get(),
		Shell:        shell.Get(),
		SearchQuery:  &Get().SearchQuery,
		Version:      layout.Version,
		Volume:       sharedvolume.For(volume.Get(), config.StreamMedia),
		NetworkPage:  func() sharedshell.View { return networkPage() },
		FeaturesPage: func() sharedshell.View { return featuresPage() },
		VolumePage:   func() sharedshell.View { return volume.Page() },
		AboutPage:    func() sharedshell.View { return aboutPage() },
		Sections: func() []sharedsettings.Section {
			return []sharedsettings.Section{
				{
					Label: "settings.camera",
					Glyph: gogui.IconCamera,
					Page:  func() sharedshell.View { return cameraPage() },
				},
				{
					Label: "voice.title",
					Glyph: gogui.IconMegaphone,
					Page: func() sharedshell.View {
						return sharedsettings.VoicePage(
							triggers.Get().Controls(),
							homeassistant.Get(),
							shell.Get(),
						)
					},
				},
			}
		},
	})
}

func sensorsPage() *sharedshell.Page {
	return sharedsettings.PresencePage(
		sensors.Table,
		func() config.Presence { return config.Get().Presence },
		sensors.SetPresence,
	)
}

func dockPage() *sharedshell.Page {
	return sharedsettings.PresenceDockPage(
		sensors.Table,
		func() config.Presence { return config.Get().Presence },
		sensors.SetPresence,
	)
}

func uiSize() string {
	if s := config.Get().Screen.Size; s != "" {
		return s
	}
	return board.Current().UISize
}

func networkPage() *sharedshell.Page {
	return sharedsettings.NetworkPage(func() sharedsettings.NetworkState {
		c := sharedsettings.NetworkState{
			SSID:      wifi.Get().Network(),
			Address:   address(),
			MAC:       wifi.Get().MAC(),
			Verify:    config.Get().Network.Verify,
			ViaHome:   config.Get().Network.ViaHome,
			HomeURL:   config.Get().Network.HomeURL,
			HomeFound: homeassistant.Site().URL(),
		}
		if l := dhcp.Get().Lease(); l != nil {
			c.Router = l.Router.String()
			c.Renew = l.Renew
		}
		return c
	}, network.Get().SetVerify, network.Get().SetViaHome, network.Get().SetHomeURL,
		sharedsettings.NewWifiPages(network.Get().Wifi(), shell.Get()), &sharedsettings.WebAccess{
			Admin:       frontend.Get(),
			Certificate: certs.Get(),
		}, shell.Get())
}

func callsPage() *sharedshell.Page { return callPages().Calls() }

func dialPage() *sharedshell.Page {
	return sharedsettings.ServicePage(say.T("features.dial"), chromecast.Dial().Settings())
}

func proxyPage() *sharedshell.Page {
	return sharedsettings.ServicePage(say.T("features.proxy"), bluetooth.Get().Controls())
}

func airplayPage() *sharedshell.Page {
	return sharedsettings.ServicePage(say.T("features.airplay"), airplay.Get().Settings())
}

func featuresPage() *sharedshell.Page {
	return sharedsettings.FeaturesPage(func() []sharedsettings.Feature {
		c := config.Get()
		return []sharedsettings.Feature{
			{Key: "features.sendspin", On: c.Sendspin.Enabled, Set: sendspin.Get().SetEnabled},
			{Key: "features.cast", On: c.Cast.Receiver, Set: chromecast.Get().SetReceiver},
			{
				Key: "features.groups",
				Page: func() sharedshell.View {
					return sharedsettings.SpeakerGroupsPage(chromecast.Get())
				},
			},
			{Key: "features.dial", Page: func() sharedshell.View { return dialPage() }},
			{Key: "features.airplay", Page: func() sharedshell.View { return airplayPage() }},
			{Key: "call.settings", Page: func() sharedshell.View { return callsPage() }},
			{Key: "features.proxy", Page: func() sharedshell.View { return proxyPage() }},
			{
				Key: "features.speaker",
				Page: func() sharedshell.View {
					return sharedsettings.BluetoothSpeakerPage(a2dp.Get())
				},
			},
			{
				Key: "features.output",
				Page: func() sharedshell.View {
					return sharedsettings.NewBluetoothOutPage(a2dp.Get(), shell.Get()).Page()
				},
			},
			{Key: "features.rtsp", Page: func() sharedshell.View { return streamPage() }},
			{
				Key: "features.mealie",
				Page: func() sharedshell.View {
					return sharedrecipes.SettingsPage(recipes.Get())
				},
			},
			{
				Key: "features.plex",
				Page: func() sharedshell.View {
					return plexapp.SettingsPage(plex.Get(), shell.Get())
				},
			},
			{
				Key: "features.twitch",
				Page: func() sharedshell.View {
					return twitchapp.SettingsPage(twitch.Get(), shell.Get())
				},
			},
			{
				Key: "features.jellyfin",
				Page: func() sharedshell.View {
					return jellyfinapp.SettingsPage(jellyfin.Get(), shell.Get())
				},
			},
			{
				Key: "features.stremio",
				Page: func() sharedshell.View {
					return stremioapp.SettingsPage(stremio.Get(), shell.Get())
				},
			},
			{
				Key: "features.browser",
				Page: func() sharedshell.View {
					return browserapp.SettingsPage(browser.Get(), shell.Get())
				},
			},
			{
				Key:  "features.iptv",
				Page: func() sharedshell.View { return iptvapp.SettingsPage(iptv.Get()) },
			},
		}
	}, shell.Get().Push)
}

func aboutPage() *sharedshell.Page {
	return sharedsettings.AboutPage(func() sharedsettings.About {
		return sharedsettings.About{
			Name:    config.Get().Device.Name,
			Version: layout.Version,
			Built:   layout.BuildDate,
			Commit:  layout.GitCommit,
		}
	})
}

func address() string {
	l := dhcp.Get().Lease()
	if l == nil {
		return say.T("network.address.none")
	}
	return l.Address.IP.String()
}
