package lanovo

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"github.com/ygelfand/libcountertop/pkg/host/adb"
	"github.com/ygelfand/libcountertop/pkg/host/fastboot"
	"github.com/ygelfand/libcountertop/pkg/host/prompt"

	"github.com/ygelfand/LANovo/internal/host/takeover"
)

// bootTakeover flashes a board's published image from fastboot before the
// install, for a board that has no root adb until it is flashed.
func bootTakeover(ctx context.Context, out io.Writer, name, bootImage string, yes bool) error {
	imgs := takeover.BootsFor(name)
	if len(imgs) == 0 {
		return nil
	}
	if imgs[0].Recovery {
		return cubeTakeover(ctx, out, name, imgs[0], bootImage, yes)
	}
	return flashBoot(ctx, out, name, imgs, bootImage, yes)
}

func cubeTakeover(
	ctx context.Context,
	out io.Writer,
	name string,
	img takeover.Image,
	bootImage string,
	yes bool,
) error {
	clock, err := enterRecovery(ctx, out, name, img, bootImage, yes)
	if err != nil {
		return err
	}
	serial = clock.Serial()
	fmt.Fprintf(out, "  %-18s %s\n", "recovery", styleDone.Render(clock.Serial()+" up"))

	res, err := takeover.PrepareRecovery(clock)
	for _, s := range res.Steps {
		fmt.Fprintf(out, "  %-18s %s\n", s.What, styleDetail.Render(s.Note))
	}
	if err != nil {
		return err
	}

	fmt.Fprintf(out, "  %-18s %s\n", "rebooting", styleDetail.Render("into Android"))
	if err := clock.Reboot(""); err != nil {
		return err
	}
	if err := clock.Wait(ctx, adb.StateOnline); err != nil {
		return err
	}
	fmt.Fprintf(out, "  %-18s %s\n", "android", styleDone.Render("up with adb"))
	return nil
}

func enterRecovery(
	ctx context.Context,
	out io.Writer,
	name string,
	img takeover.Image,
	bootImage string,
	yes bool,
) (*adb.Device, error) {
	image, err := bootImageFor(ctx, out, name, img, bootImage)
	if err != nil {
		return nil, err
	}
	fb, _, err := readyFastboot(ctx, out, name, []takeover.Image{img}, img.Fastboot, true, yes)
	if err != nil {
		return nil, err
	}
	clock := fb.Serial()

	part, err := takeover.FlashRecovery(ctx, fb, image)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(
		out,
		"  %-18s %s\n",
		"flashed",
		styleDone.Render(clock+" "+part+", rebooting to recovery"),
	)

	return waitForRecovery(ctx, clock)
}

// flashBoot writes the image for the board's firmware with verified boot off,
// and waits for Android to come back with root adb.
func flashBoot(
	ctx context.Context,
	out io.Writer,
	name string,
	imgs []takeover.Image,
	bootImage string,
	yes bool,
) error {
	// A board already on adb (a reinstall) goes to fastboot by itself, once
	// its image is fetched.
	hint, ask := imgs[0].Fastboot, true
	var img takeover.Image
	var image []byte
	d, err := boardOnAdb(name, imgs[0])
	if err != nil {
		return err
	}
	if d != nil {
		img, image, err = imageOnAdb(ctx, out, d, name, imgs, bootImage)
		if err != nil {
			return err
		}
		if err := confirmCube(ctx, out, d.Serial(), yes, "Flash %s?"); err != nil {
			return err
		}
		ask = false
		fmt.Fprintf(out, "  %-18s %s\n", "fastboot", styleDetail.Render("rebooting "+d.Serial()))
		if err := d.Reboot("bootloader"); err != nil {
			return err
		}
		hint = ""
	}
	fb, picked, err := readyFastboot(ctx, out, name, imgs, hint, ask, yes)
	if err != nil {
		return err
	}
	switch {
	case image == nil:
		if image, err = bootImageFor(ctx, out, name, picked, bootImage); err != nil {
			return err
		}
	case picked.SHA256 != img.SHA256:
		return fmt.Errorf("%s's bootloader is from firmware %s, but Android is %s",
			fb.Serial(), picked.Firmware, img.Firmware)
	}
	clock := fb.Serial()
	if err := takeover.FlashBoot(ctx, fb, image); err != nil {
		return err
	}
	serial = clock
	fmt.Fprintf(out, "  %-18s %s\n", "flashed",
		styleDone.Render(clock+" boot and vbmeta, rebooting"))

	d, err = waitForAdb(ctx, clock)
	if err != nil {
		return err
	}
	// Android finishes booting, or, on a reinstall, lanovod takes over from it
	// and sys.boot_completed never comes.
	if err := waitSettled(ctx, d); err != nil {
		return err
	}
	if takeover.ADBLocked(d) {
		return fmt.Errorf("%s has adb locked in its proinfo, so it can't have root adb; "+
			"clear it with mtkclient: %s", clock, takeover.ProinfoGuide)
	}
	fmt.Fprintf(out, "  %-18s %s\n", "android", styleDone.Render("up with adb"))
	return nil
}

