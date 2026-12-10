package chargebase

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Find names the tty of the USB serial device vendor:product. The base can
// come back from a reset or a lift under another ttyACM number.
func Find(id string) (string, error) { return lookup("/sys/class/tty", "/dev", id) }

func lookup(sys, dev, id string) (string, error) {
	vendor, product, ok := strings.Cut(id, ":")
	if !ok {
		return "", fmt.Errorf("chargebase: %q is not vendor:product", id)
	}
	ttys, err := filepath.Glob(filepath.Join(sys, "ttyACM*"))
	if err != nil {
		return "", err
	}
	for _, tty := range ttys {
		iface, err := filepath.EvalSymlinks(filepath.Join(tty, "device"))
		if err != nil {
			continue
		}
		usb := filepath.Dir(iface)
		if usbID(usb, "idVendor") == vendor && usbID(usb, "idProduct") == product {
			return filepath.Join(dev, filepath.Base(tty)), nil
		}
	}
	return "", fmt.Errorf("chargebase: no USB serial device %s: %w", id, os.ErrNotExist)
}

func usbID(dir, name string) string {
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
