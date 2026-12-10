package buttons

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"

	"github.com/ygelfand/libcountertop/pkg/input"

	"github.com/ygelfand/LANovo/internal/board"
)

type evdev struct {
	mu      sync.Mutex
	devices []*input.Device
	last    map[Button]bool

	// muteState is board.MicMuteState.
	muteState string
}

func watchEvdev() (*evdev, []error) {
	e := &evdev{last: map[Button]bool{}, muteState: board.Current().MicMuteState}

	devices, err := input.List()
	if err != nil {
		return e, []error{fmt.Errorf("listing input devices: %w", err)}
	}
	e.devices = devices

	var problems []error
	for code, name := range board.Current().Keys {
		for _, d := range devices {
			if !d.HasKey(code) {
				continue
			}
			on, err := d.Key(code)
			if err != nil {
				problems = append(problems, fmt.Errorf("%s: %w", name, err))
				break
			}
			e.last[Button(name)] = on
			break
		}
	}
	if e.muteState != "" {
		muted, err := readMuted(e.muteState)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", MicMute, err))
		} else {
			e.last[MicMute] = muted
		}
	}
	return e, problems
}

// readMuted reads a mute switch's position: "0" is muted.
func readMuted(path string) (bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	switch strings.TrimSpace(string(b)) {
	case "0":
		return true, nil
	case "1":
		return false, nil
	}
	return false, fmt.Errorf("mute state %q is neither 0 nor 1", b)
}

// pressed is whether b is down after an event saying value; a mute switch
// with a state file is read from it instead.
func (e *evdev) pressed(b Button, value int32) (bool, bool) {
	if b != MicMute || e.muteState == "" {
		return value == 1, true
	}
	muted, err := readMuted(e.muteState)
	if err != nil {
		slog.Warn("reading the mic mute switch failed", "err", err)
		return false, false
	}
	return muted, true
}

func (e *evdev) State(b Button) (bool, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	on, ok := e.last[b]
	return on, ok
}

func (e *evdev) Run(ctx context.Context, emit func(Event)) error {
	failed := make(chan error, len(e.devices))
	for _, d := range e.devices {
		go func(d *input.Device) { failed <- e.watch(ctx, d, emit) }(d)
	}

	select {
	case <-ctx.Done():
		return nil
	case err := <-failed:
		return err
	}
}

func (e *evdev) watch(ctx context.Context, d *input.Device, emit func(Event)) error {
	keys := board.Current().Keys
	for {
		ev, err := d.Read()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("buttons: reading %s: %w", d.Path, err)
		}
		if ev.Type != input.EvKey || ev.Value == 2 {
			continue
		}
		name, ok := keys[ev.Code]
		if !ok {
			continue
		}

		b := Button(name)
		pressed, ok := e.pressed(b, ev.Value)
		if !ok {
			continue
		}

		e.mu.Lock()
		if was, known := e.last[b]; known && was == pressed {
			e.mu.Unlock()
			continue
		}
		e.last[b] = pressed
		e.mu.Unlock()

		emit(Event{Button: b, Pressed: pressed})
	}
}

func (e *evdev) Close() {
	for _, d := range e.devices {
		_ = d.Close()
	}
}
