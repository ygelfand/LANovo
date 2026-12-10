package takeover

import (
	"cmp"
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/ygelfand/libcountertop/pkg/host/fastboot"
)

// Each clock's unlock steps are on the same page.
const unlockGuide = "https://www.lanovo.link/start/before/"

// FastbootChecks checks the board in fastboot, and picks its image by firmware.
func FastbootChecks(fb *fastboot.Device, name string, imgs []Image) ([]Check, Image, error) {
	img := imgs[0]
	product, err := fb.Getvar("product")
	if err != nil {
		return nil, Image{}, err
	}
	unlocked, err := fb.Getvar("unlocked")
	if err != nil {
		return nil, Image{}, err
	}
	secure, err := fb.Getvar("secure")
	if err != nil {
		return nil, Image{}, err
	}
	checks := []Check{
		{
			Name:  "product",
			Got:   product,
			Want:  cmp.Or(img.Product, "not another board"),
			OK:    img.Fits(product),
			Fatal: true,
			Fix:   "this is not a " + name + "; name the right one with --serial",
		},
		{
			Name:  "unlocked",
			Got:   unlocked,
			Want:  "yes",
			OK:    unlocked == "yes",
			Fatal: true,
			Fix:   "unlock the bootloader first — " + unlockGuide,
		},
		{
			Name:  "secure",
			Got:   secure,
			Want:  "no",
			OK:    secure == "no",
			Fatal: true,
			Fix:   "turn secure boot off — " + unlockGuide,
		},
	}
	if img.Bootloader != "" {
		version, err := fb.Getvar("version-bootloader")
		if err != nil {
			return nil, Image{}, err
		}
		picked, ok := ForBootloader(imgs, version)
		if ok {
			img = picked
		}
		checks = append(checks, Check{
			Name:  "firmware",
			Got:   version,
			Want:  Firmwares(imgs),
			OK:    ok,
			Fatal: true,
			Fix:   "LANovo has no " + name + " image for this firmware yet",
		})
	}
	return checks, img, nil
}

func FlashRecovery(ctx context.Context, fb *fastboot.Device, image []byte) (string, error) {
	slot, err := fb.Getvar("current-slot")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(slot) == "" {
		return "", fmt.Errorf("the bootloader names no current slot")
	}
	slot = normalizeSlot(slot)

	tmp, err := os.CreateTemp("", "lanovo-boot-*.img")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(image); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}

	part := "boot" + slot
	if err := fb.Flash(part, tmp.Name()); err != nil {
		return "", fmt.Errorf("flashing %s: %w", part, err)
	}
	if err := fb.OEM("reboot-recovery"); err != nil {
		return "", fmt.Errorf("rebooting to recovery: %w", err)
	}
	return part, nil
}

func normalizeSlot(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "_") {
		return s
	}
	return "_" + s
}

// avbtool make_vbmeta_image --flags 2: verification off.
//
//go:embed vbmeta-disabled.img
var vbmetaDisabled []byte

// FlashBoot writes a board's boot image and a vbmeta with verification off,
// then reboots into Android.
func FlashBoot(ctx context.Context, fb *fastboot.Device, image []byte) error {
	// A board without A/B slots names none.
	slot, err := fb.Getvar("current-slot")
	if slot = strings.TrimSpace(slot); err != nil || slot == "" {
		slot = ""
	} else {
		slot = normalizeSlot(slot)
	}

	for _, f := range []struct {
		part string
		data []byte
	}{{"vbmeta" + slot, vbmetaDisabled}, {"boot" + slot, image}} {
		if err := flashData(fb, f.part, f.data); err != nil {
			return err
		}
	}
	// The fastboot wrapper has no plain reboot; LK takes the standard command.
	cmd := exec.CommandContext(ctx, fastboot.Binary, "-s", fb.Serial(), "reboot")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("rebooting into Android: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func flashData(fb *fastboot.Device, part string, data []byte) error {
	tmp, err := os.CreateTemp("", "lanovo-"+part+"-*.img")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := fb.Flash(part, tmp.Name()); err != nil {
		return fmt.Errorf("flashing %s: %w", part, err)
	}
	return nil
}
