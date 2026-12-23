package driver

import (
	"image"

	geom "github.com/gravitton/geometry"
)

// SampleRate is the number of sample frames a second of every audio stream, one sample per
// channel each.
const SampleRate = 48000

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

// Mixer is a Handler that sounds. A driver with Features.Audio plays it while Run runs, pulling
// it on a goroutine of its own, and stops before Run returns; where it finds no device to play it
// on, it runs the handler silent and says so in Input.Audio. Any other driver never calls it.
type Mixer interface {
	Handler
	// Mix fills every sample with the next sound of the handler, interleaved stereo, left then
	// right, at SampleRate, each in [-1, 1]. It is given an even number of samples, never none,
	// and may run while Frame runs, but never while another Mix does.
	Mix(samples []float32)
}

// Features is what a driver provides beyond the contract. A driver without one ignores what
// asks for it.
type Features struct {
	// Capture is whether the driver answers Frame.Capture.
	Capture bool
	// Audio is whether the driver plays a Handler that is a Mixer.
	Audio bool
	// Gamepads is whether the driver reports the gamepads in Input.Gamepads.
	Gamepads bool
	// Text is whether the driver reports the text typed in Input.Text.
	Text bool
	// Fullscreen is whether the driver answers Frame.Fullscreen.
	Fullscreen bool
	// CursorHidden is whether the driver answers Frame.CursorHidden.
	CursorHidden bool
}

// Config is the window a driver opens. Its zero value is an untitled window of the default size.
type Config struct {
	// Title is the title of the window, none when empty.
	Title string
	// Size is the size of the window in device-independent pixels, the default when either side
	// is not positive.
	Size geom.Size[int]
	// Icon is the icon of the window at the sizes given, of which the system picks the nearest to
	// what it shows, none when empty. A system that takes the icon from the application, as macOS
	// does from its bundle, ignores it.
	Icon []image.Image
}

// WindowSize returns the size of the window in device-independent pixels: Size, or 640 by 360
// when either side is not positive.
func (c Config) WindowSize() geom.Size[int] {
	if !c.Size.IsPositive() {
		return geom.Sz(640, 360)
	}

	return c.Size
}
