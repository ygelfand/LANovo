package speaker

import (
	"testing"

	"github.com/ygelfand/libcountertop/pkg/audio/mix"
	"github.com/ygelfand/libcountertop/pkg/audio/volume"
	"github.com/ygelfand/libcountertop/pkg/settings/schema"

	"github.com/ygelfand/LANovo/internal/board"
)

func rendered(s *Speaker, parts []mix.Part) []int16 {
	out := make([]int16, period*Channels)
	s.Render(parts, out)
	s.Played(out, nil, 0)
	return out
}

func TestTheEchoReferenceCarriesSpeakersInTheRoom(t *testing.T) {
	s := newSpeaker()
	s.SetVolume(0.5)

	out := make([]int16, period*Channels)
	s.Render(media(1000, 1000), out)
	room := make([]int16, period*Channels)
	room[0], room[1] = 300, 300
	s.Played(out, room, 0)

	if got := s.mono[0]; got != 800 {
		t.Errorf("echo reference at %d, want the board's 500 plus the room's 300", got)
	}
}

func media(samples ...int16) []mix.Part {
	return []mix.Part{{Stream: schema.StreamMedia, Samples: samples, Level: 1}}
}

func TestAudioWithNoCardIsDroppedRatherThanQueued(t *testing.T) {
	s := newSpeaker()
	s.Play(make([]int16, 128))

	if s.Queued() != 0 {
		t.Errorf("%d frames queued with no card open", s.Queued())
	}
	if _, _, _, dropped := s.Stats(); dropped != 1 {
		t.Errorf("dropped %d, want 1", dropped)
	}
}

func TestVolumeScalesWhatIsPlayedAndTheEchoReference(t *testing.T) {
	s := newSpeaker()
	s.SetVolume(0.5)

	out := rendered(s, media(1000, 1000))
	if out[0] != 500 {
		t.Errorf("first sample played at %d, want 500", out[0])
	}
	if got := s.mono[0]; got != 500 {
		t.Errorf("echo reference at %d, want 500", got)
	}
}

func TestAHardwareVolumeLeavesTheSamplesAndScalesOnlyTheEchoReference(t *testing.T) {
	board.Set(board.Ivy)
	defer board.Set(board.Blueberry)

	s := newSpeaker()
	s.SetVolume(0.5)

	out := rendered(s, media(1000, 600))
	if out[0] != 1000 || out[1] != 600 {
		t.Errorf("played %d, %d, want 1000, 600 in stereo at full scale", out[0], out[1])
	}
	if got := s.mono[0]; got != 400 {
		t.Errorf("echo reference at %d, want 400", got)
	}
}

func TestVolumeStartsSilent(t *testing.T) {
	if got := newSpeaker().Volume(); got != 0 {
		t.Errorf("a fresh speaker is at %v, want 0", got)
	}
}

func TestSilenceIsALevel(t *testing.T) {
	s := newSpeaker()
	s.SetVolume(1)
	s.SetVolume(0)

	if got := s.Volume(); got != 0 {
		t.Errorf("volume is %v after being set to nought, want 0", got)
	}
}

func TestEachStreamPlaysAtItsOwnLevelUnderMain(t *testing.T) {
	s := newSpeaker()
	s.SetLevel(schema.StreamMain, 100)
	s.SetLevel(schema.StreamMedia, 60)
	s.engine.Push(schema.StreamMedia, []int16{10000, 10000})
	s.engine.Push(schema.StreamFeedback, []int16{1000, 1000})
	s.Mute(schema.StreamFeedback, true)

	parts, _, _ := s.engine.Parts(0, period*Channels)
	out := rendered(s, parts)

	want := int16(float32(10000) * volume.Gain(60))
	if out[0] != want {
		t.Errorf("played %d, want media alone at %d", out[0], want)
	}
	if !s.Muted(schema.StreamFeedback) || s.Muted(schema.StreamMedia) {
		t.Error("mute reached the wrong stream")
	}
	if got := s.Volume(); got != 1 {
		t.Errorf("main put the volume at %v, want 1", got)
	}
}
