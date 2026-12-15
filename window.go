package engine

import "github.com/gravitton/engine/driver"

// Window is what a game asks of the window the driver opened: a service of the engine, for a
// setting of the game. A driver without Features.Fullscreen keeps the window as it is.
type Window struct {
	fullscreen bool
}

// SetFullscreen asks for the window to fill its display, or to be a window again where false, from
// the next frame on.
func (w *Window) SetFullscreen(fullscreen bool) {
	w.fullscreen = fullscreen
}

// IsFullscreen reports whether the game asked for the window to fill its display.
func (w *Window) IsFullscreen() bool {
	return w.fullscreen
}

// request asks the frame for the window the game asked for.
func (w *Window) request(frame *driver.Frame) {
	frame.Fullscreen = w.fullscreen
}
