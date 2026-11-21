package draw_test

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
)

func TestNRGBA(t *testing.T) {
	t.Run("keeps the color", func(t *testing.T) {
		assert.Equal(t, draw.NRGBA(230, 90, 60, 128).NRGBA(), color.NRGBA{R: 230, G: 90, B: 60, A: 128})
	})
	t.Run("round-trips every channel value", func(t *testing.T) {
		for v := range 256 {
			c := uint8(v)

			assert.Equal(t, draw.NRGBA(c, 255-c, c/2, c).NRGBA(), color.NRGBA{R: c, G: 255 - c, B: c / 2, A: c})
		}
	})
	t.Run("is the zero color for opaque white", func(t *testing.T) {
		assert.Equal(t, draw.NRGBA(255, 255, 255, 255), draw.Color{})
	})
}

func TestRGB(t *testing.T) {
	assert.Equal(t, draw.RGB(230, 90, 60), draw.NRGBA(230, 90, 60, 255))
}

func TestColorFrom(t *testing.T) {
	t.Run("is the color of the channels", func(t *testing.T) {
		assert.Equal(t, draw.ColorFrom(color.NRGBA{R: 230, G: 90, B: 60, A: 128}), draw.NRGBA(230, 90, 60, 128))
	})
	t.Run("round-trips the color", func(t *testing.T) {
		fill := color.NRGBA{R: 24, G: 24, B: 40, A: 255}

		assert.Equal(t, draw.ColorFrom(fill).NRGBA(), fill)
	})
}

func TestColor_NRGBA(t *testing.T) {
	assert.Equal(t, draw.Color{}.NRGBA(), color.NRGBA{R: 255, G: 255, B: 255, A: 255})
}

func TestColor_String(t *testing.T) {
	t.Run("is the channels in hexadecimal", func(t *testing.T) {
		assert.Equal(t, draw.NRGBA(230, 90, 60, 128).String(), "#e65a3c80")
	})
	t.Run("is opaque white for the zero color", func(t *testing.T) {
		assert.Equal(t, draw.Color{}.String(), "#ffffffff")
	})
}
