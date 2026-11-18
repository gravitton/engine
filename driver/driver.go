package driver

import geom "github.com/gravitton/geometry"

// Driver is the frame loop of one window.
type Driver interface {
	// Features returns what the driver provides beyond the contract, the same for its
	// lifetime.
	Features() Features
	// Run opens the window of config and calls handler.Frame once per display frame until Frame
	// returns an error. An ErrQuit ends Run with nil; any other error is returned as it is, as
	// is a failure of the driver. A request to close the window arrives as Input.Close and
	// closes nothing by itself.
	Run(config Config, handler Handler) error
}

// Handler is what a driver runs: the game, as a driver sees it.
type Handler interface {
	// Frame reads the input of one display frame and fills frame with what to present. It
	// returns ErrQuit, possibly wrapped, to end the loop.
	Frame(input *Input, frame *Frame) error
}

// Features is what a driver provides beyond the contract. A driver without one ignores what
// asks for it.
type Features struct {
	// Capture is whether the driver answers Frame.Capture.
	Capture bool
}

// Config is the window a driver opens. Its zero value is an untitled window of the default size.
type Config struct {
	// Title is the title of the window, none when empty.
	Title string
	// Size is the size of the window in device-independent pixels, the default when either side
	// is not positive.
	Size geom.Size[int]
}

// WindowSize returns the size of the window in device-independent pixels: Size, or 640 by 360
// when either side is not positive.
func (c Config) WindowSize() geom.Size[int] {
	if !c.Size.IsPositive() {
		return geom.Sz(640, 360)
	}

	return c.Size
}
