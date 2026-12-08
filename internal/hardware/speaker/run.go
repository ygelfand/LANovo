package speaker

import (
	"context"
	"encoding/binary"
	"log/slog"
	"math"
	"time"

	"github.com/ygelfand/libcountertop/pkg/audio/alsa"
	"github.com/ygelfand/libcountertop/pkg/audio/mix"
	"github.com/ygelfand/libcountertop/pkg/audio/volume"
	"github.com/ygelfand/libcountertop/pkg/settings/schema"
)

func (s *Speaker) Run(ctx context.Context) error { return s.engine.Run(ctx) }

func (s *Speaker) Render(parts []mix.Part, out []int16) {
	if cap(s.sum) < len(out) {
		s.sum = make([]int32, len(out))
	}
	mixed := s.sum[:len(out)]
	clear(mixed)
	for _, p := range parts {
		if p.Level == 0 {
			continue
		}
		for i, v := range p.Samples {
			mixed[i] += int32(float32(v) * p.Level)
		}
	}

	gain := s.Volume()
	level := gain
	if s.hardVolume.Load() {
		level = 1
	}
	s.scale = 0
	if level != 0 {
		s.scale = gain / level
	}

	stereo := s.hw().stereo()
	tuned := s.tuning()
	if tuned != nil {
		on := s.eqWanted.Load()
		if on && !tuned.on {
			tuned.reset()
		}
		tuned.on = on
	}
	shaping := tuned != nil && tuned.on
	for f := range len(out) / Channels {
		l, r := mixed[f*Channels], mixed[f*Channels+1]
		both := float32(l+r) / Channels
		for c, v := range [Channels]int32{l, r} {
			x := both * level
			if stereo {
				x = float32(v) * level
			}
			if shaping {
				x = tuned.step(c, x)
			}
			out[f*Channels+c] = mix.Clamp(int32(x))
		}
	}
}

func (s *Speaker) Played(out, room []int16, from uint64) {
	if cap(s.mono) < len(out)/Channels {
		s.mono = make([]int16, len(out)/Channels)
	}
	s.mono = s.mono[:len(out)/Channels]
	var energy float64
	for f := range s.mono {
		v := (float32(out[f*Channels]) + float32(out[f*Channels+1])) / Channels * s.scale
		if room != nil {
			v += (float32(room[f*Channels]) + float32(room[f*Channels+1])) / Channels
		}
		s.mono[f] = mix.Clamp(int32(v))
		energy += float64(v) * float64(v)
	}
	if energy/float64(len(s.mono)) > audible {
		s.loud.Store(time.Now().UnixNano())
	}
	s.echo.Commit(from, s.mono)
	s.from = from
}

func (s *Speaker) Write(ctx context.Context, out []int16) error {
	dev := s.device()
	if dev == nil {
		select {
		case <-ctx.Done():
		case <-time.After(period * time.Second / Rate):
		}
		return nil
	}
	if cap(s.buf) < len(out)*2 {
		s.buf = make([]byte, len(out)*2)
	}
	buf := s.buf[:len(out)*2]
	for i, v := range out {
		binary.LittleEndian.PutUint16(buf[i*2:], uint16(v))
	}
	if err := mix.Send(ctx, dev, buf, &s.xruns); err != nil {
		return err
	}
	queued, err := dev.Delay()
	if err != nil {
		if !s.warned {
			s.warned = true
			slog.Warn("playback delay unavailable", "err", err)
		}
		return nil
	}
	queued = max(queued, 0)
	s.buffered.Store(int64(queued))
	s.anchor.Lock()
	s.playing, s.at = s.from+uint64(len(out)/Channels)-uint64(queued), time.Now()
	s.anchor.Unlock()
	return nil
}

func (s *Speaker) Delay() time.Duration {
	return time.Duration(s.buffered.Load())*time.Second/Rate + s.hw().pipeline()
}

func (s *Speaker) Playing() (frame uint64, at time.Time, ok bool) {
	s.anchor.Lock()
	defer s.anchor.Unlock()
	return s.playing, s.at, !s.at.IsZero()
}

func (s *Speaker) Engine() *mix.Engine { return s.engine }

func (s *Speaker) Attach(src mix.Source) { s.engine.Attach(src) }

func (s *Speaker) SetTap(t mix.Tap) { s.engine.SetTap(t) }

func (s *Speaker) Written() uint64 { return s.engine.Written() }

func (s *Speaker) Latency() time.Duration { return s.engine.Latency() }

func (s *Speaker) DuckMedia(on bool) { s.engine.DuckMedia(on) }

func (s *Speaker) SetActive(on bool) { s.engine.SetActive(on) }

func (s *Speaker) open() bool { return s.device() != nil }

func (s *Speaker) device() *alsa.Playback {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.out
}

func (s *Speaker) SetVolume(gain float32) {
	gain = max(0, min(gain, 1))
	s.level.Store(math.Float32bits(gain))

	s.mu.Lock()
	hard, err := s.hw().volume(s.mixer, decibels(gain))
	s.hardVolume.Store(hard)
	s.mu.Unlock()
	if err != nil {
		slog.Warn("setting the volume failed", "err", err)
	}
}

func (s *Speaker) Volume() float32 {
	return math.Float32frombits(s.level.Load())
}

func (s *Speaker) SetLevel(stream schema.Stream, percent int) {
	if stream == schema.StreamMain {
		s.SetVolume(volume.Gain(percent))
		return
	}
	s.engine.SetGain(stream, volume.Gain(percent))
}

func (s *Speaker) Mute(stream schema.Stream, on bool) { s.engine.Mute(stream, on) }

func (s *Speaker) Muted(stream schema.Stream) bool { return s.engine.Muted(stream) }

func (s *Speaker) Stats() (queued int, splices, underruns, dropped uint64) {
	return s.Queued(), s.engine.Splices(), s.engine.Underruns(), s.deaf.Load()
}