// imageOnAdb fetches the image for the firmware Android on d runs.
func imageOnAdb(
	ctx context.Context,
	out io.Writer,
	d *adb.Device,
	name string,
	imgs []takeover.Image,
	bootImage string,
) (takeover.Image, []byte, error) {
	incremental, err := d.Getprop("ro.build.version.incremental")
	if err != nil {
		return takeover.Image{}, nil, err
	}
	img, ok := takeover.ForFirmware(imgs, incremental)
	if !ok {
		return takeover.Image{}, nil, fmt.Errorf("%s runs %s; LANovo's %s images are for %s",
			d.Serial(), strings.TrimSpace(incremental), name, takeover.Firmwares(imgs))
	}
	image, err := bootImageFor(ctx, out, name, img, bootImage)
	return img, image, err
}

// boardOnAdb is the board the image is for when it is on adb over USB, as
// fastboot needs: the --serial one, which must be that board, or else the one
// such board attached. nil means a first install, from fastboot.
func boardOnAdb(name string, img takeover.Image) (*adb.Device, error) {
	if serial != "" {
		if overNetwork(serial) {
			return nil, fmt.Errorf("%s is on adb over the network; flashing needs the %s on USB",
				serial, name)
		}
		d, err := adb.Attach(serial)
		if err != nil {
			return nil, nil
		}
		product, err := d.Getprop("ro.product.device")
		if err != nil {
			return nil, err
		}
		if !img.Fits(product) {
			return nil, fmt.Errorf("%s is a %s, not a %s", d.Serial(), product, name)
		}
		return d, nil
	}

	infos, err := adb.List()
	if err != nil {
		return nil, err
	}
	var fits []string
	for _, i := range infos {
		if overNetwork(i.Serial) {
			continue
		}
		if img.Product != "" && i.Product == img.Product ||
			img.Product == "" && img.Fits(i.Product) {
			fits = append(fits, i.Serial)
		}
	}
	switch len(fits) {
	case 0:
		return nil, nil
	case 1:
		return adb.Attach(fits[0])
	}
	return nil, fmt.Errorf("%d %s boards on adb, name one with --serial: %s",
		len(fits), name, strings.Join(fits, ", "))
}

// overNetwork is an adb serial for a device on TCP or wireless debugging.
func overNetwork(serial string) bool {
	return strings.Contains(serial, ":") || strings.Contains(serial, "._adb-tls-")
}

// readyFastboot waits for the board in fastboot, checks it is the board and
// its bootloader is unlocked, and asks unless that was asked on adb.
func readyFastboot(
	ctx context.Context,
	out io.Writer,
	name string,
	imgs []takeover.Image,
	hint string,
	ask, yes bool,
) (*fastboot.Device, takeover.Image, error) {
	if hint != "" {
		fmt.Fprintf(out, "  %s\n", styleDetail.Render(hint))
	}
	fb, err := fastboot.WaitForDevice(ctx, serial)
	if err != nil {
		return nil, takeover.Image{}, err
	}

	checks, img, err := takeover.FastbootChecks(fb, name, imgs)
	if err != nil {
		return nil, takeover.Image{}, err
	}
	if blocked := takeover.BlockedExcept(checks); len(blocked) > 0 {
		for _, c := range blocked {
			fmt.Fprintf(out, "  %-18s %s  %s\n", c.Name, c.Got, styleDetail.Render(c.Fix))
		}
		return nil, takeover.Image{}, fmt.Errorf("the bootloader is not ready")
	}

	if ask {
		if err := confirmCube(ctx, out, fb.Serial(), yes, "Flash %s?"); err != nil {
			return nil, takeover.Image{}, err
		}
	}
	return fb, img, nil
}

