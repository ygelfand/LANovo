package takeover

import (
	"strings"

	"github.com/ygelfand/libcountertop/pkg/host/adb"
)

// Some Smart Clock 2s leave the factory with adb locked in proinfo. Their init
// then turns ro.debuggable back off after the debug ramdisk turns it on, and
// sets this property (spelled so) to none. Only the LANovo image, permissive,
// lets shell read it.
const adbLockMark = "persit.sys.usb.config"

const ProinfoGuide = unlockGuide + "#adb-locked-at-the-factory"

// ADBLocked says whether a clock up on its LANovo image had adb locked by its
// proinfo, so root adb can't work.
func ADBLocked(d *adb.Device) bool {
	mark, _ := d.Getprop(adbLockMark)
	debuggable, _ := d.Getprop("ro.debuggable")
	return adbLocked(mark, debuggable)
}

func adbLocked(mark, debuggable string) bool {
	return strings.TrimSpace(mark) == "none" && strings.TrimSpace(debuggable) != "1"
}
