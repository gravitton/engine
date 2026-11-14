package scene_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

func TestTitle_Tick(t *testing.T) {
	t.Run("shows the title until its time is up", func(t *testing.T) {
		d := screen()

		assert.NoError(t, d.Step(start(t, &scene.Title{}), scene.TitleTicks-1))
		assert.Equal(t, sprites(d), 1)
	})
	t.Run("gives way to the play", func(t *testing.T) {
		d := screen()

		assert.NoError(t, d.Step(start(t, &scene.Title{}), scene.TitleTicks))
		assert.Equal(t, sprites(d), 2)
	})
}

func TestTitle_Draw(t *testing.T) {
	d := screen()

	assert.NoError(t, d.Step(start(t, &scene.Title{}), 1))
	assert.Equal(t, corner(d, 0), geom.Pt[float32](200, 140))
	assert.Length(t, d.Frame.Clears, 1)
}
