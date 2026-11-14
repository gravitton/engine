package render_test

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/render"
	geom "github.com/gravitton/geometry"
)

var (
	dark               = color.NRGBA{R: 24, G: 24, B: 40, A: 255}
	darkPremultiplied  = color.RGBA{R: 24, G: 24, B: 40, A: 255}
	faint              = color.NRGBA{R: 128, A: 64}
	faintPremultiplied = color.RGBA{R: 32, A: 64}
	white              = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	unit               = render.Solid(geom.Sz(1, 1))
)

func TestList_Screen(t *testing.T) {
	t.Run("returns the size the renderer was given", func(t *testing.T) {
		var renderer render.Renderer
		renderer.Resize(geom.Sz(1280, 720))

		assert.Equal(t, renderer.List().Screen(), geom.Sz(1280, 720))
	})
	t.Run("returns zero before a resize", func(t *testing.T) {
		var renderer render.Renderer

		assert.Equal(t, renderer.List().Screen(), geom.Size[int]{})
	})
}

func TestList_Raise(t *testing.T) {
	t.Run("draws what follows above every order before", func(t *testing.T) {
		var renderer render.Renderer
		list := renderer.List()
		list.Sprite(unit, at(0), render.Style{Order: 9})
		list.Raise()
		list.Sprite(unit, at(1), render.Style{Order: -9})

		assert.Equal(t, origins(flushed(&renderer)), []float32{0, 1})
	})
	t.Run("starts every frame on the first layer", func(t *testing.T) {
		var renderer render.Renderer
		list := renderer.List()
		list.Raise()
		renderer.Flush(&driver.Frame{})
		list.Sprite(unit, at(0), render.Style{Order: 1})
		list.Sprite(unit, at(1), render.Style{})

		assert.Equal(t, origins(flushed(&renderer)), []float32{1, 0})
	})
}

func TestList_Clear(t *testing.T) {
	t.Run("records the color", func(t *testing.T) {
		var renderer render.Renderer
		renderer.List().Clear(dark)

		assert.Equal(t, flushed(&renderer).Clears, []driver.Clear{{Color: darkPremultiplied}})
	})
	t.Run("premultiplies a translucent color", func(t *testing.T) {
		var renderer render.Renderer
		renderer.List().Clear(faint)

		assert.Equal(t, flushed(&renderer).Clears, []driver.Clear{{Color: faintPremultiplied}})
	})
	t.Run("agrees with the standard model", func(t *testing.T) {
		for a := 0; a < 256; a += 15 {
			for v := 0; v < 256; v += 15 {
				c := color.NRGBA{R: uint8(v), G: uint8(255 - v), B: uint8(v / 2), A: uint8(a)}
				var renderer render.Renderer
				renderer.List().Clear(c)

				assert.Equal(t, flushed(&renderer).Clears[0].Color, color.RGBAModel.Convert(c).(color.RGBA))
			}
		}
	})
	t.Run("records every clear in order", func(t *testing.T) {
		var renderer render.Renderer
		renderer.List().Clear(dark)
		renderer.List().Clear(faint)

		assert.Equal(t, flushed(&renderer).Clears, []driver.Clear{{Color: darkPremultiplied}, {Color: faintPremultiplied}})
	})
}

func TestList_Sprite(t *testing.T) {
	t.Run("centres the corners on the origin, clockwise from the top-left", func(t *testing.T) {
		var renderer render.Renderer
		transform := geom.IdentityMatrix[float32]().Translate(10, 20).Scale(2, 3)
		renderer.List().Sprite(render.Solid(geom.Sz(4, 5)), transform, render.Style{})

		assert.Equal(t, positions(flushed(&renderer)), []geom.Point[float32]{
			geom.Pt[float32](6, 12.5), geom.Pt[float32](14, 12.5), geom.Pt[float32](14, 27.5), geom.Pt[float32](6, 27.5),
		})
	})
	t.Run("spans the size of the region wherever it starts", func(t *testing.T) {
		var renderer render.Renderer
		region := render.Sprite{Region: geom.BoxFromSize(geom.Sz(4, 5)).Translate(geom.Vec(7, 7))}
		renderer.List().Sprite(region, geom.IdentityMatrix[float32](), render.Style{})

		assert.Equal(t, positions(flushed(&renderer))[2], geom.Pt[float32](2, 2.5))
	})
	t.Run("colors every corner with the tint", func(t *testing.T) {
		var renderer render.Renderer
		renderer.List().Sprite(unit, at(0), render.Style{Tint: render.TintNRGBA(24, 24, 40, 255)})

		assert.Equal(t, colors(flushed(&renderer)), []color.RGBA{darkPremultiplied, darkPremultiplied, darkPremultiplied, darkPremultiplied})
	})
	t.Run("draws white untinted", func(t *testing.T) {
		var renderer render.Renderer
		renderer.List().Sprite(unit, at(0), render.Style{})

		assert.Equal(t, colors(flushed(&renderer)), []color.RGBA{white, white, white, white})
	})
}

func at(x float32) geom.Matrix[float32] {
	return geom.TranslationMatrix[float32](x, 0)
}

func flushed(renderer *render.Renderer) driver.Frame {
	var frame driver.Frame
	renderer.Flush(&frame)

	return frame
}

func origins(frame driver.Frame) []float32 {
	var xs []float32
	for i := 0; i < len(frame.Vertices); i += 4 {
		xs = append(xs, (frame.Vertices[i].Position.X+frame.Vertices[i+2].Position.X)/2)
	}

	return xs
}

func positions(frame driver.Frame) []geom.Point[float32] {
	var points []geom.Point[float32]
	for _, vertex := range frame.Vertices {
		points = append(points, vertex.Position)
	}

	return points
}

func colors(frame driver.Frame) []color.RGBA {
	var result []color.RGBA
	for _, vertex := range frame.Vertices {
		result = append(result, vertex.Color)
	}

	return result
}
