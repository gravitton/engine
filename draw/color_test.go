package draw_test

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
)

var sinkString string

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

func TestColor_RGBA(t *testing.T) {
	t.Run("is the channels in sixteen bits for an opaque color", func(t *testing.T) {
		r, g, b, a := draw.RGB(230, 90, 60).RGBA()

		assert.Equal(t, [4]uint32{r, g, b, a}, [4]uint32{0xe6e6, 0x5a5a, 0x3c3c, 0xffff})
	})
	t.Run("is zero for a transparent color", func(t *testing.T) {
		r, g, b, a := draw.NRGBA(230, 90, 60, 0).RGBA()

		assert.Equal(t, [4]uint32{r, g, b, a}, [4]uint32{})
	})
	t.Run("agrees with the standard library's color", func(t *testing.T) {
		for _, c := range []draw.Color{{}, draw.RGB(1, 2, 3), draw.NRGBA(230, 90, 60, 128), draw.NRGBA(0, 0, 0, 0)} {
			assert.Equal(t, color.NRGBAModel.Convert(c), color.Color(c.NRGBA()), c.String()+": ")
		}
	})
}

func TestColor_String(t *testing.T) {
	t.Run("is the channels in hexadecimal", func(t *testing.T) {
		assert.Equal(t, draw.NRGBA(230, 90, 60, 128).String(), "#e65a3c80")
	})
	t.Run("is opaque white for the zero color", func(t *testing.T) {
		assert.Equal(t, draw.Color{}.String(), "#ffffffff")
	})
	t.Run("allocates only the string", func(t *testing.T) {
		c := draw.NRGBA(230, 90, 60, 128)

		allocations := testing.AllocsPerRun(100, func() {
			sinkString = c.String()
		})

		assert.Equal(t, allocations, 1.0)
	})
}
