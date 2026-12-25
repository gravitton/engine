package ui_test

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

func TestFlatBox(t *testing.T) {
	t.Run("insets the corners by the radius, or the width where it is larger", func(t *testing.T) {
		cases := []struct {
			name   string
			box    ui.FlatBoxOptions
			insets int
		}{
			{"the radius", ui.FlatBoxOptions{Radius: 6, Width: 2}, 6},
			{"the width", ui.FlatBoxOptions{Radius: 2, Width: 5}, 5},
			{"one at least", ui.FlatBoxOptions{}, 1},
			{"the chamfer and the width", ui.FlatBoxOptions{Chamfer: 6, Width: 2, Radius: 10}, 8},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				var nineSlice ui.NineSlice
				startWith(t, func(textures *engine.Textures) {
					nineSlice = ui.FlatBox(textures, c.box)
				})

				assert.Equal(t, nineSlice.Insets, geom.PadU(c.insets))
				assert.Equal(t, nineSlice.Sprite.Region.Size(), geom.SzU(2*c.insets+1))
			})
		}
	})
	t.Run("fills within the border and leaves the corners beyond the radius empty", func(t *testing.T) {
		fill, border := draw.RGB(200, 0, 0), draw.RGB(0, 0, 200)
		picture := captured(t, ui.FlatBoxOptions{Fill: fill, Border: border, Width: 2, Radius: 8})

		assert.Equal(t, picture.RGBAAt(320, 180), opaque(fill))
		assert.Equal(t, picture.RGBAAt(301, 180), opaque(border))
		assert.Equal(t, picture.RGBAAt(300, 160), opaque(background))
	})
	t.Run("cuts the corners straight across by the chamfer", func(t *testing.T) {
		fill, border := draw.RGB(200, 0, 0), draw.RGB(0, 0, 200)
		picture := captured(t, ui.FlatBoxOptions{Fill: fill, Border: border, Width: 2, Chamfer: 10})

		assert.Equal(t, picture.RGBAAt(320, 180), opaque(fill))
		assert.Equal(t, picture.RGBAAt(301, 180), opaque(border))
		assert.Equal(t, picture.RGBAAt(303, 163), opaque(background))
		assert.Equal(t, picture.RGBAAt(310, 170), opaque(fill))
	})
	t.Run("keeps the corners out of the set square", func(t *testing.T) {
		fill, border := draw.RGB(200, 0, 0), draw.RGB(0, 0, 200)
		corners := draw.Corners{TopLeft: true, BottomRight: true}
		for _, options := range []ui.FlatBoxOptions{
			{Fill: fill, Border: border, Width: 2, Chamfer: 10, Corners: corners},
			{Fill: fill, Border: border, Width: 2, Radius: 10, Corners: corners},
		} {
			picture := captured(t, options)

			assert.Equal(t, picture.RGBAAt(300, 160), opaque(background))
			assert.Equal(t, picture.RGBAAt(339, 199), opaque(background))
			assert.Equal(t, picture.RGBAAt(339, 160), opaque(border))
			assert.Equal(t, picture.RGBAAt(300, 199), opaque(border))
			assert.Equal(t, picture.RGBAAt(337, 162), opaque(fill))
			assert.Equal(t, picture.RGBAAt(302, 197), opaque(fill))
		}
	})
	t.Run("is as sharp as a dense display, and as large", func(t *testing.T) {
		fill, border := draw.RGB(200, 0, 0), draw.RGB(0, 0, 200)
		var box ui.NineSlice
		g, _ := start(t, func(textures *engine.Textures) ui.Widget {
			box = ui.FlatBox(textures, ui.FlatBoxOptions{Fill: fill, Border: border, Width: 1, Chamfer: 10})

			return &ui.Anchor{Child: &ui.Image{NineSlice: box, Size: geom.SzU(40.0), Style: &ui.ImageStyle{}}}
		})
		g.Input.Screen, g.Input.Scale = g.Input.Screen.Scale(2), 2
		g.Step(1)

		picture := g.Capture()
		assert.Equal(t, picture.RGBAAt(600, 360), opaque(border))
		assert.Equal(t, picture.RGBAAt(601, 360), opaque(border))
		assert.Equal(t, picture.RGBAAt(602, 360), opaque(fill))
		assert.Equal(t, picture.RGBAAt(609, 329), opaque(background))
		assert.NotEqual(t, picture.RGBAAt(610, 329), picture.RGBAAt(611, 329))
		assert.Equal(t, g.Commands()[0].Sprite.Region.Size(), geom.SzU(22))
	})
	t.Run("keeps its border whole where its bounds end within a pixel", func(t *testing.T) {
		fill, border := draw.RGB(200, 0, 0), draw.RGB(0, 0, 200)
		for _, scale := range []float64{1, 1.5, 2} {
			for _, part := range []float64{0.1, 0.25, 0.5, 0.75, 0.9} {
				g, _ := start(t, func(textures *engine.Textures) ui.Widget {
					box := ui.FlatBox(textures, ui.FlatBoxOptions{Fill: fill, Border: border, Width: 1, Chamfer: 8, Corners: draw.Corners{TopLeft: true}})

					return &ui.Anchor{X: ui.AlignStart, Y: ui.AlignStart, Child: &ui.Image{NineSlice: box, Size: geom.SzU(40 + part), Style: &ui.ImageStyle{}}}
				})
				g.Input.Screen, g.Input.Scale = g.Input.Screen.Scale(scale), scale
				g.Step(1)

				picture, last := g.Capture(), int(math.Round((40+part)*scale))-1
				for at := range last + 1 {
					assert.Equal(t, picture.RGBAAt(at, last), opaque(border))
					assert.Equal(t, picture.RGBAAt(last, at), opaque(border))
					assert.Equal(t, picture.RGBAAt(at, last+1), opaque(background))
					assert.Equal(t, picture.RGBAAt(last+1, at), opaque(background))
				}
				within := last - int(math.Round(scale))
				for at := int(10 * scale); at <= within; at++ {
					assert.Equal(t, picture.RGBAAt(at, within), opaque(fill))
					assert.Equal(t, picture.RGBAAt(within, at), opaque(fill))
				}
			}
		}
	})
	t.Run("mixes no other color into the edge of a box of no border", func(t *testing.T) {
		picture := captured(t, ui.FlatBoxOptions{Fill: draw.RGB(200, 0, 0), Radius: 8})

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
func captured(t *testing.T, box ui.FlatBoxOptions) *image.RGBA {
	t.Helper()
	g, _ := start(t, func(textures *engine.Textures) ui.Widget {
		return &ui.Anchor{Child: &ui.Image{NineSlice: ui.FlatBox(textures, box), Size: geom.SzU(40.0), Style: &ui.ImageStyle{}}}
	})
	g.Step(1)

	return g.Capture()
}

// opaque returns the color as the screen holds it, opaque.
func opaque(tint draw.Color) color.RGBA {
	value := tint.NRGBA()

	return color.RGBA{R: value.R, G: value.G, B: value.B, A: 255}
}
