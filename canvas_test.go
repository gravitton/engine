package engine_test

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

func TestCanvas_Screen(t *testing.T) {
	var screen geom.Size[int]
	g := start(t, sceneFunc(func(canvas *engine.Canvas) {
		screen = canvas.Screen()
	}))
	g.Input.Screen = geom.Sz(320, 180)

	g.step(1)
	assert.Equal(t, screen, geom.Sz(320, 180))
}

func TestCanvas_Clear(t *testing.T) {
	t.Run("records every clear in order", func(t *testing.T) {
		g := start(t, sceneFunc(func(canvas *engine.Canvas) {
			canvas.Clear(dark)
			canvas.Clear(faint)
		}))

		g.step(1)
		assert.Equal(t, g.recording.Clears, []color.NRGBA{dark, faint})
	})
	t.Run("starts every frame with none", func(t *testing.T) {
		first := true
		g := start(t, sceneFunc(func(canvas *engine.Canvas) {
			if first {
				canvas.Clear(dark)
				first = false
			}
		}))

		g.step(2)
		assert.Empty(t, g.recording.Clears)
	})
}

func TestCanvas_Sprite(t *testing.T) {
	t.Run("records every sprite in order, as asked", func(t *testing.T) {
		g := start(t, sceneFunc(func(canvas *engine.Canvas) {
			canvas.Sprite(unit, at(1), draw.Style{Order: 2})
			canvas.Sprite(draw.Solid(geom.Sz(2, 4)), at(0), draw.Style{Tint: draw.TintNRGBA(24, 24, 40, 255)})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{
			{Sprite: unit, Transform: at(1), Style: draw.Style{Order: 2}},
			{Sprite: draw.Solid(geom.Sz(2, 4)), Transform: at(0), Style: draw.Style{Tint: draw.TintNRGBA(24, 24, 40, 255)}},
		})
	})
	t.Run("starts every frame with none", func(t *testing.T) {
		first := true
		g := start(t, sceneFunc(func(canvas *engine.Canvas) {
			if first {
				canvas.Sprite(unit, at(0), draw.Style{})
				first = false
			}
		}))

		g.step(2)
		assert.Empty(t, g.recording.Commands)
	})
	t.Run("is drawn into the frame", func(t *testing.T) {
		g := start(t, sceneFunc(func(canvas *engine.Canvas) {
			canvas.Sprite(draw.Solid(geom.Sz(2, 4)), at(10), draw.Style{})
		}))

		g.step(1)
		assert.Equal(t, g.Frame.Vertices[0].Position, geom.Pt[float32](9, -2))
		assert.Equal(t, g.Frame.Vertices[2].Position, geom.Pt[float32](11, 2))
	})
}

func TestCanvas_Viewport(t *testing.T) {
	t.Run("maps the world onto the screen by the camera", func(t *testing.T) {
		camera := draw.Camera{Center: geom.Pt(40.0, -10.0), Zoom: 2, Angle: 0.5}
		g := start(t, sceneFunc(func(canvas *engine.Canvas) {
			canvas.Viewport(camera).Sprite(unit, at(3), draw.Style{Order: 1})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{
			{Sprite: unit, Transform: camera.Matrix(g.Input.Screen).Multiply(at(3)), Style: draw.Style{Order: 1}},
		})
	})
	t.Run("puts the world origin in the middle of the screen through the zero camera", func(t *testing.T) {
		g := start(t, sceneFunc(func(canvas *engine.Canvas) {
			canvas.Viewport(draw.Camera{}).Sprite(unit, at(0), draw.Style{})
		}))
		g.Input.Screen = geom.Sz(320, 180)

		g.step(1)
		assert.Equal(t, g.recording.Commands[0].Transform, geom.TranslationMatrix[float32](160, 90))
	})
}

func TestViewport_Sprite(t *testing.T) {
	t.Run("records among the sprites of the canvas, in order", func(t *testing.T) {
		g := start(t, sceneFunc(func(canvas *engine.Canvas) {
			world := canvas.Viewport(draw.Camera{})
			canvas.Sprite(unit, at(1), draw.Style{})
			world.Sprite(unit, at(2), draw.Style{})
			canvas.Sprite(unit, at(3), draw.Style{})
		}))
		g.Input.Screen = geom.Sz(320, 180)

		g.step(1)
		assert.Equal(t, len(g.recording.Commands), 3)
		assert.Equal(t, g.recording.Commands[1].Transform, geom.TranslationMatrix[float32](160, 90).Multiply(at(2)))
	})
	t.Run("panics for the zero viewport", func(t *testing.T) {
		assert.PanicsWith(t, func() {
			engine.Viewport{}.Sprite(unit, at(0), draw.Style{})
		}, engine.ErrNoCanvas)
	})
}

func TestDrawing_Clears(t *testing.T) {
	var clears []color.NRGBA
	recorder := recorderFunc(func(drawing engine.Drawing) {
		clears = append(clears, drawing.Clears()...)
	})
	g := startWith(t, engine.Config{Recorder: recorder}, sceneFunc(func(canvas *engine.Canvas) {
		canvas.Clear(dark)
	}))

	g.step(1)
	assert.Equal(t, clears, []color.NRGBA{dark})
}

func TestDrawing_Commands(t *testing.T) {
	var seen []uint32
	recorder := recorderFunc(func(drawing engine.Drawing) {
		for _, c := range drawing.Commands() {
			seen = append(seen, c.Layer)
		}
	})
	b := sceneFunc(func(canvas *engine.Canvas) {
		canvas.Sprite(unit, at(1), draw.Style{})
	})
	a := &scripted{script: script{1: push(b, engine.KeepBelowDrawn)}}
	g := startWith(t, engine.Config{Recorder: recorder}, a)

	g.step(1)
	assert.Equal(t, seen, []uint32{0, 1})
}
