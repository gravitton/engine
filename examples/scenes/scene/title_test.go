package scene_test

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/scenes/scene"
	geom "github.com/gravitton/geometry"
)

func TestTitle_Tick(t *testing.T) {
	t.Run("shows the title until its time is up", func(t *testing.T) {
		g := start(t, &scene.Title{})

		g.step(scene.TitleTicks - 1)
		assert.Length(t, g.recording.Commands, 1)
	})
	t.Run("gives way to the play of its crate", func(t *testing.T) {
		g := start(t, &scene.Title{Crate: crate})

		g.step(scene.TitleTicks)
		assert.Equal(t, g.recording.Commands[0].Sprite, crate.Sprite())
	})
}

func TestTitle_Draw(t *testing.T) {
	g := start(t, &scene.Title{})

	g.step(1)
	assert.Equal(t, g.recording.Clears, []color.NRGBA{{R: 24, G: 24, B: 40, A: 255}})
	assert.Equal(t, g.recording.Commands, []draw.Command{{
		Sprite:    draw.Solid(geom.Sz(240, 80)),
		Transform: at(320, 180),
		Style:     draw.Style{Tint: draw.TintNRGBA(230, 90, 60, 255)},
	}})
}
