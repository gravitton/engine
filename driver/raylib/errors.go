package raylib

import "github.com/gravitton/errors"

var (
	// ErrNoWindow is returned by Driver.Run when the window cannot be opened, as on a machine with
	// no display.
	ErrNoWindow = errors.Sentinel("raylib: the window could not be opened")
)
