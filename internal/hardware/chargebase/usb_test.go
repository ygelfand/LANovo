package chargebase

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// A sysfs tty links its device to the USB interface, whose parent is the
// USB device with the ids.
func fakeTTY(t *testing.T, sys, name, vendor, product string) {
	t.Helper()
	usb := filepath.Join(sys, "devices", name+"-usb")
	iface := filepath.Join(usb, "1-1:1.0")
	if err := os.MkdirAll(iface, 0o755); err != nil {
		t.Fatal(err)
	}
	for f, v := range map[string]string{"idVendor": vendor, "idProduct": product} {
		if err := os.WriteFile(filepath.Join(usb, f), []byte(v+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tty := filepath.Join(sys, "class", name)
	if err := os.MkdirAll(tty, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(iface, filepath.Join(tty, "device")); err != nil {
		t.Fatal(err)
	}
}

func TestTheBaseIsFoundUnderWhicheverNumberItCameBackAs(t *testing.T) {
	sys := t.TempDir()
	fakeTTY(t, sys, "ttyACM0", "0bda", "8153")
	fakeTTY(t, sys, "ttyACM1", "1a86", "5722")

	got, err := lookup(filepath.Join(sys, "class"), "/dev", "1a86:5722")
	if err != nil {
		t.Fatal(err)
	}
	if got != "/dev/ttyACM1" {
		t.Errorf("found %s, want /dev/ttyACM1", got)
	}
}

func TestNoBaseIsNotExist(t *testing.T) {
	sys := t.TempDir()
	fakeTTY(t, sys, "ttyACM0", "0bda", "8153")

	_, err := lookup(filepath.Join(sys, "class"), "/dev", "1a86:5722")
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("err = %v, want not exist", err)
	}
	if _, err := lookup(sys, "/dev", "1a865722"); err == nil {
		t.Error("an id without a colon was taken")
	}
}
