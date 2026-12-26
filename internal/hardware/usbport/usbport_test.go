package usbport

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/ygelfand/LANovo/internal/hardware/gpio"
)

func TestAnyStateButDisconnectedIsAComputer(t *testing.T) {
	p := Port{State: filepath.Join(t.TempDir(), "state")}
	if _, err := p.Computer(); err == nil {
		t.Error("a missing state file reads as a known state")
	}
	for state, want := range map[string]bool{
		"DISCONNECTED\n": false,
		"CONNECTED\n":    true,
		"CONFIGURED\n":   true,
	} {
		if err := os.WriteFile(p.State, []byte(state), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, err := p.Computer(); err != nil || got != want {
			t.Errorf("%q is a computer: %v, %v", state, got, err)
		}
	}
}

func TestPowerDrivesEveryPin(t *testing.T) {
	was := gpio.Base
	gpio.Base = t.TempDir()
	t.Cleanup(func() { gpio.Base = was })
	pins := []int{405, 398}
	direction := func(n int) string {
		return filepath.Join(gpio.Base, "gpio"+strconv.Itoa(n), "direction")
	}
	for _, n := range pins {
		if err := os.MkdirAll(filepath.Dir(direction(n)), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	p := New(pins)
	for _, step := range []struct {
		on   bool
		want string
	}{{true, "high"}, {false, "low"}} {
		if err := p.Power(step.on); err != nil {
			t.Fatal(err)
		}
		for _, n := range pins {
			if got, _ := os.ReadFile(direction(n)); string(got) != step.want {
				t.Errorf("power %v wrote %q to pin %d", step.on, got, n)
			}
		}
	}
	if pins[0] != 405 {
		t.Error("switching off reordered the board's pins")
	}
}

func TestSwitchingOffLeavesAnUnusedPinAlone(t *testing.T) {
	was := gpio.Base
	gpio.Base = t.TempDir()
	t.Cleanup(func() { gpio.Base = was })

	if err := New([]int{398}).Power(false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(gpio.Base, "export")); err == nil {
		t.Error("switching off claimed a pin nobody had switched on")
	}
}

func TestOnlyUSBStateEventsCount(t *testing.T) {
	event := "change@/devices/virtual/android_usb/android0\x00ACTION=change\x00USB_STATE=CONFIGURED\x00"
	if !stateChange([]byte(event)) {
		t.Error("a usb state event was missed")
	}
	if stateChange([]byte("change@/devices/battery\x00POWER_SUPPLY_NAME=usb\x00")) {
		t.Error("a battery event counts as a usb state change")
	}
}
