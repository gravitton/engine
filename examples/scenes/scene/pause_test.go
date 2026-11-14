package scene_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

func TestPause_Tick(t *testing.T) {
	t.Run("covers the screen until its time is up", func(t *testing.T) {
		d := screen()

		assert.NoError(t, d.Step(start(t, &scene.Pause{}), scene.PauseTicks-1))
		assert.Equal(t, sprites(d), 2)
	})
	t.Run("pops at its end", func(t *testing.T) {
		d := screen()

		assert.ErrorIs(t, d.Step(start(t, &scene.Pause{}), scene.PauseTicks), driver.ErrQuit)
	})
}

func TestPause_Draw(t *testing.T) {
	d := screen()

	assert.NoError(t, d.Step(start(t, &scene.Pause{}), 1))
	assert.Equal(t, corner(d, 0), geom.Pt[float32](0, 0))
	assert.Equal(t, d.Frame.Vertices[2].Position, geom.Pt[float32](640, 360))
	assert.Equal(t, d.Frame.Vertices[0].Color.A, uint8(160))
}
