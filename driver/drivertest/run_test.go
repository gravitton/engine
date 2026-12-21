package drivertest_test

import (
	"fmt"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/drivertest"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

func TestRun(t *testing.T) {
	t.Setenv(drivertest.SkipVariable, "")

	t.Run("passes a driver that keeps the contract", func(t *testing.T) {
		r := report(drivertest.Run(screen(128)))

		assert.Empty(t, r.fatal)
		assert.Empty(t, r.errors)
	})
	t.Run("skips while the variable is set", func(t *testing.T) {
		t.Setenv(drivertest.SkipVariable, "1")

		assert.Equal(t, report(drivertest.Run(screen(128))).skipped, "drivertest: DRIVERTEST_SKIP is set")
	})
	t.Run("fails a driver that does not capture", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{}))

		assert.Equal(t, r.fatal, "drivertest: the driver does not capture, so nothing it draws can be checked")
	})
	t.Run("fails a driver that stops before the last case", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{capture: true, frames: 3}))

		assert.Equal(t, r.fatal, "drivertest: the driver stopped after 1 of 29 cases")
	})
	t.Run("fails a driver that runs frames after the handler quit", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{capture: true, late: 2}))

		assert.Equal(t, r.fatal, "drivertest: the driver ran 2 frames after the handler quit")
	})
	t.Run("fails with the error of the driver", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{capture: true, err: errors.New("no display")}))

		assert.Equal(t, r.fatal, "no display")
	})
	t.Run("fails every case whose screenshot does not arrive", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{capture: true, frame: func(frame *driver.Frame) {
			frame.Capture = false
		}}))

		assert.Length(t, r.errors, 29)
		assert.Equal(t, r.errors[0], "clears fill the whole screen in order: the screenshot asked for did not arrive with the next frame")
	})
	t.Run("fails a screenshot of another size than the screen", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{capture: true, input: func(input *driver.Input) {
			input.Screenshot.Size = geom.Sz(1, 1)
		}}))

		assert.Equal(t, r.errors[0], "clears fill the whole screen in order: the screenshot is of 1x1, not of the screen of 128x128")
	})
	t.Run("fails a screenshot of fewer bytes than its size", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{capture: true, input: func(input *driver.Input) {
			input.Screenshot.Pixels = input.Screenshot.Pixels[:min(4, len(input.Screenshot.Pixels))]
		}}))

		assert.Equal(t, r.errors[0], "clears fill the whole screen in order: the screenshot of 128x128 holds 4 bytes, not 65536")
	})
	t.Run("fails a screen too small for the cases", func(t *testing.T) {
		r := report(drivertest.Run(screen(32)))

		assert.Equal(t, r.errors[0], "clears fill the whole screen in order: the screen of 32x32 is smaller than the 64 by 64 pixels the cases draw in")
	})
	t.Run("passes a screen of the window at the scale", func(t *testing.T) {
		d := screen(256)
		d.Input.Scale = 2

		assert.Empty(t, report(drivertest.Run(d)).errors)
	})
	t.Run("fails a screen that is not the window at the scale", func(t *testing.T) {
		d := screen(128)
		d.Input.Scale = 2

		assert.Equal(t, report(drivertest.Run(d)).errors[0], "clears fill the whole screen in order: the screen of 128x128 is not the window at the scale of 2, 256x256")
	})
	t.Run("fails every pixel that is not what the contract says", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{capture: true, frame: func(frame *driver.Frame) {
			frame.Draws = frame.Draws[:0]
		}}))

		assert.Contains(t, r.errors, "both windings are drawn: counter-clockwise: the pixel (40, 8) is {0 0 0 0}, not the color of {0 255 0 255}")
		assert.NotContains(t, r.errors, "both windings are drawn: clockwise: the pixel (8, 8) is {0 0 0 0}, not the color of {0 0 0 255}")
	})
	t.Run("passes a driver with audio that mixes in whole sample frames", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{capture: true, audio: true, mix: 2}))

		assert.Empty(t, r.errors)
	})
	t.Run("passes a driver with audio that starts mixing after the cases", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{capture: true, audio: true, mix: 2, quiet: 100}))

		assert.Empty(t, r.errors)
	})
	t.Run("fails a driver with audio that never mixes", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{capture: true, audio: true}))

		assert.Equal(t, r.errors, []string{"a driver with audio mixes the handler it runs: the handler was never mixed while the cases ran or in the 5s after them"})
	})
	t.Run("fails a driver with audio that mixes no whole sample frames", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{capture: true, audio: true, mix: 3}))

		assert.Equal(t, r.errors, []string{"a driver with audio mixes the handler it runs: 36 of 36 mixes were given an odd number of samples or none"})
	})
	t.Run("checks no audio of a driver without it", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{capture: true, mix: 3}))

		assert.Empty(t, r.errors)
	})
	t.Run("passes a driver with audio that says its sound is silent and never mixes", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{capture: true, audio: true, silent: true}))

		assert.Empty(t, r.errors)
	})
	t.Run("fails a driver with audio that mixes a handler it says is silent", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{capture: true, audio: true, silent: true, mix: 2}))

		assert.Length(t, r.errors, 1)
		assert.Contains(t, r.errors[0], "a driver with audio that says its sound is silent never mixes the handler: the handler was mixed")
	})
	t.Run("fails a driver without audio that says its sound is heard", func(t *testing.T) {
		r := report(drivertest.Run(&faulty{capture: true, input: func(input *driver.Input) {
			input.Audio = true
		}}))

		assert.Equal(t, r.errors, []string{"a driver without audio says its sound is silent: a frame said the sound is heard"})
	})
}

