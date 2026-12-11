package config

type Dock struct {
	Light NightLight `json:"light"`
	Flash bool       `json:"flash"`
}

type NightLight struct {
	On    bool `json:"on"`
	Level int  `json:"level"`
}

const (
	NightLightLevelMin     = 1
	NightLightLevelMax     = 9
	DefaultNightLightLevel = 5
)

func defaultDock() Dock {
	return Dock{Light: NightLight{Level: DefaultNightLightLevel}, Flash: true}
}
