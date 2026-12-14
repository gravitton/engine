package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var _ ui.Widget = (*ui.Image)(nil)

func TestImage_Measure(t *testing.T) {
	t.Run("the size of the sprite for the zero size", func(t *testing.T) {
		var image *ui.Image
		g, root := start(t, func(textures *engine.Textures) ui.Widget {
			image = &ui.Image{NineSlice: ui.FlatBox{Radius: 6}.NineSlice(textures)}

			return &ui.Anchor{Child: image}
		})

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, image).Size(), geom.SzU(13.0))
	})
	t.Run("the size it is given", func(t *testing.T) {
		var image *ui.Image
		g, root := start(t, func(textures *engine.Textures) ui.Widget {
			image = &ui.Image{NineSlice: ui.FlatBox{Radius: 6}.NineSlice(textures), Size: geom.Sz(40.0, 20)}

			return &ui.Anchor{Child: image}
		})

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, image).Size(), geom.Sz(40.0, 20))
	})
}

func TestImage_Draw(t *testing.T) {
	picture := captured(t, ui.FlatBox{Fill: panelFill})

	assert.Equal(t, picture.RGBAAt(300, 160), opaque(panelFill))
	assert.Equal(t, picture.RGBAAt(339, 199), opaque(panelFill))
	assert.Equal(t, picture.RGBAAt(340, 200), opaque(background))
}
