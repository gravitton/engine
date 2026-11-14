package scene_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

func TestBanner_Tick(t *testing.T) {
	t.Run("shows until its time is up", func(t *testing.T) {
		d := screen()

		assert.NoError(t, d.Step(start(t, &scene.Banner{}), scene.BannerTicks-1))
		assert.Equal(t, sprites(d), 1)
	})
	t.Run("pops at its end", func(t *testing.T) {
		d := screen()

		assert.ErrorIs(t, d.Step(start(t, &scene.Banner{}), scene.BannerTicks), driver.ErrQuit)
	})
}

func TestBanner_Draw(t *testing.T) {
	d := screen()

	assert.NoError(t, d.Step(start(t, &scene.Banner{}), 1))
	assert.Equal(t, corner(d, 0), geom.Pt[float32](0, 24))
	assert.Equal(t, d.Frame.Vertices[2].Position, geom.Pt[float32](640, 72))
	assert.Equal(t, d.Frame.Vertices[0].Color.R, uint8(240))
}
