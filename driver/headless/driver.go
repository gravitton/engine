package headless

import (
	"slices"
	"time"

	"github.com/gravitton/engine/driver"
	"github.com/gravitton/errors"
)

// Driver is a driver whose frames run when asked. Its fields are what the handler sees and what
// it presented; a test changes and reads them between frames. The zero value is ready to use, its
// frames taking no time on a screen of no pixels.
type Driver struct {
	// Input is given to every following frame, with the screenshot the driver fills in, and its
	// audio, heard for a handler that is a driver.Mixer.
	Input driver.Input
	// Frame is what the handler filled on the last frame.
	Frame driver.Frame
	// Samples are what a handler that is a driver.Mixer mixed after the last frame, as long as
	// the frame lasted, empty for any other handler.
	Samples []float32

	renderer renderer
	owed     time.Duration
}

// New returns a headless driver whose every frame lasts a sixtieth of a second.
func New() *Driver {
	return &Driver{Input: driver.Input{Elapsed: time.Second / 60}}
}

// Features returns the screenshot, drawn in software on a screen of the size of Input.Screen, the
// audio, mixed after every frame on the goroutine that runs it, and the gamepads and the text the
// caller sets in Input.
func (d *Driver) Features() driver.Features {
	return driver.Features{
		Capture:  true,
		Audio:    true,
		Gamepads: true,
		Text:     true,
	}
}

// Run runs frames until the handler returns an error, and returns nil for an ErrQuit and any
// other error as it is. A handler that never quits runs forever. Config opens no window.
func (d *Driver) Run(_ driver.Config, handler driver.Handler) error {
	for {
		if err := d.frame(handler); err != nil {
			if errors.Is(err, driver.ErrQuit) {
				return nil
			}

			return err
		}
	}
}

// Step runs the given number of frames and returns the first error of the handler, ErrQuit
// included, after which no further frame runs.
func (d *Driver) Step(handler driver.Handler, frames int) error {
	for range frames {
		if err := d.frame(handler); err != nil {
			return err
		}
	}

	return nil
}

// frame runs one frame of the handler, presents it, lets go of what it frees and mixes the sound
// it lasted.
func (d *Driver) frame(handler driver.Handler) error {
	_, d.Input.Audio = handler.(driver.Mixer)
	if err := handler.Frame(&d.Input, &d.Frame); err != nil {
		return err
	}
	d.renderer.apply(&d.Frame)
	d.renderer.draw(&d.Frame, d.Input.Screen, &d.Input.Screenshot)
	d.renderer.release(&d.Frame)
	d.mix(handler)

	return nil
}

// mix fills the samples with the sample frames of the elapsed time from the handler, if it is a
// mixer, none for a negative time. The time short of a whole sample frame is owed to the next
// frame, so frames of any length mix as many sample frames as the time they add up to.
func (d *Driver) mix(handler driver.Handler) {
	d.Samples = d.Samples[:0]
	mixer, ok := handler.(driver.Mixer)
	if !ok {
		return
	}

	d.owed += max(0, d.Input.Elapsed) * driver.SampleRate
	frames := int(d.owed / time.Second)
	d.owed %= time.Second
	if frames == 0 {
		return
	}

	d.Samples = slices.Grow(d.Samples, 2*frames)[:2*frames]
	mixer.Mix(d.Samples)
}
