package buttons

import (
	"os"
	"path/filepath"
	"testing"
)

func muteFile(t *testing.T, v string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "micMuteState")
	if err := os.WriteFile(path, []byte(v), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// The Smart Clock 2's switch goes down and up again on every flip; its
// position is in the driver's file.
func TestAMuteSwitchIsReadFromItsStateFile(t *testing.T) {
	path := muteFile(t, "0")
	e := &evdev{last: map[Button]bool{}, muteState: path}
	for _, value := range []int32{1, 0} {
		if muted, ok := e.pressed(MicMute, value); !ok || !muted {
			t.Errorf("value %d with the switch at 0: muted=%v ok=%v, want muted", value, muted, ok)
		}
	}
	if err := os.WriteFile(path, []byte("1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, value := range []int32{1, 0} {
		if muted, ok := e.pressed(MicMute, value); !ok || muted {
			t.Errorf(
				"value %d with the switch at 1: muted=%v ok=%v, want unmuted",
				value,
				muted,
				ok,
			)
		}
	}
}

func TestOtherKeysKeepTheirOwnState(t *testing.T) {
	e := &evdev{last: map[Button]bool{}, muteState: muteFile(t, "0")}
	if on, _ := e.pressed(VolumeUp, 0); on {
		t.Error("volume up released reads as pressed")
	}
	if on, _ := e.pressed(VolumeUp, 1); !on {
		t.Error("volume up pressed reads as released")
	}
}

func TestWithoutAStateFileTheKeyIsTheSwitch(t *testing.T) {
	e := &evdev{last: map[Button]bool{}}
	if on, _ := e.pressed(MicMute, 1); !on {
		t.Error("mute key down reads as unmuted")
	}
	if on, _ := e.pressed(MicMute, 0); on {
		t.Error("mute key up reads as muted")
	}
}

func TestAnUnreadableStateIsSkipped(t *testing.T) {
	for _, path := range []string{filepath.Join(t.TempDir(), "gone"), muteFile(t, "2")} {
		e := &evdev{last: map[Button]bool{}, muteState: path}
		if _, ok := e.pressed(MicMute, 1); ok {
			t.Errorf("%s: an unreadable switch gave a state", path)
		}
	}
}
