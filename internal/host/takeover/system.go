package takeover

import (
	"fmt"
	"strings"

	"github.com/ygelfand/libcountertop/pkg/host/adb"

	"github.com/ygelfand/LANovo/internal/android/prop"
)

// Qualcomm's partition links, then MediaTek's.
var byNameDirs = []string{"/dev/block/bootdevice/by-name", "/dev/block/platform/bootdevice/by-name"}

func ByName(d *adb.Device) (string, error) {
	for _, dir := range byNameDirs {
		if _, err := d.Shell("ls -d " + dir); err == nil {
			return dir, nil
		}
	}
	return "", fmt.Errorf("no partition links in %s", strings.Join(byNameDirs, " or "))
}

// A system-as-root board carries the system image at /; a board with a standalone system partition mounts it at /system.
func systemMount(d *adb.Device) (string, error) {
	out, err := d.Shell("cat /proc/mounts")
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(out, "\n") {
		if fields := strings.Fields(line); len(fields) >= 2 && fields[1] == "/system" {
			return "/system", nil
		}
	}
	return "/", nil
}

// remount,rw succeeds and does nothing while the block device is BLKROSET; sysfs ro is 0444.
func Writable(d *adb.Device) (restore func() error, err error) {
	part, dynamic, err := systemPartition(d)
	if err != nil {
		return nil, err
	}

	mount, err := systemMount(d)
	if err != nil {
		return nil, err
	}

	if _, err := d.Shell("blockdev --setrw " + part); err != nil {
		return nil, fmt.Errorf("clearing the read-only flag on %s: %w", part, err)
	}
	if _, err := d.Shell("mount -o remount,rw " + mount); err != nil {
		return nil, fmt.Errorf("remounting %s read-write: %w", mount, err)
	}
	if rw, err := isWritable(d, mount); err != nil || !rw {
		return nil, fmt.Errorf("%s did not become writable", mount)
	}

	// A dynamic partition is built full: only ext4's reserve is free.
	var reserve *ext4Reserve
	if dynamic {
		reserve, err = releaseReserve(d, part)
		if err != nil {
			_, _ = d.Shell("mount -o remount,ro " + mount)
			_, _ = d.Shell("blockdev --setro " + part)
			return nil, err
		}
	}

	return func() error {
		// The remount can report busy while writes are outstanding.
		_, _ = d.Shell("sync")
		if reserve != nil {
			_, _ = d.Shell("echo " + reserve.value + " > " + reserve.path)
		}
		if _, err := d.Shell("mount -o remount,ro " + mount); err != nil {
			return fmt.Errorf("remounting %s read-only: %w", mount, err)
		}
		_, err := d.Shell("blockdev --setro " + part)
		return err
	}, nil
}

func isWritable(d *adb.Device, mount string) (bool, error) {
	out, err := d.Shell("grep -E ' " + mount + " ' /proc/mounts")
	if err != nil {
		return false, err
	}
	fields := strings.Fields(out)
	if len(fields) < 4 {
		return false, fmt.Errorf("unreadable mount line: %q", out)
	}
	return strings.HasPrefix(fields[3], "rw"), nil
}

// systemPartition is the system block device, and whether it is a dynamic
// partition: a device-mapper volume in super with no by-name link of its own.
func systemPartition(d *adb.Device) (string, bool, error) {
	slot, err := d.Getprop(prop.SlotSuffix)
	if err != nil {
		return "", false, err
	}
	if dir, err := ByName(d); err == nil {
		part := dir + "/system" + slot
		if _, err := d.Shell("ls " + part); err == nil {
			return part, false, nil
		}
	}
	part := "/dev/block/mapper/system" + slot
	if _, err := d.Shell("ls " + part); err == nil {
		return part, true, nil
	}
	return "", false, fmt.Errorf("no system%s partition, by name or in super", slot)
}

type ext4Reserve struct{ path, value string }

// releaseReserve sets the ext4 reserve of the filesystem on part to nothing
// and returns what it was.
func releaseReserve(d *adb.Device, part string) (*ext4Reserve, error) {
	dev, err := d.Shell("basename $(readlink -f " + part + ")")
	if err != nil {
		return nil, fmt.Errorf("resolving %s: %w", part, err)
	}
	path := "/sys/fs/ext4/" + strings.TrimSpace(dev) + "/reserved_clusters"
	value, err := d.Shell("cat " + path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	r := &ext4Reserve{path: path, value: strings.TrimSpace(value)}
	if _, err := d.Shell("echo 0 > " + path); err != nil {
		return nil, fmt.Errorf("releasing %s: %w", path, err)
	}
	return r, nil
}
