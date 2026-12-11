package board

import "time"

var Helios = Board{
	NativeAPI:   29,
	Name:        "helios",
	Model:       "Lenovo Smart Clock 2",
	SoC:         MediaTek,
	PanelWidth:  800,
	PanelHeight: 480,
	// SurfaceFlinger turns the portrait framebuffer itself.
	FBWidth:  480,
	FBHeight: 800,
	Diagonal: 4,
	UISize:   "mini",
	Motion:   true,
	Touch:    []string{"fts_ts", "mtk-tpd"},
	// cube shares the panel and mtk-tpd; only helios has the odm gpio-keys.
	Requires: []string{"odm:gpio-keys"},
	Thermal:  Thermal{CPU: []string{"mtktscpu"}, PerDegree: 1000},
	Keys: map[uint16]string{
		115: "volume up",
		114: "volume down",
		248: "mic mute",
		249: "tap",
	},
	MicMuteState: "/sys/devices/platform/odm/odm:gpio-keys/micMuteState",
	// The driver's own 9500 wants a hard knock; 5000 takes a firm tap.
	TapThreshold: 5000,
	TapRepeat:    time.Second,
	// The kernel's clock2 codec drives the speaker; the Smart Display amp tables make it hiss.
	SpeakerRoute: []Mixer{
		{Name: "O03 I05 Switch", Value: 1},
		{Name: "O04 I06 Switch", Value: 1},
		{Name: "I2S O03_O04 Switch", Value: 1},
	},
	MicRoute: []Mixer{
		{Name: "AIF TX Mux", Choice: "Digital MIC"},
		{Name: "O09 I03 Switch", Value: 1},
		{Name: "O10 I04 Switch", Value: 1},
	},
	MicSensitivity: -29,
	MaxFPS:         30,
	DecodeWidth:    1920,
	DecodeHeight:   1088,
	ChargeBase:     "1a86:5722",
	Root:           "/data/misc/lanovo",
}

func init() { register(Helios) }
