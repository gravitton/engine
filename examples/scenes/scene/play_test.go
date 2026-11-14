package scene_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

func TestPlay_Tick(t *testing.T) {
	t.Run("covers the play with the pause when its time comes", func(t *testing.T) {
		g := start(t, &scene.Play{})

		g.step(scene.PauseEvery)
		assert.Equal(t, layers(g.recording), []uint32{0, 0, 1, 1})
	})
	t.Run("freezes the box while paused", func(t *testing.T) {
		g := start(t, &scene.Play{})
		g.step(scene.PauseEvery)
		frozen := g.recording.Commands[0].Transform

		g.step(scene.PauseTicks - 1)
		assert.Equal(t, g.recording.Commands[0].Transform, frozen)
	})
	t.Run("covers the play with the banner halfway between two pauses", func(t *testing.T) {
		g := start(t, &scene.Play{})

		g.step(scene.PauseEvery / 2)
		assert.Equal(t, layers(g.recording), []uint32{0, 0, 1})
	})
	t.Run("slides the box on under the banner", func(t *testing.T) {
		g := start(t, &scene.Play{})
		g.step(scene.PauseEvery / 2)
		before := g.recording.Commands[0].Transform

		g.step(1)
		assert.Length(t, g.recording.Commands, 3)
		assert.NotEqual(t, g.recording.Commands[0].Transform, before)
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
			g := start(t, &scene.Play{})

			g.step(c.frames)
			assert.Equal(t, g.recording.Commands[0].Transform, at(c.x, 180))
		})
	}
	t.Run("draws the box between where its last two ticks left it", func(t *testing.T) {
		g := start(t, &scene.Play{})
		g.step(scene.SlideTicks/2 + 1)
		g.Input.Elapsed /= 2

		g.step(1)
		assert.EqualDelta(t, g.recording.Commands[0].Transform.C, 322.4, 1e-3)
	})
	t.Run("draws the sliding box on a higher order than the one that stays", func(t *testing.T) {
		g := start(t, &scene.Play{})

		g.step(1)
		assert.Equal(t, g.recording.Commands, []draw.Command{
			{Sprite: draw.Solid(geom.Sz(64, 64)), Transform: at(32, 180), Style: draw.Style{Order: 1, Tint: draw.TintNRGBA(230, 90, 60, 255)}},
			{Sprite: draw.Solid(geom.Sz(96, 192)), Transform: at(320, 180), Style: draw.Style{Tint: draw.TintNRGBA(60, 140, 200, 255)}},
		})
	})
}
