package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var _ ui.Widget = (*ui.Image)(nil)

func TestImage_Measure(t *testing.T) {
	t.Run("the size of the sprite for the zero size", func(t *testing.T) {
		var image *ui.Image
		g, root := start(t, func(textures *engine.Textures) ui.Widget {
			image = &ui.Image{NineSlice: ui.FlatBox(textures, ui.FlatBoxOptions{Radius: 6})}

			return &ui.Anchor{Child: image}
		})

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, image).Size(), geom.SzU(13.0))
	})
	t.Run("the size it is given", func(t *testing.T) {
		var image *ui.Image
		g, root := start(t, func(textures *engine.Textures) ui.Widget {
			image = &ui.Image{NineSlice: ui.FlatBox(textures, ui.FlatBoxOptions{Radius: 6}), Size: geom.Sz(40.0, 20)}

			return &ui.Anchor{Child: image}
		})

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, image).Size(), geom.Sz(40.0, 20))
	})
}

func TestImage_Draw(t *testing.T) {
	t.Run("stretches the picture over the bounds", func(t *testing.T) {
		g, _ := start(t, func(textures *engine.Textures) ui.Widget {
			return &ui.Anchor{Child: &ui.Image{NineSlice: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: panelFill}), Size: geom.SzU(40.0), Style: &ui.ImageStyle{}}}
		})

		g.Step(1)
		picture := g.Capture()
		assert.Equal(t, picture.RGBAAt(300, 160), opaque(panelFill))
		assert.Equal(t, picture.RGBAAt(339, 199), opaque(panelFill))
		assert.Equal(t, picture.RGBAAt(340, 200), opaque(background))
	})
	t.Run("draws in the tint and the filter of the theme", func(t *testing.T) {
		g, _ := start(t, func(textures *engine.Textures) ui.Widget {
			return &ui.Anchor{Child: &ui.Image{NineSlice: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: panelFill}), Size: geom.SzU(40.0)}}
		})

		g.Step(1)
		assert.NotEmpty(t, g.Commands())
		for _, command := range g.Commands() {
			assert.Equal(t, command.Style.Tint, imageTint)
			assert.Equal(t, command.Style.Filter, draw.FilterNearest)
		}
	})
	t.Run("draws in a style of its own", func(t *testing.T) {
		g, _ := start(t, func(textures *engine.Textures) ui.Widget {
			return &ui.Anchor{Child: &ui.Image{NineSlice: ui.FlatBox(textures, ui.FlatBoxOptions{Fill: panelFill}), Size: geom.SzU(40.0), Style: &ui.ImageStyle{}}}
		})

		g.Step(1)
		for _, command := range g.Commands() {
			assert.Equal(t, command.Style.Tint, draw.Color{})
			assert.Equal(t, command.Style.Filter, draw.Filter(0))
		}
	})
}
