package scene_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

func TestBanner_Tick(t *testing.T) {
	t.Run("shows until its time is up", func(t *testing.T) {
		g := start(t, &scene.Banner{})

		g.step(scene.BannerTicks - 1)
		assert.Length(t, g.recording.Commands, 1)
	})
	t.Run("pops at its end", func(t *testing.T) {
		g := start(t, &scene.Banner{})

		g.quits(scene.BannerTicks)
	})
}

func TestBanner_Draw(t *testing.T) {
	g := start(t, &scene.Banner{})

	g.step(1)
	assert.Equal(t, g.recording.Commands, []draw.Command{{
		Sprite:    draw.Solid(geom.Sz(640, 48)),
		Transform: at(320, 48),
		Style:     draw.Style{Tint: draw.TintNRGBA(240, 200, 60, 255)},
	}})
}
