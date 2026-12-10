package motion

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ygelfand/libcountertop/pkg/system/i2c"
)

// The kernel's MC3XXX driver holds the chip; sensordata is read through it.
const (
	mc3416Bound = "sys/bus/i2c/drivers/MC3XXX/0-004c"
	mc3416Data  = "sys/bus/platform/drivers/gsensor/sensordata"

	// ±8g.
	mc3416CountsPerG = 4096.0

	mc3416TapThreshold = "sys/bus/platform/drivers/gsensor/active_th"
)

// SetTapThreshold sets how hard a knock the driver reports as a tap.
func SetTapThreshold(v int) error {
	if !hasMC3416(sysRoot) {
		return nil
	}
	p := filepath.Join(sysRoot, mc3416TapThreshold)
	if err := os.WriteFile(p, []byte(strconv.Itoa(v)), 0); err != nil {
		return fmt.Errorf("motion: setting the tap threshold: %w", err)
	}
	return nil
}

// sysRoot is where the kernel's sysfs is found; tests move it.
var sysRoot = "/"

type MC3416 struct{ root string }

var _ Accelerometer = (*MC3416)(nil)

func hasMC3416(root string) bool {
	_, err := os.Stat(filepath.Join(root, mc3416Bound))
	return err == nil
}

// Read turns the axes into the BMA2xx boards' frame: upright reads +X down.
func (s *MC3416) Read() (Reading, error) {
	b, err := os.ReadFile(filepath.Join(s.root, mc3416Data))
	if err != nil {
		return Reading{}, fmt.Errorf("motion: reading acceleration: %w", err)
	}
	f := strings.Fields(string(b))
	if len(f) != 3 {
		return Reading{}, fmt.Errorf(
			"motion: sensordata %q is not three axes",
			strings.TrimSpace(string(b)),
		)
	}
	var v [3]float64
	for i, s := range f {
		n, err := strconv.Atoi(s)
		if err != nil {
			return Reading{}, fmt.Errorf(
				"motion: sensordata %q: %w",
				strings.TrimSpace(string(b)),
				err,
			)
		}
		v[i] = float64(n) / mc3416CountsPerG
	}
	return Reading{X: -v[0], Y: v[1], Z: v[2]}, nil
}

// kernelBus stands in for the bus Open returns: the kernel driver owns the
// chip, and there is nothing to turn off.
type kernelBus struct{}

var _ i2c.Bus = kernelBus{}

func (kernelBus) Transfer(...i2c.Msg) error {
	return fmt.Errorf("motion: the kernel's MC3XXX driver owns this accelerometer")
}

func (kernelBus) Close() error { return nil }
