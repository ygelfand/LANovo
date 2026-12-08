package a2dp

import (
	"sync"
	"time"

	sharedvolume "github.com/ygelfand/libcountertop/pkg/audio/volume"
	sharedspeaker "github.com/ygelfand/libcountertop/pkg/bluetooth/a2dp"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"
	"github.com/ygelfand/libcountertop/pkg/runtime/service"

	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/media"
	"github.com/ygelfand/LANovo/internal/feature/volume"
	"github.com/ygelfand/LANovo/internal/hardware/ble"
	"github.com/ygelfand/LANovo/internal/hardware/speaker"
	"github.com/ygelfand/LANovo/internal/layout"
)

var once sync.Once
var shared *sharedspeaker.Sink

func build() *sharedspeaker.Sink {
	return sharedspeaker.New(sharedspeaker.Dependencies{
		Queue:            speaker.Get().Lane(config.StreamMedia),
		Engine:           speaker.Get().Engine(),
		Player:           media.Get(),
		Radio:            ble.Get,
		Bonds:            layout.StateDir + "/bonds",
		Speakers:         layout.StateDir + "/speakers.json",
		CaptureDirectory: "/data/local/tmp",
		Name:             func() string { return config.Get().Device.Name },
		Settings:         config.BluetoothSection,
		Volume:           sharedvolume.For(volume.Get(), config.StreamMedia),
		Media:            media.Get(),
		Arbitration:      speaker.Sound().Backgrounds(),
	})
}
func Get() *sharedspeaker.Sink {
	once.Do(func() {
		shared = build()
		media.Get().Shown.Listen(shared.Shown)
		component.Settings.Add(shared.Controls())
	})
	return shared
}
func init() {
	component.Register(
		sharedcomponent.Device,
		Get,
		sharedcomponent.Order(70),
		sharedcomponent.Supervise(service.Restart(5*time.Second, time.Minute)),
	)
}
