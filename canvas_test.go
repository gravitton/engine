package engine_test

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/driver/headless"
	geom "github.com/gravitton/geometry"
)

func TestCanvas_Screen(t *testing.T) {
	var screen geom.Size[int]
	d := headless.New()
	d.Input.Window.Size = geom.Sz(320, 180)
	scene := painter(func(canvas *engine.Canvas) {
		screen = canvas.Screen()
	})

	assert.NoError(t, d.Step(start(t, scene), 1))
	assert.Equal(t, screen, geom.Sz(320, 180))
}

func TestCanvas_Clear(t *testing.T) {
	t.Run("records the color", func(t *testing.T) {
		frame := painted(t, 1, func(canvas *engine.Canvas) {
			canvas.Clear(dark)
		})

		assert.Equal(t, frame.Clears, []driver.Clear{{Color: darkPremultiplied}})
	})
	t.Run("records every clear in order", func(t *testing.T) {
		frame := painted(t, 1, func(canvas *engine.Canvas) {
			canvas.Clear(dark)
			canvas.Clear(color.NRGBA{A: 255})
		})

		assert.Equal(t, frame.Clears, []driver.Clear{{Color: darkPremultiplied}, {Color: color.RGBA{A: 255}}})
	})
	t.Run("starts every frame with none", func(t *testing.T) {
		first := true
		frame := painted(t, 2, func(canvas *engine.Canvas) {
			if first {
				canvas.Clear(dark)
				first = false
			}
		})

		assert.Empty(t, frame.Clears)
	})
}

func TestCanvas_Sprite(t *testing.T) {
	t.Run("records a draw of the sprite through the transform", func(t *testing.T) {
		frame := painted(t, 1, func(canvas *engine.Canvas) {
			canvas.Sprite(draw.Solid(geom.Sz(2, 4)), at(10), draw.Style{})
		})

		assert.Equal(t, frame.Vertices[0].Position, geom.Pt[float32](9, -2))
		assert.Equal(t, frame.Vertices[2].Position, geom.Pt[float32](11, 2))
	})
	t.Run("records every sprite", func(t *testing.T) {
		frame := painted(t, 1, func(canvas *engine.Canvas) {
			canvas.Sprite(unit, at(0), draw.Style{})
			canvas.Sprite(unit, at(1), draw.Style{})
		})

		assert.Equal(t, orders(frame), []float32{0, 1})
	})
	t.Run("starts every frame with none", func(t *testing.T) {
		first := true
		frame := painted(t, 2, func(canvas *engine.Canvas) {
			if first {
				canvas.Sprite(unit, at(0), draw.Style{})
				first = false
			}
		})

		assert.Empty(t, frame.Draws)
	})
}

// painter is a scene that draws with the function and does nothing in a tick.
type painter func(canvas *engine.Canvas)

func (p painter) Tick(_ *engine.Context) {
}

func (p painter) Draw(canvas *engine.Canvas, _ float64) {
	p(canvas)
}

// painted returns the last of the given number of display frames of a painter of the function.
func painted(t *testing.T, frames int, paint func(canvas *engine.Canvas)) driver.Frame {
	t.Helper()
	d := headless.New()
	assert.NoError(t, d.Step(start(t, painter(paint)), frames))

	return d.Frame
}

func at(x float32) geom.Matrix[float32] {
	return geom.TranslationMatrix[float32](x, 0)
}
