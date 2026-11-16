package raylib

import "errors"

var (
	// ErrWindow is returned by Driver.Run when the window cannot be opened, as on a machine with
	// no display.
	ErrWindow = errors.New("raylib: the window could not be opened")
)
