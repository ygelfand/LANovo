package usbpower

import (
	"context"
	"errors"
	"testing"

	"github.com/ygelfand/LANovo/internal/config"
)

type fakePort struct {
	computer bool
	unread   error
	broken   error
	on       bool
	changed  func()
}

func (f *fakePort) Computer() (bool, error) { return f.computer, f.unread }
func (f *fakePort) Power(on bool) error     { f.on = on; return nil }

func (f *fakePort) Watch(ctx context.Context, changed func()) error {
	f.changed = changed
	changed()
	if f.broken != nil {
		return f.broken
	}
	<-ctx.Done()
	return nil
}

func (f *fakePort) plug(computer bool) {
	f.computer = computer
	f.changed()
}

type section struct{ at config.USB }

func (s *section) Read() config.USB { return s.at }

func (s *section) Update(change func(*config.USB)) error {
	change(&s.at)
	return nil
}

func TestUSBPowerIsOffByDefault(t *testing.T) {
	if config.Defaults().USB.Power {
		t.Error("a fresh install puts 5 V on the port")
	}
}

func TestPowerFollowsTheSwitchWhileNoComputerIsConnected(t *testing.T) {
	f := &fakePort{}
	p := New(f, &section{})

	if err := p.Set(true); err != nil || !f.on || !p.On() {
		t.Fatalf("switched on: port %v, setting %v, %v", f.on, p.On(), err)
	}
	if err := p.Set(false); err != nil || f.on {
		t.Fatalf("switched off: port %v, %v", f.on, err)
	}

	f.computer = true
	if err := p.Set(true); err != nil || f.on || !p.On() {
		t.Errorf("with a computer connected: port %v, setting %v, %v", f.on, p.On(), err)
	}
}

func TestAComputerCutsThePowerUntilItIsUnplugged(t *testing.T) {
	f := &fakePort{on: true}
	p := New(f, &section{at: config.USB{Power: true}})
	f.changed = p.apply

	for _, computer := range []bool{true, false, true} {
		f.plug(computer)
		if f.on == computer {
			t.Errorf("computer %v left the port at %v", computer, f.on)
		}
	}
}

func TestPowerStaysOffWhenThePortCannotBeRead(t *testing.T) {
	f := &fakePort{on: true, unread: errors.New("gone")}
	New(f, &section{at: config.USB{Power: true}}).apply()
	if f.on {
		t.Error("the port is powered without knowing what is connected")
	}
}

func TestPowerIsCutWhenWatchingFailsAndKeptAcrossARestart(t *testing.T) {
	broken := &fakePort{broken: errors.New("no events")}
	p := New(broken, &section{at: config.USB{Power: true}})
	if err := p.Run(t.Context()); err == nil || broken.on {
		t.Errorf("watching failed with the port at %v, %v", broken.on, err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	kept := &fakePort{}
	if err := New(kept, &section{at: config.USB{Power: true}}).Run(ctx); err != nil || !kept.on {
		t.Errorf("a clean stop left the port at %v, %v", kept.on, err)
	}
}
