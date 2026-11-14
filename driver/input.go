package driver

import geom "github.com/gravitton/geometry"

// Input is the state of the window at one display frame: a snapshot, not an event stream, so it
// can be recorded as it is.
type Input struct {
	// Window is the state of the window.
	Window Window
	// Close is set while the user asks to close the window. The driver forwards the request
	// instead of acting on it: the window stays open until the handler returns ErrQuit.
	Close bool
}

// Window is the state of the window at one display frame.
type Window struct {
	// Size is the size of the screen in pixels, the space of every Vertex position.
	Size geom.Size[int]
}
