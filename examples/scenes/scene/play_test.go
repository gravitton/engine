package scene_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

func TestPlay_Tick(t *testing.T) {
	t.Run("covers the play with the pause when its time comes", func(t *testing.T) {
		d := screen()
		e, recording := start(t, &scene.Play{})

		assert.NoError(t, d.Step(e, scene.PauseEvery))
		assert.Equal(t, layers(recording), []uint32{0, 0, 1, 1})
	})
	t.Run("freezes the box while paused", func(t *testing.T) {
		d := screen()
		e, recording := start(t, &scene.Play{})
		assert.NoError(t, d.Step(e, scene.PauseEvery))
		frozen := recording.Commands[0].Transform

		assert.NoError(t, d.Step(e, scene.PauseTicks-1))
		assert.Equal(t, recording.Commands[0].Transform, frozen)
	})
	t.Run("covers the play with the banner halfway between two pauses", func(t *testing.T) {
		d := screen()
		e, recording := start(t, &scene.Play{})

		assert.NoError(t, d.Step(e, scene.PauseEvery/2))
		assert.Equal(t, layers(recording), []uint32{0, 0, 1})
	})
	t.Run("slides the box on under the banner", func(t *testing.T) {
		d := screen()
		e, recording := start(t, &scene.Play{})
		assert.NoError(t, d.Step(e, scene.PauseEvery/2))
		before := recording.Commands[0].Transform

		assert.NoError(t, d.Step(e, 1))
		assert.Length(t, recording.Commands, 3)
		assert.NotEqual(t, recording.Commands[0].Transform, before)
	})
}

func TestPlay_Draw(t *testing.T) {
	cases := []struct {
		name   string
		frames int
		x      float32
	}{
		{"starts at the left", 1, 32},
		{"is halfway across", scene.SlideTicks/2 + 1, 320},
		{"has crossed to the right", scene.SlideTicks + 1, 608},
		{"is halfway back", 3*scene.SlideTicks/2 + 1, 320},
		{"is back at the left", 2*scene.SlideTicks + 1, 32},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := screen()
			e, recording := start(t, &scene.Play{})

			assert.NoError(t, d.Step(e, c.frames))
			assert.Equal(t, recording.Commands[0].Transform, at(c.x, 180))
		})
	}
	t.Run("draws the box between where its last two ticks left it", func(t *testing.T) {
		d := screen()
		e, recording := start(t, &scene.Play{})
		assert.NoError(t, d.Step(e, scene.SlideTicks/2+1))
		d.Input.Elapsed /= 2

		assert.NoError(t, d.Step(e, 1))
		assert.EqualDelta(t, recording.Commands[0].Transform.C, 322.4, 1e-3)
	})
	t.Run("draws the sliding box on a higher order than the one that stays", func(t *testing.T) {
		d := screen()
		e, recording := start(t, &scene.Play{})

		assert.NoError(t, d.Step(e, 1))
		assert.Equal(t, recording.Commands, []draw.Command{
			{Sprite: draw.Solid(geom.Sz(64, 64)), Transform: at(32, 180), Style: draw.Style{Order: 1, Tint: draw.TintNRGBA(230, 90, 60, 255)}},
			{Sprite: draw.Solid(geom.Sz(96, 192)), Transform: at(320, 180), Style: draw.Style{Tint: draw.TintNRGBA(60, 140, 200, 255)}},
		})
	})
}

func layers(recording *engine.Recording) []uint32 {
	var result []uint32
	for _, c := range recording.Commands {
		result = append(result, c.Layer)
	}

	return result
}
