package dashboards

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/homeassistant/customdashboards"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/LANovo/internal/component"
	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/apps"
	"github.com/ygelfand/LANovo/internal/feature/lovelace"
	"github.com/ygelfand/LANovo/internal/feature/product"
	"github.com/ygelfand/LANovo/internal/feature/shell"
	"github.com/ygelfand/LANovo/internal/feature/tessera"
)

func init() {
	component.Register(sharedcomponent.Device, Get, sharedcomponent.Order(35))
}

type Dashboards struct{ *customdashboards.Dashboards }

var Get = sync.OnceValue(func() *Dashboards {
	return &Dashboards{customdashboards.Build(
		product.Get(),
		config.DashboardsSection,
		lovelace.Get(),
		tessera.Firmware(),
		shell.Get(),
		apps.Get().Apps,
	)}
})

func (d *Dashboards) Restore(config.Config) { d.Dashboards.Restore() }
