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
		d := screen()
		e, recording := start(t, &scene.Title{})

		assert.NoError(t, d.Step(e, scene.TitleTicks-1))
		assert.Length(t, recording.Commands, 1)
	})
	t.Run("gives way to the play", func(t *testing.T) {
		d := screen()
		e, recording := start(t, &scene.Title{})

		assert.NoError(t, d.Step(e, scene.TitleTicks))
		assert.Length(t, recording.Commands, 2)
	})
}

func TestTitle_Draw(t *testing.T) {
	d := screen()
	e, recording := start(t, &scene.Title{})

	assert.NoError(t, d.Step(e, 1))
	assert.Equal(t, recording.Clears, []color.NRGBA{{R: 24, G: 24, B: 40, A: 255}})
	assert.Equal(t, recording.Commands, []draw.Command{{
		Sprite:    draw.Solid(geom.Sz(240, 80)),
		Transform: at(320, 180),
		Style:     draw.Style{Tint: draw.TintNRGBA(230, 90, 60, 255)},
	}})
}
