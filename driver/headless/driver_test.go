package headless_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/drivertest"
	"github.com/gravitton/engine/driver/headless"
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

var _ driver.Driver = (*headless.Driver)(nil)

func TestDriver(t *testing.T) {
	d := headless.New()
	d.Input.Screen = geom.Sz(128, 128)

	drivertest.Run(d).Report(t)
}

func TestNew(t *testing.T) {
	assert.Equal(t, headless.New().Input.Elapsed, time.Second/60)
}

func TestDriver_Features(t *testing.T) {
	assert.Equal(t, headless.New().Features(), driver.Features{
		Capture:  true,
		Audio:    true,
		Gamepads: true,
		Text:     true,
	})
}

func TestDriver_Run(t *testing.T) {
	t.Run("returns nil once the handler quits", func(t *testing.T) {
		handler := &counter{until: 3, err: driver.ErrQuit}

		assert.NoError(t, (&headless.Driver{}).Run(driver.Config{}, handler))
		assert.Equal(t, handler.frames, 3)
	})
	t.Run("returns nil for a wrapped quit", func(t *testing.T) {
		handler := &counter{until: 1, err: errors.Newf("game over: %w", driver.ErrQuit)}

		assert.NoError(t, (&headless.Driver{}).Run(driver.Config{}, handler))
	})
	t.Run("returns any other error as it is", func(t *testing.T) {
		failure := errors.New("failure")
		handler := &counter{until: 2, err: failure}

		assert.ErrorIs(t, (&headless.Driver{}).Run(driver.Config{}, handler), failure)
		assert.Equal(t, handler.frames, 2)
	})
	t.Run("gives the input and keeps the frame", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Close: true}}
		handler := &counter{until: 1, err: driver.ErrQuit}

		assert.NoError(t, d.Run(driver.Config{}, handler))
		assert.True(t, handler.closed)
		assert.Length(t, d.Frame.Clears, 1)
	})
}

func TestDriver_Step(t *testing.T) {
	t.Run("runs the given number of frames", func(t *testing.T) {
		d := &headless.Driver{}
		handler := &counter{until: 10, err: driver.ErrQuit}

		assert.NoError(t, d.Step(handler, 4))
		assert.Equal(t, handler.frames, 4)
	})
	t.Run("runs no frame for zero", func(t *testing.T) {
		handler := &counter{until: 10, err: driver.ErrQuit}

		assert.NoError(t, (&headless.Driver{}).Step(handler, 0))
		assert.Equal(t, handler.frames, 0)
	})
	t.Run("stops at the first error, quit included", func(t *testing.T) {
		handler := &counter{until: 2, err: driver.ErrQuit}

		assert.ErrorIs(t, (&headless.Driver{}).Step(handler, 5), driver.ErrQuit)
		assert.Equal(t, handler.frames, 2)
	})
	t.Run("captures the screen a frame asks for", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Screen: geom.Sz(2, 1)}}

		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			frame.Clears = append(frame.Clears, driver.Clear{Color: color.RGBA{R: 1, G: 2, B: 3, A: 4}})
			frame.Capture = true
		}), 1))
		assert.Equal(t, d.Input.Screenshot, driver.Screenshot{Size: geom.Sz(2, 1), Pixels: []byte{1, 2, 3, 4, 1, 2, 3, 4}})
	})
	t.Run("empties the screenshot on a frame that asks for none", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Screen: geom.Sz(2, 1), Screenshot: driver.Screenshot{Size: geom.Sz(2, 1), Pixels: make([]byte, 8)}}}

		assert.NoError(t, d.Step(painter(func(*driver.Frame) {}), 1))
		assert.Equal(t, d.Input.Screenshot.Size, geom.Size[int]{})
		assert.Empty(t, d.Input.Screenshot.Pixels)
	})
	t.Run("draws nothing of a triangle with no area", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Screen: geom.Sz(1, 1)}}

		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			frame.Vertices = append(frame.Vertices,
				driver.Vertex{Position: geom.Pt[float32](0, 0), Color: color.RGBA{A: 255}},
				driver.Vertex{Position: geom.Pt[float32](1, 1), Color: color.RGBA{A: 255}},
			)
			frame.Indices = append(frame.Indices, 0, 1, 1)
			frame.Draws = append(frame.Draws, driver.Draw{Vertices: driver.Span{Count: 2}, Indices: driver.Span{Count: 3}})
			frame.Capture = true
		}), 1))
		assert.Equal(t, d.Input.Screenshot.Pixels, []byte{0, 0, 0, 0})
	})
	t.Run("mixes a mixer for as long as each frame lasted", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Elapsed: 5 * time.Millisecond}}
		m := &mixer{}

		assert.NoError(t, d.Step(m, 2))
		assert.Equal(t, m.counts, []int{480, 480})
		assert.Length(t, d.Samples, 480)
		assert.Equal(t, d.Samples[479], float32(2))
	})
	t.Run("owes a frame the time short of a sample frame", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Elapsed: 10 * time.Microsecond}}
		m := &mixer{}

		assert.NoError(t, d.Step(m, 1))
		assert.Empty(t, d.Samples)
		assert.NoError(t, d.Step(m, 24))
		assert.Equal(t, sum(m.counts), 24)
	})
	t.Run("mixes nothing of a negative time", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Elapsed: -time.Second}}
		m := &mixer{}

		assert.NoError(t, d.Step(m, 1))
		assert.Empty(t, m.counts)
	})
	t.Run("mixes nothing for a handler that is no mixer", func(t *testing.T) {
		d := headless.New()
		d.Samples = make([]float32, 4)

		assert.NoError(t, d.Step(painter(func(*driver.Frame) {}), 1))
		assert.Empty(t, d.Samples)
	})
	t.Run("mixes nothing of a frame that fails", func(t *testing.T) {
		m := &mixer{err: driver.ErrQuit}

		assert.ErrorIs(t, headless.New().Step(m, 1), driver.ErrQuit)
		assert.Empty(t, m.counts)
	})
}

// sum returns the sum of the numbers.
func sum(numbers []int) int {
	total := 0
	for _, n := range numbers {
		total += n
	}

	return total
}

// painter is a handler that fills every frame, reset, with its function.
type painter func(frame *driver.Frame)

func (p painter) Frame(_ *driver.Input, frame *driver.Frame) error {
	frame.Reset()
	p(frame)

	return nil
}

// mixer is a handler that returns its error from every frame and keeps the number of samples of
// every mix, filling each with the number of the mix.
type mixer struct {
	err    error
	counts []int
}

func (m *mixer) Frame(_ *driver.Input, frame *driver.Frame) error {
	frame.Reset()

	return m.err
}

func (m *mixer) Mix(samples []float32) {
	m.counts = append(m.counts, len(samples))
	for i := range samples {
		samples[i] = float32(len(m.counts))
	}
}

// counter is a handler that counts its frames, keeps whether the last asked to close, clears every
// frame once, and returns its error on the frame of its until.
type counter struct {
	until  int
	err    error
	frames int
	closed bool
}

func (c *counter) Frame(input *driver.Input, frame *driver.Frame) error {
	c.frames++
	c.closed = input.Close
	frame.Clears = append(frame.Clears[:0], driver.Clear{})
	if c.frames == c.until {
		return c.err
	}

	return nil
}