// bootImageFor fetches and verifies the image before anything is rebooted.
func bootImageFor(
	ctx context.Context,
	out io.Writer,
	name string,
	img takeover.Image,
	bootImage string,
) ([]byte, error) {
	image, from, err := resolveBootImage(ctx, out, name, img, bootImage)
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(out, "  %-18s %s\n", "boot image", styleDetail.Render(from))
	return image, nil
}

func confirmCube(ctx context.Context, out io.Writer, serial string, yes bool, format string) error {
	msg := fmt.Sprintf(format, serial)
	if yes || !prompt.IsTerminal() {
		fmt.Fprintf(out, "%s\n", styleTitle.Render(msg))
		return nil
	}
	ok, err := prompt.Confirm(ctx, out, msg)
	if err != nil {
		return err
	}
	if !ok {
		return prompt.ErrCanceled
	}
	return nil
}

func resolveBootImage(
	ctx context.Context,
	out io.Writer,
	name string,
	img takeover.Image,
	path string,
) ([]byte, string, error) {
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, "", err
		}
		if err := img.Verify(path, data); err != nil {
			return nil, "", err
		}
		return data, path, nil
	}

	title := fmt.Sprintf("Fetching the %s boot image (%.1f MB)", name, float64(img.Size)/(1<<20))
	return fetchImage(ctx, out, title, img.Resolve)
}

func fetchImage(ctx context.Context, out io.Writer, title string,
	resolve func(context.Context, func(float64)) ([]byte, string, error),
) ([]byte, string, error) {
	if !prompt.IsTerminal() {
		fmt.Fprintln(out, title)
		var last int
		return resolve(ctx, func(f float64) {
			if pct := int(f * 100); pct >= last+10 {
				last = pct
				fmt.Fprintf(out, "  %d%%\n", pct)
			}
		})
	}

	m := &fetchModel{
		title: title,
		bar:   progress.New(progress.WithDefaultBlend(), progress.WithWidth(barWidth)),
	}
	prog := tea.NewProgram(m, tea.WithContext(ctx), tea.WithOutput(out))

	go func() {
		data, from, err := resolve(ctx, func(f float64) { prog.Send(fetchAt(f)) })
		prog.Send(fetchDone{data: data, from: from, err: err})
	}()

	final, err := prog.Run()
	if err != nil {
		return nil, "", err
	}
	done := final.(*fetchModel)
	return done.data, done.from, done.err
}

type (
	fetchAt   float64
	fetchDone struct {
		data []byte
		from string
		err  error
	}
)

const barWidth = 40

type fetchModel struct {
	title string
	bar   progress.Model
	at    float64

	data []byte
	from string
	err  error
}

func (m *fetchModel) Init() tea.Cmd { return nil }

func (m *fetchModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case fetchAt:
		m.at = float64(msg)
		return m, nil
	case fetchDone:
		m.data, m.from, m.err = msg.data, msg.from, msg.err
		return m, tea.Quit
	case tea.WindowSizeMsg:
		m.bar.SetWidth(min(barWidth, max(msg.Width-10, 10)))
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			m.err = prompt.ErrCanceled
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *fetchModel) View() tea.View {
	return tea.NewView(styleTitle.Render(m.title) + "\n\n  " + m.bar.ViewAs(m.at) + "\n")
}

func waitForAdb(ctx context.Context, serial string) (*adb.Device, error) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		if d, err := adb.Attach(serial); err == nil {
			return d, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-tick.C:
		}
	}
}

func waitSettled(ctx context.Context, d *adb.Device) error {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		if done, _ := d.Getprop("sys.boot_completed"); done == "1" {
			return nil
		}
		if state, _ := d.Getprop("init.svc.lanovod"); state == "running" {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s did not finish booting: %w", d.Serial(), ctx.Err())
		case <-tick.C:
		}
	}
}

func waitForRecovery(ctx context.Context, serial string) (*adb.Device, error) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		if d, err := adb.AttachAny(serial); err == nil {
			if rec, _ := d.InRecovery(); rec {
				return d, nil
			}
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-tick.C:
		}
	}
}
