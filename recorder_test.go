package engine_test

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver/headless"
)

var _ engine.Recorder = (*engine.Recording)(nil)

func TestRecording_Record(t *testing.T) {
	t.Run("keeps what the scenes drew", func(t *testing.T) {
		recording := painted(t, 1, func(canvas *engine.Canvas) {
			canvas.Clear(dark)
			canvas.Sprite(unit, at(1), draw.Style{Order: 1})
		})

		assert.Equal(t, recording.Clears, []color.NRGBA{dark})
		assert.Equal(t, recording.Commands, []draw.Command{{Sprite: unit, Transform: at(1), Style: draw.Style{Order: 1}}})
	})
	t.Run("keeps only the last frame", func(t *testing.T) {
		frames := 0
		recording := painted(t, 2, func(canvas *engine.Canvas) {
			frames++
			if frames == 1 {
				canvas.Clear(dark)
				canvas.Sprite(unit, at(0), draw.Style{})
			}
			canvas.Clear(faint)
		})

		assert.Equal(t, recording.Clears, []color.NRGBA{faint})
		assert.Empty(t, recording.Commands)
	})
	t.Run("keeps a copy the next frame does not write", func(t *testing.T) {
		d := headless.New()
		var recording engine.Recording
		frames := 0
		recorder := recorderFunc(func(drawing engine.Drawing) {
			if frames == 1 {
				recording.Record(drawing)
			}
		})
		e, err := engine.New(engine.Config{Recorder: recorder}, setup(sceneFunc(func(canvas *engine.Canvas) {
			frames++
			canvas.Sprite(unit, at(float32(frames)), draw.Style{})
		})))
		assert.NoError(t, err)

		assert.NoError(t, d.Step(e, 2))
		assert.Equal(t, recording.Commands[0].Transform, at(1))
	})
	t.Run("allocates nothing once it has room", func(t *testing.T) {
		d := headless.New()
		var recording engine.Recording
		e, err := engine.New(engine.Config{Recorder: &recording}, setup(sceneFunc(func(canvas *engine.Canvas) {
			canvas.Clear(dark)
			canvas.Sprite(unit, at(0), draw.Style{})
		})))
		assert.NoError(t, err)
		assert.NoError(t, d.Step(e, 1))

		allocations := testing.AllocsPerRun(100, func() {
			_ = d.Step(e, 1)
		})

		assert.Equal(t, allocations, 0.0)
	})
}
