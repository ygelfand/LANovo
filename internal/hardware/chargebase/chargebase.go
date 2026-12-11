package chargebase

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Stock heliosbase HAL frame: 0x80, command, length, arguments, big-endian 16-bit sum of the bytes before.
const (
	start = 0x80

	cmdSet    = 0x52
	cmdStatus = 0x51

	// 0xff in a set frame leaves that setting as it is.
	keep = 0xff

	// The longest answer seen is 9 bytes.
	maxFrame = 16
)

// The firmware drops 10 and above without answering; 0 is off.
const MaxLevel = 9

// The level the base reports while it flashes for a phone set down.
const Blinking = 0x0b

var answerWithin = time.Second

var ErrNoAnswer = errors.New("chargebase: the base did not answer")

type Pad byte

// The firmware also has 6 and 7, never seen.
const (
	PadIdle     Pad = 1
	PadDetected Pad = 2
	PadCharging Pad = 3
)

func (p Pad) Charging() bool { return p == 2 || p == 3 || p == 6 }

func (p Pad) String() string {
	switch p {
	case PadIdle:
		return "idle"
	case PadDetected:
		return "detected"
	case PadCharging:
		return "charging"
	}
	return fmt.Sprintf("charger state %d", byte(p))
}

type Status struct {
	Light int
	Pad   Pad
}

type port interface {
	io.ReadWriteCloser
	flush() error
	until(time.Time) error
}

type Base struct {
	mu   sync.Mutex
	port port
}

func Open(id string) (*Base, error) {
	path, err := Find(id)
	if err != nil {
		return nil, err
	}
	p, err := openPort(path)
	if err != nil {
		return nil, fmt.Errorf("chargebase: opening %s: %w", path, err)
	}
	return &Base{port: p}, nil
}

func (b *Base) Close() error { return b.port.Close() }

func (b *Base) Light(level int) error {
	if level < 0 || level > MaxLevel {
		return fmt.Errorf("chargebase: night light level %d is outside 0 to %d", level, MaxLevel)
	}
	r, err := b.ask(frame(cmdSet, byte(level), keep))
	if err != nil {
		return fmt.Errorf("chargebase: setting the night light to %d: %w", level, err)
	}
	if len(r) < 7 || r[1]&^0x20 != cmdSet || r[3] != 1 {
		return fmt.Errorf("chargebase: the base refused night light %d: % x", level, r)
	}

	st, err := b.Status()
	if err != nil {
		return err
	}
	if st.Light != level && st.Light != Blinking {
		return fmt.Errorf("chargebase: the night light is at %d after setting %d", st.Light, level)
	}
	return nil
}

// The firmware answers a status request only with the stock HAL's arguments.
func (b *Base) Status() (Status, error) {
	r, err := b.ask(frame(cmdStatus, 1, 1, 1))
	if err != nil {
		return Status{}, fmt.Errorf("chargebase: reading the status: %w", err)
	}
	if len(r) < 8 || r[1]&^0x20 != cmdStatus {
		return Status{}, fmt.Errorf("chargebase: the base answered a status with % x", r)
	}
	return Status{Light: int(r[3]), Pad: Pad(r[5])}, nil
}

func (b *Base) ask(f []byte) ([]byte, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if err := b.port.flush(); err != nil {
		return nil, err
	}
	if _, err := b.port.Write(f); err != nil {
		return nil, err
	}
	return b.answer(time.Now().Add(answerWithin))
}

func (b *Base) answer(deadline time.Time) ([]byte, error) {
	if err := b.port.until(deadline); err != nil {
		return nil, err
	}

	var got []byte
	buf := make([]byte, 64)
	for time.Now().Before(deadline) {
		n, err := b.port.Read(buf)
		got = append(got, buf[:n]...)
		if r, ok := find(got); ok {
			return r, nil
		}
		switch {
		case err == nil, errors.Is(err, io.EOF):
			// A tty read that times out with nothing returns EOF.
		case errors.Is(err, os.ErrDeadlineExceeded):
			return nil, ErrNoAnswer
		default:
			return nil, err
		}
	}
	return nil, ErrNoAnswer
}

func frame(cmd byte, args ...byte) []byte {
	f := append([]byte{start, cmd, byte(len(args) + 5)}, args...)
	s := sum(f)
	return append(f, byte(s>>8), byte(s))
}

func sum(b []byte) uint16 {
	var s uint16
	for _, c := range b {
		s += uint16(c)
	}
	return s
}

// The firmware sends some frames with a sum off by 0x20.
func find(b []byte) ([]byte, bool) {
	for i := 0; i+3 <= len(b); i++ {
		n := int(b[i+2])
		if b[i] != start || n < 5 || n > maxFrame || i+n > len(b) {
			continue
		}
		f := b[i : i+n]
		got, want := uint16(f[n-2])<<8|uint16(f[n-1]), sum(f[:n-2])
		if got == want || got == want+0x20 {
			return f, true
		}
	}
	return nil, false
}
