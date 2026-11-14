package scene_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

func TestBanner_Tick(t *testing.T) {
	t.Run("shows until its time is up", func(t *testing.T) {
		d := screen()
		e, recording := start(t, &scene.Banner{})

		assert.NoError(t, d.Step(e, scene.BannerTicks-1))
		assert.Length(t, recording.Commands, 1)
	})
	t.Run("pops at its end", func(t *testing.T) {
		d := screen()
		e, _ := start(t, &scene.Banner{})

		assert.ErrorIs(t, d.Step(e, scene.BannerTicks), driver.ErrQuit)
	})
}

func TestBanner_Draw(t *testing.T) {
	d := screen()
	e, recording := start(t, &scene.Banner{})

	assert.NoError(t, d.Step(e, 1))
	assert.Equal(t, recording.Commands, []draw.Command{{
		Sprite:    draw.Solid(geom.Sz(640, 48)),
		Transform: at(320, 48),
		Style:     draw.Style{Tint: draw.TintNRGBA(240, 200, 60, 255)},
	}})
}
