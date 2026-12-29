package settings

import (
	sharedsettings "github.com/ygelfand/libcountertop/pkg/display/settings"

	"github.com/ygelfand/LANovo/internal/config"
	"github.com/ygelfand/LANovo/internal/feature/call"
	"github.com/ygelfand/LANovo/internal/feature/discovery"
	"github.com/ygelfand/LANovo/internal/feature/homeassistant"
	"github.com/ygelfand/LANovo/internal/feature/shell"
)

func callPages() *sharedsettings.CallPages {
	return sharedsettings.NewCallPages(
		sharedsettings.CallDependencies{
			Settings:   config.CallSection,
			Shell:      shell.Get(),
			Controller: call.Get(),
			Peers:      discovery.Get().Peers,
			Kiosks:     call.Kiosks().Kiosks,
			Home:       homeassistant.Get(),
		},
	)
}
