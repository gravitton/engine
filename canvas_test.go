package engine_test

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver/headless"
	geom "github.com/gravitton/geometry"
)

func TestCanvas_Screen(t *testing.T) {
	var screen geom.Size[int]
	d := headless.New()
	d.Input.Window.Size = geom.Sz(320, 180)
	scene := sceneFunc(func(canvas *engine.Canvas) {
		screen = canvas.Screen()
	})

	assert.NoError(t, d.Step(start(t, scene), 1))
	assert.Equal(t, screen, geom.Sz(320, 180))
}

func TestCanvas_Clear(t *testing.T) {
	t.Run("records every clear in order", func(t *testing.T) {
		recording := painted(t, 1, func(canvas *engine.Canvas) {
			canvas.Clear(dark)
			canvas.Clear(faint)
		})

		assert.Equal(t, recording.Clears, []color.NRGBA{dark, faint})
	})
	t.Run("starts every frame with none", func(t *testing.T) {
		first := true
		recording := painted(t, 2, func(canvas *engine.Canvas) {
			if first {
				canvas.Clear(dark)
				first = false
			}
		})

		assert.Empty(t, recording.Clears)
	})
}

func TestCanvas_Sprite(t *testing.T) {
	t.Run("records every sprite in order, as asked", func(t *testing.T) {
		recording := painted(t, 1, func(canvas *engine.Canvas) {
			canvas.Sprite(unit, at(1), draw.Style{Order: 2})
			canvas.Sprite(draw.Solid(geom.Sz(2, 4)), at(0), draw.Style{Tint: draw.TintNRGBA(24, 24, 40, 255)})
		})

		assert.Equal(t, recording.Commands, []draw.Command{
			{Sprite: unit, Transform: at(1), Style: draw.Style{Order: 2}},
			{Sprite: draw.Solid(geom.Sz(2, 4)), Transform: at(0), Style: draw.Style{Tint: draw.TintNRGBA(24, 24, 40, 255)}},
		})
	})
	t.Run("starts every frame with none", func(t *testing.T) {
		first := true
		recording := painted(t, 2, func(canvas *engine.Canvas) {
			if first {
				canvas.Sprite(unit, at(0), draw.Style{})
				first = false
			}
		})

		assert.Empty(t, recording.Commands)
	})
	t.Run("is drawn into the frame", func(t *testing.T) {
		d := headless.New()
		scene := sceneFunc(func(canvas *engine.Canvas) {
			canvas.Sprite(draw.Solid(geom.Sz(2, 4)), at(10), draw.Style{})
		})

		assert.NoError(t, d.Step(start(t, scene), 1))
		assert.Equal(t, d.Frame.Vertices[0].Position, geom.Pt[float32](9, -2))
		assert.Equal(t, d.Frame.Vertices[2].Position, geom.Pt[float32](11, 2))
	})
}

func TestDrawing_Clears(t *testing.T) {
	var clears []color.NRGBA
	d := headless.New()
	recorder := recorderFunc(func(drawing engine.Drawing) {
		clears = append(clears, drawing.Clears()...)
	})
	e, err := engine.New(engine.Config{Recorder: recorder}, setup(sceneFunc(func(canvas *engine.Canvas) {
		canvas.Clear(dark)
	})))
	assert.NoError(t, err)

	assert.NoError(t, d.Step(e, 1))
	assert.Equal(t, clears, []color.NRGBA{dark})
}

func TestDrawing_Commands(t *testing.T) {
	var layers []uint32
	d := headless.New()
	recorder := recorderFunc(func(drawing engine.Drawing) {
		for _, c := range drawing.Commands() {
			layers = append(layers, c.Layer)
		}
	})
	b := sceneFunc(func(canvas *engine.Canvas) {
		canvas.Sprite(unit, at(1), draw.Style{})
	})
	a := &scripted{script: map[int]func(*engine.Context){1: push(b, engine.KeepBelowDrawn)}}
	e, err := engine.New(engine.Config{Recorder: recorder}, setup(a))
	assert.NoError(t, err)

	assert.NoError(t, d.Step(e, 1))
	assert.Equal(t, layers, []uint32{0, 1})
}

// sceneFunc is a scene that draws with the function and does nothing in a tick.
type sceneFunc func(canvas *engine.Canvas)

func (s sceneFunc) Tick(_ *engine.Context) {
}

func (s sceneFunc) Draw(canvas *engine.Canvas, _ float64) {
	s(canvas)
}

// recorderFunc is a recorder that calls the function.
type recorderFunc func(drawing engine.Drawing)

func (r recorderFunc) Record(drawing engine.Drawing) {
	r(drawing)
}

// painted returns the recording of the last of the given number of display frames of a scene that
// draws with the function.
func painted(t *testing.T, frames int, paint func(canvas *engine.Canvas)) *engine.Recording {
	t.Helper()
	d := headless.New()
	recording := &engine.Recording{}
	e, err := engine.New(engine.Config{Recorder: recording}, setup(sceneFunc(paint)))
	assert.NoError(t, err)

	assert.NoError(t, d.Step(e, frames))

	return recording
}

func at(x float32) geom.Matrix[float32] {
	return geom.TranslationMatrix[float32](x, 0)
}
