//go:build !linux

package usbport

import (
	"context"
	"errors"
)

func (p Port) Watch(context.Context, func()) error {
	return errors.New("usb port: events need linux")
}
