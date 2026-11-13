package render_test

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/render"
)

var (
	dark               = color.NRGBA{R: 24, G: 24, B: 40, A: 255}
	darkPremultiplied  = color.RGBA{R: 24, G: 24, B: 40, A: 255}
	faint              = color.NRGBA{R: 128, A: 64}
	faintPremultiplied = color.RGBA{R: 32, A: 64}
)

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

func flushed(renderer *render.Renderer) driver.Frame {
	var frame driver.Frame
	renderer.Flush(&frame)

	return frame
}
