package dock

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/say"
	setting "github.com/ygelfand/libcountertop/pkg/settings"

	"github.com/ygelfand/LANovo/internal/config"
)

type Setting = setting.Setting[config.Dock]

const Group setting.Group = "Dock"

var Table = sync.OnceValue(func() *setting.Table[config.Dock] {
	return setting.NewTable("dock", []setting.Group{Group}, []Setting{
		setting.Flag(
			Setting{
				Name:  "flash",
				Group: Group,
				ID:    "night_light_alarm_flash",
				Icon:  "mdi:alarm-light",
			},
			func(d *config.Dock) *bool { return &d.Flash },
		),
	}, setting.Messages{Text: say.T, Missing: say.Missing})
})

var controls = sync.OnceValue(func() *setting.Controls[config.Dock] {
	return &setting.Controls[config.Dock]{
		Table: Table(),
		Read:  config.DockSection.Read,
		Save:  func(s Setting, v string) error { return setting.Store(config.DockSection, s, v) },
	}
})
