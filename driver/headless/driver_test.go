package headless_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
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
			frame.Draws = append(frame.Draws, driver.Draw{Clip: geom.BoxFromSize(geom.Sz(1, 1)), Vertices: driver.Span{Count: 2}, Indices: driver.Span{Count: 3}})
			frame.Capture = true
		}), 1))
		assert.Equal(t, d.Input.Screenshot.Pixels, []byte{0, 0, 0, 0})
	})
	t.Run("draws nothing from a texture of no texel", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Screen: geom.Sz(1, 1)}}

		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			frame.Creates = append(frame.Creates, driver.Create{Texture: 1}, driver.Create{Texture: 2, Target: true})
			quad(frame, 0, 1, 0, white)
			quad(frame, 0, 2, 0, white)
			frame.Capture = true
		}), 1))
		assert.Equal(t, d.Input.Screenshot.Pixels, []byte{0, 0, 0, 0})
	})
	t.Run("paints a target drawn from another as that one was when drawn from", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Screen: geom.Sz(1, 1)}}

		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			frame.Creates = append(frame.Creates, driver.Create{Texture: 1, Size: geom.Sz(1, 1), Target: true}, driver.Create{Texture: 2, Size: geom.Sz(1, 1), Target: true})
			frame.Clears = append(frame.Clears, driver.Clear{Target: 1, Color: red})
			quad(frame, 2, 1, 0, white)
		}), 1))
		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			frame.Clears = append(frame.Clears, driver.Clear{Target: 1, Color: green})
			quad(frame, 0, 2, 0, white)
			frame.Capture = true
		}), 1))
		assert.Equal(t, d.Input.Screenshot.Pixels, []byte{255, 0, 0, 255})
	})
	t.Run("paints a target read at fewer passes than it painted again from what it starts from", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Screen: geom.Sz(2, 1)}}

		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			frame.Creates = append(frame.Creates, driver.Create{Texture: 1, Size: geom.Sz(1, 1), Target: true}, driver.Create{Texture: 2, Size: geom.Sz(1, 1), Target: true})
			quad(frame, 1, 0, 0, red)
			quad(frame, 2, 1, 0, white)
			quad(frame, 1, 0, 0, green)
			quad(frame, 0, 1, 0, white)
			quad(frame, 0, 2, 1, white)
			frame.Capture = true
		}), 1))
		assert.Equal(t, d.Input.Screenshot.Pixels, []byte{0, 255, 0, 255, 255, 0, 0, 255})
	})
	t.Run("paints a target drawn into itself from what it held before the draw", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Screen: geom.Sz(1, 1)}}

		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			frame.Creates = append(frame.Creates, driver.Create{Texture: 1, Size: geom.Sz(1, 1), Target: true})
			frame.Clears = append(frame.Clears, driver.Clear{Target: 1, Color: color.RGBA{R: 128, A: 128}})
			quad(frame, 1, 1, 0, white)
			quad(frame, 0, 1, 0, white)
			frame.Capture = true
		}), 1))
		assert.Equal(t, d.Input.Screenshot.Pixels, []byte{192, 0, 0, 192})
		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			frame.Clears = append(frame.Clears, driver.Clear{Target: 1, Color: green})
			quad(frame, 0, 1, 0, white)
			frame.Capture = true
		}), 1))
		assert.Equal(t, d.Input.Screenshot.Pixels, []byte{0, 255, 0, 255})
	})
	t.Run("paints a target uploaded from the pixels uploaded", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Screen: geom.Sz(1, 1)}}

		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			frame.Creates = append(frame.Creates, driver.Create{Texture: 1, Size: geom.Sz(1, 1), Target: true})
			frame.Uploads = append(frame.Uploads, driver.Upload{Texture: 1, Pixels: []byte{0, 255, 0, 255}})
			quad(frame, 0, 1, 0, white)
			frame.Capture = true
		}), 1))
		assert.Equal(t, d.Input.Screenshot.Pixels, []byte{0, 255, 0, 255})
	})
	t.Run("keeps what a target never cleared was painted with past the vertices it keeps", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Screen: geom.Sz(1, 1)}}

		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			frame.Creates = append(frame.Creates, driver.Create{Texture: 1, Size: geom.Sz(1, 1), Target: true})
			quad(frame, 1, 0, 0, green)
		}), 1))
		for range 1 << 14 {
			assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
				frame.Vertices = append(frame.Vertices, make([]driver.Vertex, 4)...)
				frame.Draws = append(frame.Draws, driver.Draw{Target: 1, Vertices: driver.Span{Count: 4}})
			}), 1))
		}
		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			quad(frame, 0, 1, 0, white)
			frame.Capture = true
		}), 1))
		assert.Equal(t, d.Input.Screenshot.Pixels, []byte{0, 255, 0, 255})
	})
	t.Run("keeps what two targets drawn from each other were painted with past the vertices they keep", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Screen: geom.Sz(1, 1)}}

		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			frame.Creates = append(frame.Creates, driver.Create{Texture: 1, Size: geom.Sz(1, 1), Target: true}, driver.Create{Texture: 2, Size: geom.Sz(1, 1), Target: true})
			quad(frame, 1, 0, 0, green)
		}), 1))
		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			quad(frame, 2, 1, 0, white)
			quad(frame, 1, 2, 0, white)
		}), 1<<14))
		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			quad(frame, 0, 1, 0, white)
			frame.Capture = true
		}), 1))
		assert.Equal(t, d.Input.Screenshot.Pixels, []byte{0, 255, 0, 255})
	})
	t.Run("allocates nothing for a target cleared and drawn every frame once it has room", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Screen: geom.Sz(1, 1)}}
		frames := painter(func(frame *driver.Frame) {
			frame.Clears = append(frame.Clears, driver.Clear{Target: 1, Color: red}, driver.Clear{Target: 2})
			quad(frame, 2, 1, 0, white)
			quad(frame, 0, 2, 0, white)
		})
		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			frame.Creates = append(frame.Creates, driver.Create{Texture: 1, Size: geom.Sz(1, 1), Target: true}, driver.Create{Texture: 2, Size: geom.Sz(1, 1), Target: true})
		}), 1))
		assert.NoError(t, d.Step(frames, 2))

		assert.Allocates(t, func() {
			assert.NoError(t, d.Step(frames, 1))
		}, 0)
	})
	t.Run("allocates nothing for two targets cleared and drawn from each other every frame once they have room", func(t *testing.T) {
		d := &headless.Driver{Input: driver.Input{Screen: geom.Sz(1, 1)}}
		frames := painter(func(frame *driver.Frame) {
			frame.Clears = append(frame.Clears, driver.Clear{Target: 1, Color: red}, driver.Clear{Target: 2})
			quad(frame, 2, 1, 0, white)
			quad(frame, 1, 2, 0, white)
		})
		assert.NoError(t, d.Step(painter(func(frame *driver.Frame) {
			frame.Creates = append(frame.Creates, driver.Create{Texture: 1, Size: geom.Sz(1, 1), Target: true}, driver.Create{Texture: 2, Size: geom.Sz(1, 1), Target: true})
		}), 1))
		assert.NoError(t, d.Step(frames, 2))

		assert.Allocates(t, func() {
			assert.NoError(t, d.Step(frames, 1))
		}, 0)
	})
	t.Run("says the sound of a mixer heard, and of any other handler silent", func(t *testing.T) {
		d := headless.New()

		assert.NoError(t, d.Step(&mixer{}, 1))
		assert.True(t, d.Input.Audio)
		assert.NoError(t, d.Step(painter(func(*driver.Frame) {}), 1))
		assert.False(t, d.Input.Audio)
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

// quad draws the whole of the texture into the whole of the target, or the column of the screen
// for the zero target, one pixel wide, in the color, clipped to the pixel it covers.
func quad(frame *driver.Frame, target, texture draw.TextureID, column float32, tint color.RGBA) {
	first := uint32(len(frame.Vertices))
	for _, corner := range [4]geom.Point[float32]{geom.Pt[float32](0, 0), geom.Pt[float32](1, 0), geom.Pt[float32](1, 1), geom.Pt[float32](0, 1)} {
		frame.Vertices = append(frame.Vertices, driver.Vertex{Position: geom.Pt(corner.X+column, corner.Y), Texel: corner, Color: tint})
	}
	indices := uint32(len(frame.Indices))
	frame.Indices = append(frame.Indices, 0, 1, 2, 0, 2, 3)
	clip := geom.Bx(geom.Pt(int(column), 0), geom.Pt(int(column)+1, 1))
	frame.Draws = append(frame.Draws, driver.Draw{Target: target, Texture: texture, Clip: clip, Vertices: driver.Span{First: first, Count: 4}, Indices: driver.Span{First: indices, Count: 6}})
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

var (
	red   = color.RGBA{R: 255, A: 255}
	green = color.RGBA{G: 255, A: 255}
	white = color.RGBA{R: 255, G: 255, B: 255, A: 255}
)
