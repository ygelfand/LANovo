package board

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"

	"github.com/ygelfand/libcountertop/pkg/bluetooth/hci"
	"github.com/ygelfand/libcountertop/pkg/media/h264"

	"github.com/ygelfand/LANovo/internal/android/prop"
	"github.com/ygelfand/LANovo/internal/layout"
)

type SoC string

const (
	Qualcomm SoC = "qualcomm"
	MediaTek SoC = "mediatek"
)

type Tessera struct {
	Board         string
	Columns, Rows int
}

type Thermal struct {
	CPU, GPU  []string
	PerDegree float64
}

type Board struct {
	NativeAPI int
	// AndroidAPI, when newer than NativeAPI, runs the surface helper with the shim.
	AndroidAPI int

	Name  string
	Model string
	SoC   SoC

	Bluetooth hci.Quirks

	PanelWidth, PanelHeight int
	Diagonal                float64

	// fb0's mode, when SurfaceFlinger rotates it into the panel.
	FBWidth, FBHeight int

	Motion bool

	MicMutesCamera bool

	// MicNoTertiaryChannels means only MI2S_TX Channels controls capture width.
	MicNoTertiaryChannels bool

	CameraMirror bool

	CameraTurn int

	UISize string

	Tessera Tessera

	Mounted int

	Touch []string
	// Requires breaks a tie between boards with the same panel and touch.
	Requires  []string
	SoundCard string

	Thermal Thermal

	Buttons []Button

	Keys map[uint16]string

	// MicMuteState holds the mute switch's position ("0" muted) when its key
	// only reports flips.
	MicMuteState string

	// TapThreshold is written to the MC3XXX driver's active_th.
	TapThreshold int

	Amp, MicADC *Chip

	// DigitalMics are PDM mics on the SoC: no ADC, 16-bit samples.
	DigitalMics bool

	AmpPins []int

	SpeakerRoute []Mixer

	MicRoute []Mixer

	SpeakerTuning string

	// dBFS for 94 dB SPL at the vendor gain, from the OEM app's CastAudioMicSensitivity.
	MicSensitivity int

	Stereo bool

	SecureDecoders map[string]string

	MaxFPS int

	DecodeWidth, DecodeHeight int

	CameraWidth, CameraHeight int
	CameraSizes               []string
	CameraProfile             h264.Profile

	SubWidth, SubHeight int

	// ChargeBase is the night light base's USB vendor:product.
	ChargeBase string

	Root string

	BootImageRC bool
}

func (b Board) Paths() layout.Paths {
	p := layout.For(b.Root, b.BootImageRC)
	if b.AndroidAPI > b.NativeAPI {
		p.Shim = p.Root + "/lib/liblanovo-shim.so"
	}
	return p
}

func (b Board) HasCamera() bool { return b.CameraWidth != 0 }

type Cap uint64

const (
	SecureVideo Cap = 1 << iota
	Camera
	Dock
)

func (b Board) Caps() Cap {
	var c Cap
	if len(b.SecureDecoders) > 0 {
		c |= SecureVideo
	}
	if b.HasCamera() {
		c |= Camera
	}
	if b.ChargeBase != "" {
		c |= Dock
	}
	return c
}

func (b Board) Has(c Cap) bool { return b.Caps()&c == c }

type Chip struct {
	Bus    int
	Addr   uint16
	Enable int
	Reset  int
	Table  string
}

type Mixer struct {
	Name   string
	Value  uint32
	Choice string
}

// RX digital volume 84 is 0 dB.
const RXUnity = 84

type Button struct {
	Control   string
	GPIO      int
	ActiveLow bool
}

var boards []Board

func register(b Board) { boards = append(boards, b) }

func All() []Board { return append([]Board(nil), boards...) }

func ByName(name string) (Board, bool) {
	for _, b := range boards {
		if b.Name == name {
			return b, true
		}
	}
	return Board{}, false
}

func Resolve(s prop.Store, r Reader) (Board, error) {
	if name, err := s.Getprop(prop.Board); err == nil && name != "" {
		b, ok := ByName(name)
		if !ok {
			return Board{}, fmt.Errorf("board: %s=%q is not a board", prop.Board, name)
		}
		return b, nil
	}
	f, err := Read(r)
	if err != nil {
		return Board{}, err
	}
	return Detect(f)
}

type files struct{}

func (files) ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }

var (
	current   atomic.Pointer[Board]
	detection sync.Once
	detectErr error
)

func Set(b Board) { current.Store(&b) }

func Current() Board {
	detection.Do(detect)
	return *current.Load()
}

func Detected() error {
	detection.Do(detect)
	return detectErr
}

func detect() {
	b, err := Resolve(prop.Local, files{})
	if err != nil {
		b, detectErr = Blueberry, err
	}
	current.CompareAndSwap(nil, &b)
}

func (b Board) MicLift() int { return Ivy.MicSensitivity - b.MicSensitivity }
