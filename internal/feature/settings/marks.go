package settings

import (
	sharedsettings "github.com/ygelfand/libcountertop/pkg/display/settings"
	"github.com/ygelfand/libcountertop/pkg/tessera/firmwareview"

	lanovoui "github.com/ygelfand/LANovo/internal/ui"
)

func modeMarks() sharedsettings.ModeMarks {
	return sharedsettings.ModeMarks{
		Tessera: firmwareview.Mark,
		Native:  sharedsettings.Themed(lanovoui.Logo().Light, lanovoui.Logo().Dark),
	}
}
