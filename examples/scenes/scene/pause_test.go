package scene_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

func TestPause_Tick(t *testing.T) {
	t.Run("covers the screen until its time is up", func(t *testing.T) {
		d := screen()
		e, recording := start(t, &scene.Pause{})

		assert.NoError(t, d.Step(e, scene.PauseTicks-1))
		assert.Length(t, recording.Commands, 2)
	})
	t.Run("pops at its end", func(t *testing.T) {
		d := screen()
		e, _ := start(t, &scene.Pause{})

		assert.ErrorIs(t, d.Step(e, scene.PauseTicks), driver.ErrQuit)
	})
}

func TestPause_Draw(t *testing.T) {
	d := screen()
	e, recording := start(t, &scene.Pause{})

	assert.NoError(t, d.Step(e, 1))
	assert.Empty(t, recording.Clears)
	assert.Equal(t, recording.Commands, []draw.Command{
		{Sprite: draw.Solid(geom.Sz(640, 360)), Transform: at(320, 180), Style: draw.Style{Tint: draw.TintNRGBA(0, 0, 0, 160)}},
		{Sprite: draw.Solid(geom.Sz(240, 80)), Transform: at(320, 180), Style: draw.Style{Tint: draw.TintNRGBA(240, 240, 240, 255)}},
	})
}
