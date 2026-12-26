package usbport

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/ygelfand/LANovo/internal/hardware/gpio"
)

const (
	statePath    = "/sys/class/android_usb/android0/state"
	disconnected = "DISCONNECTED"
)

type Port struct {
	State string
	Pins  []int
}

func New(pins []int) Port { return Port{State: statePath, Pins: pins} }

func (p Port) Computer() (bool, error) {
	b, err := os.ReadFile(p.State)
	if err != nil {
		return false, fmt.Errorf("usb port: %w", err)
	}
	return strings.TrimSpace(string(b)) != disconnected, nil
}

// Writing "high" or "low" sets direction and level in one step.
func (p Port) Power(on bool) error {
	pins, level := p.Pins, "high"
	if !on {
		pins, level = slices.Clone(pins), "low"
		slices.Reverse(pins)
	}
	for _, n := range pins {
		pin := gpio.Pin{N: n}
		if !on && !pin.Exported() {
			continue
		}
		if err := pin.Export(); err != nil {
			return fmt.Errorf("usb port: %w", err)
		}
		if err := pin.SetDirection(level); err != nil {
			return fmt.Errorf("usb port: %w", err)
		}
	}
	return nil
}

func stateChange(uevent []byte) bool { return bytes.Contains(uevent, []byte("USB_STATE=")) }
