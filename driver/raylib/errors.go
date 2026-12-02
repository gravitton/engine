package raylib

import "github.com/gravitton/errors"

var (
	// ErrWindow is returned by Driver.Run when the window cannot be opened, as on a machine with
	// no display.
	ErrWindow = errors.Sentinel("raylib: the window could not be opened")
)
