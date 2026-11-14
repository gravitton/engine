package engine_test

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
)

var _ engine.Recorder = (*engine.Recording)(nil)

func TestRecording_Record(t *testing.T) {
	t.Run("keeps what the scenes drew", func(t *testing.T) {
		g := start(t, sceneFunc(func(canvas *engine.Canvas) {
			canvas.Clear(dark)
			canvas.Sprite(unit, at(1), draw.Style{Order: 1})
		}))

		g.step(1)
		assert.Equal(t, g.recording.Clears, []color.NRGBA{dark})
		assert.Equal(t, g.recording.Commands, []draw.Command{{Sprite: unit, Transform: at(1), Style: draw.Style{Order: 1}}})
	})
	t.Run("keeps only the last frame", func(t *testing.T) {
		frames := 0
		g := start(t, sceneFunc(func(canvas *engine.Canvas) {
			frames++
			if frames == 1 {
				canvas.Clear(dark)
				canvas.Sprite(unit, at(0), draw.Style{})
			}
			canvas.Clear(faint)
		}))

		g.step(2)
		assert.Equal(t, g.recording.Clears, []color.NRGBA{faint})
		assert.Empty(t, g.recording.Commands)
	})
	t.Run("keeps a copy the next frame does not write", func(t *testing.T) {
		var recording engine.Recording
		frames := 0
		recorder := recorderFunc(func(drawing engine.Drawing) {
			if frames == 1 {
				recording.Record(drawing)
			}
		})
		g := startWith(t, engine.Config{Recorder: recorder}, sceneFunc(func(canvas *engine.Canvas) {
			frames++
			canvas.Sprite(unit, at(float32(frames)), draw.Style{})
		}))

		g.step(2)
		assert.Equal(t, recording.Commands[0].Transform, at(1))
	})
	t.Run("allocates nothing once it has room", func(t *testing.T) {
		g := start(t, sceneFunc(func(canvas *engine.Canvas) {
			canvas.Clear(dark)
			canvas.Sprite(unit, at(0), draw.Style{})
		}))
		g.step(1)

		allocations := testing.AllocsPerRun(100, func() {
			g.step(1)
		})

		assert.Equal(t, allocations, 0.0)
	})
}
