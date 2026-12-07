package driver

import (
	"time"

	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// Input is the state of the window and its devices at one display frame: a snapshot, not an event
// stream, so it can be recorded as it is.
type Input struct {
	// Elapsed is the time since the previous display frame, zero on the first.
	Elapsed time.Duration
	// Screen is the size of the screen in pixels, the space of every Vertex position.
	Screen geom.Size[int]
	// Scale is how many pixels of the screen a point spans, the device-independent pixel the size
	// of the window is given in, taken as one where it is not positive.
	Scale float64

	// Keys are the keys held.
	Keys input.Set[input.Key]
	// MouseButtons are the mouse buttons held.
	MouseButtons input.Set[input.MouseButton]
	// Cursor is where the cursor is, in pixels of the screen, outside it while the cursor is
	// outside the window.
	Cursor geom.Point[float64]
	// Wheel is how far the wheel scrolled since the previous display frame, in notches, fractional
	// on a trackpad, with positive Y scrolling up and positive X scrolling left.
	Wheel geom.Vector[float64]

	// Close is set while the user asks to close the window. The driver forwards the request
	// instead of acting on it: the window stays open until the handler returns ErrQuit.
	Close bool

	// Screenshot is the screen the Frame.Capture of the previous frame asked for, empty when it
	// asked for none. It is borrowed until Handler.Frame returns.
	Screenshot Screenshot
}

// Screenshot is the pixels of the screen after the draws of a frame. Their alpha is the driver's
// own, since no window shows it.
type Screenshot struct {
	// Size is the size of the screen in pixels.
	Size geom.Size[int]
	// Pixels are premultiplied RGBA, four bytes per pixel, rows tightly packed from the top one, so
	// their length is four times the area of the screen.
	Pixels []byte
}
