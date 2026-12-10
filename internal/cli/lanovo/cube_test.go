package lanovo

import "testing"

func TestOnlyAUSBBoardIsFlashedFromAdb(t *testing.T) {
	for serial, want := range map[string]bool{
		"HPW0WABA":           false,
		"192.168.1.227:5555": true,
		"[fe80::1]:5555":     true,
		"adb-HPW0WABA-a1b2c3._adb-tls-connect._tcp": true,
	} {
		if got := overNetwork(serial); got != want {
			t.Errorf("%s over the network: %v, want %v", serial, got, want)
		}
	}
}
