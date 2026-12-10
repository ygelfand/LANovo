package takeover

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const BootImagesTag = "boot-images"

type Image struct {
	SHA256 string
	Size   int64
	File   string
	URL    string

	// Recovery prepares /system before Android boots; otherwise it is a boot image.
	Recovery bool
	// Fastboot says how to bring the board up in fastboot by hand.
	Fastboot string
	// Product is ro.product.device, and getvar product.
	Product string
	// Firmware is the stock version the image was built from, as in
	// ro.build.version.incremental; Bootloader is its getvar version-bootloader.
	Firmware   string
	Bootloader string
}

var CubeBoot = Image{
	SHA256: "063a06044c7ce2f4f33f0dfed97df874d6518fdbd0304f0e1af5bc6f6f983a92",
	Size:   12834816,
	File:   "boot/lanovo-boot-cube.img",
	URL:    "https://github.com/ygelfand/LANovo/releases/download/" + BootImagesTag + "/lanovo-boot-cube.img",

	Recovery: true,
	Fastboot: "hold volume up and plug in the clock to enter fastboot",
}

// Stock boot with Android 10's debug ramdisk, and SELinux held permissive: one
// per firmware, as each has its own kernel and policy.
var HeliosBoots = []Image{
	heliosBoot(
		"1.1.1.63",
		"Helios-790a215-20210603204015-20210609094032",
		"1fe33a53ce61cec25f7ce402e5a83728942d2232785f41fae9ab017135ef39ab",
		8482816,
	),
	heliosBoot(
		"1.2.2.627",
		"Helios-21809b9-20210709175148-20220105030117",
		"d00b15fd10e8e86aa0d11e6d7a4e1eac2884044856bdecfc812f55fda736f6f8",
		8486912,
	),
}

func heliosBoot(firmware, bootloader, sha string, size int64) Image {
	file := "lanovo-boot-helios-" + firmware + ".img"
	return Image{
		SHA256: sha,
		Size:   size,
		File:   "boot/" + file,
		URL:    "https://github.com/ygelfand/LANovo/releases/download/" + BootImagesTag + "/" + file,

		Fastboot: "hold both volume keys and plug in the clock, then pick Fastboot Mode " +
			"(volume up moves, volume down picks)",
		Product:    "Helios",
		Firmware:   firmware,
		Bootloader: bootloader,
	}
}

// BootsFor is a board's images, one per firmware it runs.
func BootsFor(boardName string) []Image {
	switch boardName {
	case "cube":
		return []Image{CubeBoot}
	case "helios":
		return HeliosBoots
	}
	return nil
}

func BootFor(boardName string) (Image, bool) {
	if imgs := BootsFor(boardName); len(imgs) > 0 {
		return imgs[0], true
	}
	return Image{}, false
}

// ForBootloader is the image built from the firmware a getvar
// version-bootloader names; an image with no Bootloader fits any.
func ForBootloader(imgs []Image, version string) (Image, bool) {
	version = strings.TrimSpace(version)
	for _, i := range imgs {
		if i.Bootloader == "" || i.Bootloader == version {
			return i, true
		}
	}
	return Image{}, false
}

// ForFirmware is the image built from the firmware ro.build.version.incremental
// names, such as LenovoCD-24502F_ROW_1.1.1.63_210609.
func ForFirmware(imgs []Image, incremental string) (Image, bool) {
	for _, i := range imgs {
		if i.Firmware == "" || strings.Contains(incremental, "_"+i.Firmware+"_") {
			return i, true
		}
	}
	return Image{}, false
}

// Firmwares names the firmware a board's images are built from.
func Firmwares(imgs []Image) string {
	var names []string
	for _, i := range imgs {
		if i.Firmware != "" {
			names = append(names, i.Firmware)
		}
	}
	return strings.Join(names, " or ")
}

// Fits says whether a device naming product can take the image.
func (i Image) Fits(product string) bool {
	product = strings.TrimSpace(product)
	if i.Product != "" {
		return product == i.Product
	}
	for _, other := range append([]Image{CubeBoot}, HeliosBoots...) {
		if other.Product != "" && other.Product == product {
			return false
		}
	}
	return true
}

func (i Image) Verify(from string, data []byte) error {
	if int64(len(data)) != i.Size {
		return fmt.Errorf("takeover: %s is %d bytes, want %d", from, len(data), i.Size)
	}
	if !bytes.HasPrefix(data, []byte(bootMagic)) {
		return fmt.Errorf("takeover: %s does not start with %q", from, bootMagic)
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != i.SHA256 {
		return fmt.Errorf("takeover: %s hashes to %s, want %s", from, got, i.SHA256)
	}
	return nil
}

const fetchTimeout = 5 * time.Minute

func (i Image) Resolve(ctx context.Context, progress func(float64)) ([]byte, string, error) {
	if i.URL == "" {
		return nil, "", fmt.Errorf(
			"takeover: no boot image is published, give one with --boot-image",
		)
	}
	data, err := i.download(ctx, progress)
	if err != nil {
		return nil, "", err
	}
	if err := i.Verify(i.URL, data); err != nil {
		return nil, "", err
	}
	return data, i.URL, nil
}

func (i Image) download(ctx context.Context, progress func(float64)) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, i.URL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("takeover: fetching %s: %w", i.URL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("takeover: fetching %s: %s", i.URL, resp.Status)
	}

	buf := make([]byte, 0, i.Size)
	body := io.LimitReader(resp.Body, i.Size+1)
	chunk := make([]byte, 64*1024)
	for {
		n, err := body.Read(chunk)
		if n > 0 {
			buf = append(buf, chunk[:n]...)
			if progress != nil && i.Size > 0 {
				progress(min(float64(len(buf))/float64(i.Size), 1))
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("takeover: fetching %s: %w", i.URL, err)
		}
	}
	return buf, nil
}
