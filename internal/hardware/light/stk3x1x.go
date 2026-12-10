package light

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ygelfand/libcountertop/pkg/system/i2c"
)

// The kernel's stk3x1x driver holds the chip, so it is read through sysfs.
const (
	stkBound  = "sys/bus/i2c/drivers/stk3x1x/0-0048"
	stkAlsPs  = "sys/bus/platform/drivers/als_ps"
	stkAlsCtl = "sys/devices/virtual/sensor/m_als_misc"
	stkPsCtl  = "sys/devices/virtual/sensor/m_ps_misc"
)

// Light is handle 4: a batch of "handle,flags,period ns,latency ns", then
// "handle,enable".
const (
	stkALSBatch = "4,0,200000000,0"
	stkALSOn    = "4,1"
	stkPSOn     = "1"
)

// From the driver's own lux table.
const stkLuxPerCount = 2.2

// From one hand test: 4 at rest, 6..13 at 10 cm, 170..340 at 2 cm.
var stk3x1xRises = Rises{60, 30, 15, 8, 5}

type STK3x1x struct{ root string }

var _ Sensor = (*STK3x1x)(nil)

func hasSTK3x1x(root string) bool {
	_, err := os.Stat(filepath.Join(root, stkBound))
	return err == nil
}

// AttachSTK3x1x turns the light and proximity sensor on; root is "/" on a
// device.
func AttachSTK3x1x(root string) (*STK3x1x, error) {
	s := &STK3x1x{root: root}
	for _, w := range []struct{ file, value string }{
		{filepath.Join(stkAlsCtl, "alsbatch"), stkALSBatch},
		{filepath.Join(stkAlsCtl, "alsactive"), stkALSOn},
		{filepath.Join(stkPsCtl, "psactive"), stkPSOn},
	} {
		if err := s.write(w.file, w.value); err != nil {
			return nil, fmt.Errorf("light: starting the STK3x1x: %w", err)
		}
	}
	return s, nil
}

func (s *STK3x1x) write(file, value string) error {
	return os.WriteFile(filepath.Join(s.root, file), []byte(value), 0)
}

func (s *STK3x1x) read(name string) (int, error) {
	b, err := os.ReadFile(filepath.Join(s.root, stkAlsPs, name))
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(b)))
}

func (s *STK3x1x) Lux() (float64, error) {
	counts, err := s.read("als")
	if err != nil {
		return 0, fmt.Errorf("light: reading the ambient light: %w", err)
	}
	return float64(counts) * stkLuxPerCount, nil
}

func (s *STK3x1x) Proximity() (int, error) {
	counts, err := s.read("ps")
	if err != nil {
		return 0, fmt.Errorf("light: reading proximity: %w", err)
	}
	return counts, nil
}

func (s *STK3x1x) Rises() Rises { return stk3x1xRises }

// kernelBus stands in for the bus Open returns: the kernel driver owns the
// sensor. Closing leaves it on: the sensor state is the kernel's, shared by
// every opener, so a `lanovod tools light` that exits must not turn it off
// under the running lanovod. It draws next to nothing on a mains-powered clock.
type kernelBus struct{ s *STK3x1x }

var _ i2c.Bus = kernelBus{}

var errKernelOwned = errors.New("light: the kernel's stk3x1x driver owns this sensor")

func (b kernelBus) Transfer(...i2c.Msg) error { return errKernelOwned }

func (b kernelBus) Close() error { return nil }