func TestPending(t *testing.T) {
	r := report(drivertest.Pending())

	assert.Equal(t, r.fatal, "drivertest: the suite did not run; call Run from TestMain")
}

// screen returns a headless driver of New with a square screen of the side.
func screen(side int) *headless.Driver {
	d := headless.New()
	d.Input.Screen = geom.Sz(side, side)

	return d
}

// reporter is a test that keeps what an outcome reports to it.
type reporter struct {
	testing.TB
	skipped string
	fatal   string
	errors  []string
}

func (r *reporter) Helper() {
}

func (r *reporter) Skipf(format string, args ...any) {
	r.skipped = fmt.Sprintf(format, args...)
}

func (r *reporter) Fatal(args ...any) {
	r.fatal = fmt.Sprint(args...)
}

func (r *reporter) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

// report returns what the outcome reports.
func report(outcome drivertest.Outcome) *reporter {
	r := &reporter{}
	outcome.Report(r)

	return r
}

// faulted is the handler of a faulty driver, counting the frames it ran.
type faulted struct {
	handler driver.Handler
	faulty  *faulty
	frames  int
}

func (f *faulted) Frame(input *driver.Input, frame *driver.Frame) error {
	input.Audio = f.faulty.audio && !f.faulty.silent
	if f.faulty.input != nil {
		f.faulty.input(input)
	}
	err := f.handler.Frame(input, frame)
	if f.faulty.frame != nil {
		f.faulty.frame(frame)
	}
	f.frames++
	if f.faulty.mix > 0 && f.frames > f.faulty.quiet {
		f.handler.(driver.Mixer).Mix(make([]float32, f.faulty.mix))
	}

	return err
}

// faulty is a headless driver with a screen of 128 by 128 pixels, its screenshot as given, that
// changes the input of every frame before the handler reads it and the frame after the handler
// fills it, mixes the handler in the number of samples after every frame but its quiet first ones
// when given one, and stops after a number of frames when given one, runs a number of frames after
// the handler quit, or fails with its error. Its audio is the feature it reports, whatever it
// mixes, and its sound heard where it has the feature and is not silent.
type faulty struct {
	capture bool
	audio   bool
	silent  bool
	mix     int
	quiet   int
	input   func(input *driver.Input)
	frame   func(frame *driver.Frame)
	frames  int
	late    int
	err     error
}

func (f *faulty) Features() driver.Features {
	return driver.Features{
		Capture: f.capture,
		Audio:   f.audio,
	}
}

func (f *faulty) Run(config driver.Config, handler driver.Handler) error {
	if f.err != nil {
		return f.err
	}

	d := screen(128)
	faulted := &faulted{handler: handler, faulty: f}
	if f.frames > 0 {
		return d.Step(faulted, f.frames)
	}

	if err := d.Run(config, faulted); err != nil {
		return err
	}
	for range f.late {
		_ = faulted.Frame(&d.Input, &d.Frame)
	}

	return nil
}
