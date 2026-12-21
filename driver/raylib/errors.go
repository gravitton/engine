package raylib

import "github.com/gravitton/errors"

var (
	// ErrNoWindow is returned by Driver.Run when the window cannot be opened, as on a machine with
	// no display.
	ErrNoWindow = errors.Sentinel("raylib: window not opened")
	// ErrNoShader is returned by Driver.Run when the shader of the driver does not compile for the
	// OpenGL raylib was built for.
	ErrNoShader = errors.Sentinel("raylib: shader not compiled")
)
