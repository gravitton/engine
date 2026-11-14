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
}

func TestPlay_Draw(t *testing.T) {
	cases := []struct {
		name  string
		ticks int
		x     float32
	}{
		{"has moved one step from the left", 1, 4},
		{"is halfway across", scene.SlideTicks / 2, 288},
		{"has crossed to the right", scene.SlideTicks, 576},
		{"is halfway back", 3 * scene.SlideTicks / 2, 288},
		{"is back at the left", 2 * scene.SlideTicks, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := screen()

			assert.NoError(t, d.Step(start(t, &scene.Play{}), c.ticks))
			assert.Equal(t, corner(d, 1), geom.Pt(c.x, 148))
		})
	}
	t.Run("draws the sliding box in front of the one that stays", func(t *testing.T) {
		d := screen()

		assert.NoError(t, d.Step(start(t, &scene.Play{}), 1))
		assert.Equal(t, corner(d, 0), geom.Pt[float32](272, 84))
		assert.Equal(t, d.Frame.Vertices[4].Color.R, uint8(230))
	})
}
