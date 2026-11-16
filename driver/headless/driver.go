package headless

import (
	"errors"
	"time"

	"github.com/gravitton/engine/driver"
)

// Driver is a driver whose frames run when asked. Its fields are what the handler sees and what
// it presented; a test changes and reads them between frames. The zero value is ready to use, its
// frames taking no time on a screen of no pixels.
type Driver struct {
	// Input is given to every following frame, with the capture the driver fills in.
	Input driver.Input
	// Frame is what the handler filled on the last frame.
	Frame driver.Frame

	renderer renderer
}

// New returns a headless driver whose every frame lasts a sixtieth of a second.
func New() *Driver {
	return &Driver{Input: driver.Input{Elapsed: time.Second / 60}}
}

// Features returns the capture, drawn in software on a screen of the size of Input.Screen.
func (d *Driver) Features() driver.Features {
	return driver.Features{Capture: true}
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

// frame runs one frame of the handler and presents it.
func (d *Driver) frame(handler driver.Handler) error {
	if err := handler.Frame(&d.Input, &d.Frame); err != nil {
		return err
	}
	d.renderer.apply(&d.Frame)
	d.renderer.draw(&d.Frame, d.Input.Screen, &d.Input.Capture)

	return nil
}
