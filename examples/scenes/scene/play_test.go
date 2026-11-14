package scene_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

func TestPlay_Tick(t *testing.T) {
	t.Run("covers the play with the pause when its time comes", func(t *testing.T) {
		d := screen()

		assert.NoError(t, d.Step(start(t, &scene.Play{}), scene.PauseEvery))
		assert.Equal(t, sprites(d), 4)
	})
	t.Run("freezes the box while paused", func(t *testing.T) {
		d := screen()
		e := start(t, &scene.Play{})
		assert.NoError(t, d.Step(e, scene.PauseEvery))
		frozen := corner(d, 0)

		assert.NoError(t, d.Step(e, scene.PauseTicks-1))
		assert.Equal(t, corner(d, 0), frozen)
	})
	t.Run("covers the play with the banner halfway between two pauses", func(t *testing.T) {
		d := screen()

		assert.NoError(t, d.Step(start(t, &scene.Play{}), scene.PauseEvery/2))
		assert.Equal(t, sprites(d), 3)
	})
	t.Run("slides the box on under the banner", func(t *testing.T) {
		d := screen()
		e := start(t, &scene.Play{})
		assert.NoError(t, d.Step(e, scene.PauseEvery/2))
		before := corner(d, 1)

		assert.NoError(t, d.Step(e, 1))
		assert.Equal(t, sprites(d), 3)
		assert.NotEqual(t, corner(d, 1), before)
	})
}

func TestPlay_Draw(t *testing.T) {
	cases := []struct {
		name   string
		frames int
		x      float32
	}{
		{"starts at the left", 1, 0},
		{"is halfway across", scene.SlideTicks/2 + 1, 288},
		{"has crossed to the right", scene.SlideTicks + 1, 576},
		{"is halfway back", 3*scene.SlideTicks/2 + 1, 288},
		{"is back at the left", 2*scene.SlideTicks + 1, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := screen()

			assert.NoError(t, d.Step(start(t, &scene.Play{}), c.frames))
			assert.Equal(t, corner(d, 1), geom.Pt(c.x, 148))
		})
	}
	t.Run("draws the box between where its last two ticks left it", func(t *testing.T) {
		d := screen()
		e := start(t, &scene.Play{})
		assert.NoError(t, d.Step(e, scene.SlideTicks/2+1))
		d.Input.Elapsed /= 2

		assert.NoError(t, d.Step(e, 1))
		assert.EqualDelta(t, corner(d, 1).X, 290.4, 1e-3)
	})
	t.Run("draws the sliding box in front of the one that stays", func(t *testing.T) {
		d := screen()

		assert.NoError(t, d.Step(start(t, &scene.Play{}), 1))
		assert.Equal(t, corner(d, 0), geom.Pt[float32](272, 84))
		assert.Equal(t, d.Frame.Vertices[4].Color.R, uint8(230))
	})
}
