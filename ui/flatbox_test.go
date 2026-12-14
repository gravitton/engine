package ui_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

func TestFlatBox_NineSlice(t *testing.T) {
	t.Run("insets the corners by the radius, or the width where it is larger", func(t *testing.T) {
		cases := []struct {
			name   string
			box    ui.FlatBox
			insets int
		}{
			{"the radius", ui.FlatBox{Radius: 6, Width: 2}, 6},
			{"the width", ui.FlatBox{Radius: 2, Width: 5}, 5},
			{"one at least", ui.FlatBox{}, 1},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				var nineSlice ui.NineSlice
				startWith(t, func(textures *engine.Textures) {
					nineSlice = c.box.NineSlice(textures)
				})

				assert.Equal(t, nineSlice.Insets, geom.PadU(c.insets))
				assert.Equal(t, nineSlice.Sprite.Region.Size(), geom.SzU(2*c.insets+1))
			})
		}
	})
	t.Run("fills within the border and leaves the corners beyond the radius empty", func(t *testing.T) {
		fill, border := draw.RGB(200, 0, 0), draw.RGB(0, 0, 200)
		picture := captured(t, ui.FlatBox{Fill: fill, Border: border, Width: 2, Radius: 8})

		assert.Equal(t, picture.RGBAAt(320, 180), opaque(fill))
		assert.Equal(t, picture.RGBAAt(301, 180), opaque(border))
		assert.Equal(t, picture.RGBAAt(300, 160), opaque(background))
	})
	t.Run("mixes no other color into the edge of a box of no border", func(t *testing.T) {
		picture := captured(t, ui.FlatBox{Fill: draw.RGB(200, 0, 0), Radius: 8})

		for y := 160; y < 200; y++ {
			for x := 300; x < 340; x++ {
				_, green, blue, _ := picture.At(x, y).RGBA()
				assert.Equal(t, green, uint32(0))
				assert.Equal(t, blue, uint32(0))
			}
		}
	})
}

// startWith runs the setup of a game with nothing on the screen, handing the textures to the call.
func startWith(t *testing.T, call func(textures *engine.Textures)) {
	t.Helper()
	start(t, func(textures *engine.Textures) ui.Widget {
		call(textures)

		return nil
	})
}

// captured returns the screen of the box drawn as an image of forty points a side, centered.
func captured(t *testing.T, box ui.FlatBox) *image.RGBA {
	t.Helper()
	g, _ := start(t, func(textures *engine.Textures) ui.Widget {
		return &ui.Anchor{Child: &ui.Image{NineSlice: box.NineSlice(textures), Size: geom.SzU(40.0), Style: &ui.ImageStyle{}}}
	})
	g.Step(1)

	return g.Capture()
}

// opaque returns the color as the screen holds it, opaque.
func opaque(tint draw.Color) color.RGBA {
	value := tint.NRGBA()

	return color.RGBA{R: value.R, G: value.G, B: value.B, A: 255}
}
