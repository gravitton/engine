package engine

import "github.com/gravitton/engine/driver"

// Window is what a game asks of the window the driver opened: a service of the engine, for a
// setting of the game. A driver without Features.Fullscreen keeps the window as it is, and one
// without Features.CursorHidden the cursor shown.
type Window struct {
	fullscreen   bool
	cursorHidden bool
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

// SetCursorHidden asks for the cursor to be hidden over the window, for a game that draws its own
// or aims by something else, or to be shown again where false, from the next frame on. The state of
// input tells where it is all the same.
func (w *Window) SetCursorHidden(hidden bool) {
	w.cursorHidden = hidden
}

// IsCursorHidden reports whether the game asked for the cursor to be hidden.
func (w *Window) IsCursorHidden() bool {
	return w.cursorHidden
}

// request asks the frame for the window and the cursor the game asked for.
func (w *Window) request(frame *driver.Frame) {
	frame.Fullscreen, frame.CursorHidden = w.fullscreen, w.cursorHidden
}
