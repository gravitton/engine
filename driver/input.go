package driver

// Input is the state of the window at one display frame: a snapshot, not an event stream, so it
// can be recorded as it is.
type Input struct {
	// Close is set while the user asks to close the window. The driver forwards the request
	// instead of acting on it: the window stays open until the handler returns ErrQuit.
	Close bool
}
