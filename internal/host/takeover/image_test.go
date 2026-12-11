package takeover

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBootImagesMatchTheCommittedFiles(t *testing.T) {
	for _, name := range []string{"cube", "helios"} {
		imgs := BootsFor(name)
		if len(imgs) == 0 {
			t.Errorf("%s has no boot image", name)
		}
		for _, img := range imgs {
			path := filepath.Join("../../../assets", img.File)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("reading %s: %v", img.File, err)
			}
			if err := img.Verify(path, data); err != nil {
				t.Error(err)
			}
			if !strings.Contains(img.URL, "/"+BootImagesTag+"/") {
				t.Errorf("published at %q, not under the %s tag", img.URL, BootImagesTag)
			}
			if base := filepath.Base(img.File); !strings.HasSuffix(img.URL, "/"+base) {
				t.Errorf("committed as %q, published at %q", base, img.URL)
			}
		}
	}
}

func TestAHeliosGetsTheImageForItsFirmware(t *testing.T) {
	for _, tt := range []struct {
		bootloader, incremental, want string
	}{
		{
			"Helios-790a215-20210603204015-20210609094032",
			"LenovoCD-24502F_ROW_1.1.1.63_210609",
			"1.1.1.63",
		},
		{
			"Helios-21809b9-20210709175148-20220105030117\n",
			"LenovoCD-24502F_ROW_1.2.2.627_220105",
			"1.2.2.627",
		},
		{"Helios-0000000-20230101000000-20230101000000", "LenovoCD-24502F_ROW_1.3.0.1_230101", ""},
	} {
		img, ok := ForBootloader(HeliosBoots, tt.bootloader)
		if got := map[bool]string{true: img.Firmware}[ok]; got != tt.want {
			t.Errorf("bootloader %q: image %q, want %q", tt.bootloader, got, tt.want)
		}
		img, ok = ForFirmware(HeliosBoots, tt.incremental)
		if got := map[bool]string{true: img.Firmware}[ok]; got != tt.want {
			t.Errorf("firmware %q: image %q, want %q", tt.incremental, got, tt.want)
		}
	}
	if _, ok := ForBootloader([]Image{CubeBoot}, "anything"); !ok {
		t.Error("cube's image names no firmware, so fits any")
	}
}

func TestAnImageGoesOnlyOnItsBoard(t *testing.T) {
	tests := []struct {
		img     Image
		product string
		want    bool
	}{
		{HeliosBoots[1], "Helios", true},
		{HeliosBoots[1], "Helios\n", true},
		{HeliosBoots[1], "msm8x53_som", false},
		{HeliosBoots[1], "", false},
		{CubeBoot, "Helios", false},
		{CubeBoot, "cube", true},
	}
	for _, tt := range tests {
		if got := tt.img.Fits(tt.product); got != tt.want {
			t.Errorf("%s on %q: %v, want %v", tt.img.File, tt.product, got, tt.want)
		}
	}
}
