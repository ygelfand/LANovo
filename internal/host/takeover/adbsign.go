package takeover

import (
	"strings"

	"github.com/ygelfand/libcountertop/pkg/host/adb"
)

// A Smart Clock 2 with adb locked in proinfo sets this property, spelled so, to none.
const adbLockMark = "persit.sys.usb.config"

const ProinfoGuide = unlockGuide + "#adb-locked-at-the-factory"

func ADBLocked(d *adb.Device) bool {
	mark, _ := d.Getprop(adbLockMark)
	debuggable, _ := d.Getprop("ro.debuggable")
	return adbLocked(mark, debuggable)
}

func adbLocked(mark, debuggable string) bool {
	return strings.TrimSpace(mark) == "none" && strings.TrimSpace(debuggable) != "1"
}
