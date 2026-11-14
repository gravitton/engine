package scene_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

func TestPause_Tick(t *testing.T) {
	t.Run("covers the screen until its time is up", func(t *testing.T) {
		g := start(t, &scene.Pause{})

		g.step(scene.PauseTicks - 1)
		assert.Length(t, g.recording.Commands, 2)
	})
	t.Run("pops at its end", func(t *testing.T) {
		g := start(t, &scene.Pause{})

		g.quits(scene.PauseTicks)
	})
}

func TestPause_Draw(t *testing.T) {
	g := start(t, &scene.Pause{})

	g.step(1)
	assert.Empty(t, g.recording.Clears)
	assert.Equal(t, g.recording.Commands, []draw.Command{
		{Sprite: draw.Solid(geom.Sz(640, 360)), Transform: at(320, 180), Style: draw.Style{Tint: draw.TintNRGBA(0, 0, 0, 160)}},
		{Sprite: draw.Solid(geom.Sz(240, 80)), Transform: at(320, 180), Style: draw.Style{Tint: draw.TintNRGBA(240, 240, 240, 255)}},
	})
}
