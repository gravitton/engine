package scene_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/scenes/scene"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestPause_Tick(t *testing.T) {
	t.Run("covers the screen until Escape is pressed", func(t *testing.T) {
		g := start(t, &scene.Pause{})

		g.step(10)
		assert.Length(t, g.recording.Commands, 2)
	})
	t.Run("pops when Escape is pressed", func(t *testing.T) {
		g := start(t, &scene.Pause{})
		g.Input.Keys = input.SetOf(input.KeyEscape)

		g.quits(1)
	})
	t.Run("pops when the right mouse button is pressed", func(t *testing.T) {
		g := start(t, &scene.Pause{})
		g.Input.MouseButtons = input.SetOf(input.MouseButtonRight)

		g.quits(1)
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
