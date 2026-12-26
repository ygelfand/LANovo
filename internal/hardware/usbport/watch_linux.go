package usbport

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"
)

const (
	kernelEvents = 1
	eventMost    = 16 << 10
)

func (p Port) Watch(ctx context.Context, changed func()) error {
	fd, err := syscall.Socket(
		syscall.AF_NETLINK,
		syscall.SOCK_RAW|syscall.SOCK_CLOEXEC|syscall.SOCK_NONBLOCK,
		syscall.NETLINK_KOBJECT_UEVENT,
	)
	if err != nil {
		return fmt.Errorf("usb port: events: %w", err)
	}
	f := os.NewFile(uintptr(fd), "uevents")
	defer f.Close()
	at := &syscall.SockaddrNetlink{Family: syscall.AF_NETLINK, Groups: kernelEvents}
	if err := syscall.Bind(fd, at); err != nil {
		return fmt.Errorf("usb port: events: %w", err)
	}
	stop := context.AfterFunc(ctx, func() { _ = f.Close() })
	defer stop()

	changed()
	buf := make([]byte, eventMost)
	for {
		n, err := f.Read(buf)
		switch {
		case ctx.Err() != nil:
			return nil
		case errors.Is(err, syscall.ENOBUFS):
			changed()
		case err != nil:
			return fmt.Errorf("usb port: events: %w", err)
		case stateChange(buf[:n]):
			changed()
		}
	}
}
