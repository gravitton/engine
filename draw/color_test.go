package draw_test

import (
	"encoding/json"
	"image/color"
	"math"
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

func TestTransparent(t *testing.T) {
	assert.Equal(t, draw.Transparent().NRGBA(), color.NRGBA{})
}

func TestParseColor(t *testing.T) {
	t.Run("round-trips the text String prints", func(t *testing.T) {
		for _, c := range []draw.Color{{}, draw.RGB(1, 2, 3), draw.NRGBA(230, 90, 60, 128), draw.Transparent()} {
			parsed, err := draw.ParseColor(c.String())

			assert.NoError(t, err, c.String()+": ")
			assert.Equal(t, parsed, c, c.String()+": ")
		}
	})
	t.Run("is opaque for six digits", func(t *testing.T) {
		parsed, err := draw.ParseColor("#e65a3c")

		assert.NoError(t, err)
		assert.Equal(t, parsed, draw.RGB(230, 90, 60))
	})
	t.Run("is opaque for three digits, each doubled", func(t *testing.T) {
		parsed, err := draw.ParseColor("#f80")

		assert.NoError(t, err)
		assert.Equal(t, parsed, draw.RGB(255, 136, 0))
	})
	t.Run("takes the digits in upper case", func(t *testing.T) {
		parsed, err := draw.ParseColor("#E65A3C80")

		assert.NoError(t, err)
		assert.Equal(t, parsed, draw.NRGBA(230, 90, 60, 128))
	})
	t.Run("any other text is an error", func(t *testing.T) {
		for _, text := range []string{"", "#", "e65a3c", "#f8", "#f80c", "#e65a3", "#e65a3c8", "#e65a3c80ff", "#e65a3g", "#+65a3c", "#e6_5a3c", "orange"} {
			parsed, err := draw.ParseColor(text)

			assert.Error(t, err, text+": ")
			assert.Equal(t, parsed, draw.Color{}, text+": ")
		}
	})
}

func FuzzParseColor(f *testing.F) {
	f.Add("#e65a3c80")
	f.Add("#E65A3C")
	f.Add("#f80")
	f.Add("orange")
	f.Fuzz(func(t *testing.T, text string) {
		parsed, err := draw.ParseColor(text)
		if err != nil {
			return
		}

		again, err := draw.ParseColor(parsed.String())
		assert.NoError(t, err, text+": ")
		assert.Equal(t, again, parsed, text+": ")
	})
}

func TestColor_WithAlpha(t *testing.T) {
	t.Run("replaces the alpha alone", func(t *testing.T) {
		assert.Equal(t, draw.RGB(230, 90, 60).WithAlpha(0.5), draw.NRGBA(230, 90, 60, 128))
	})
	t.Run("is opaque at one and transparent at zero", func(t *testing.T) {
		assert.Equal(t, draw.NRGBA(230, 90, 60, 0).WithAlpha(1), draw.RGB(230, 90, 60))
		assert.Equal(t, draw.RGB(230, 90, 60).WithAlpha(0), draw.NRGBA(230, 90, 60, 0))
	})
	t.Run("clamps an opacity beyond either end", func(t *testing.T) {
		assert.Equal(t, draw.Color{}.WithAlpha(1.25), draw.Color{})
		assert.Equal(t, draw.Color{}.WithAlpha(-0.25), draw.NRGBA(255, 255, 255, 0))
		assert.Equal(t, draw.Color{}.WithAlpha(math.Inf(1)), draw.Color{})
	})
	t.Run("is transparent for NaN", func(t *testing.T) {
		assert.Equal(t, draw.Color{}.WithAlpha(math.NaN()), draw.NRGBA(255, 255, 255, 0))
	})
	t.Run("rounds to the nearest alpha for every alpha", func(t *testing.T) {
		for v := range 256 {
			a := uint8(v)

			assert.Equal(t, draw.Color{}.WithAlpha(float64(a)/255).NRGBA().A, a)
		}
	})
}

func TestColor_Multiply(t *testing.T) {
	t.Run("multiplies every channel", func(t *testing.T) {
		assert.Equal(t, draw.NRGBA(255, 128, 0, 255).Multiply(draw.NRGBA(128, 128, 255, 128)), draw.NRGBA(128, 64, 0, 128))
	})
	t.Run("keeps the color for opaque white", func(t *testing.T) {
		c := draw.NRGBA(230, 90, 60, 128)

		assert.Equal(t, c.Multiply(draw.Color{}), c)
	})
	t.Run("is the same in either order", func(t *testing.T) {
		a, b := draw.NRGBA(230, 90, 60, 128), draw.NRGBA(24, 200, 140, 77)

		assert.Equal(t, a.Multiply(b), b.Multiply(a))
	})
	t.Run("rounds the product of every pair of channels to the nearest", func(t *testing.T) {
		for x := range 256 {
			for y := range 256 {
				product := draw.NRGBA(uint8(x), 0, 0, 0).Multiply(draw.NRGBA(uint8(y), 0, 0, 0)).NRGBA().R

				assert.Equal(t, product, uint8(math.Round(float64(x*y)/255)))
			}
		}
	})
}

func TestColor_MultiplyAlpha(t *testing.T) {
	t.Run("multiplies the alpha alone", func(t *testing.T) {
		assert.Equal(t, draw.NRGBA(230, 90, 60, 200).MultiplyAlpha(0.5), draw.NRGBA(230, 90, 60, 100))
	})
	t.Run("keeps the color at one and is transparent at zero", func(t *testing.T) {
		assert.Equal(t, draw.NRGBA(230, 90, 60, 128).MultiplyAlpha(1), draw.NRGBA(230, 90, 60, 128))
		assert.Equal(t, draw.NRGBA(230, 90, 60, 128).MultiplyAlpha(0), draw.NRGBA(230, 90, 60, 0))
	})
	t.Run("clamps a factor beyond either end", func(t *testing.T) {
		assert.Equal(t, draw.NRGBA(230, 90, 60, 128).MultiplyAlpha(1.25), draw.NRGBA(230, 90, 60, 128))
		assert.Equal(t, draw.NRGBA(230, 90, 60, 128).MultiplyAlpha(-0.25), draw.NRGBA(230, 90, 60, 0))
		assert.Equal(t, draw.NRGBA(230, 90, 60, 128).MultiplyAlpha(math.Inf(1)), draw.NRGBA(230, 90, 60, 128))
	})
	t.Run("is transparent for NaN", func(t *testing.T) {
		assert.Equal(t, draw.Color{}.MultiplyAlpha(math.NaN()), draw.NRGBA(255, 255, 255, 0))
	})
	t.Run("agrees with WithAlpha for an opaque color", func(t *testing.T) {
		for v := range 256 {
			opacity := float64(v) / 255

			assert.Equal(t, draw.RGB(230, 90, 60).MultiplyAlpha(opacity), draw.RGB(230, 90, 60).WithAlpha(opacity))
		}
	})
	t.Run("rounds the product of every alpha and level to the nearest", func(t *testing.T) {
		for x := range 256 {
			for y := range 256 {
				product := draw.NRGBA(0, 0, 0, uint8(x)).MultiplyAlpha(float64(y) / 255).NRGBA().A

				assert.Equal(t, product, uint8(math.Round(float64(x*y)/255)))
			}
		}
	})
}

func TestColor_Lerp(t *testing.T) {
	from, to := draw.NRGBA(230, 90, 60, 255), draw.NRGBA(30, 190, 61, 0)

	t.Run("is the color at zero and the tint at one", func(t *testing.T) {
		assert.Equal(t, from.Lerp(to, 0), from)
		assert.Equal(t, from.Lerp(to, 1), to)
	})
	t.Run("is halfway every channel at a half, rounded", func(t *testing.T) {
		assert.Equal(t, from.Lerp(to, 0.5), draw.NRGBA(130, 140, 61, 128))
	})
	t.Run("clamps a t beyond either end", func(t *testing.T) {
		assert.Equal(t, from.Lerp(to, -1), from)
		assert.Equal(t, from.Lerp(to, 2), to)
	})
	t.Run("is the color for NaN", func(t *testing.T) {
		assert.Equal(t, from.Lerp(to, math.NaN()), from)
	})
	t.Run("agrees with WithAlpha on the alpha", func(t *testing.T) {
		for v := range 9 {
			fraction := float64(v) / 8

			assert.Equal(t, from.Lerp(from.WithAlpha(0), fraction).NRGBA().A, from.WithAlpha(1-fraction).NRGBA().A)
		}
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
		for _, c := range []draw.Color{{}, draw.RGB(1, 2, 3), draw.NRGBA(230, 90, 60, 128), draw.Transparent()} {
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

		assert.Allocates(t, func() {
			sinkString = c.String()
		}, 1)
	})
}

func TestColor_JSON(t *testing.T) {
	t.Run("wire format is the text String prints", func(t *testing.T) {
		assert.JSON(t, draw.NRGBA(230, 90, 60, 128), `"#e65a3c80"`)
	})
	t.Run("round-trip", func(t *testing.T) {
		for _, value := range []draw.Color{{}, draw.RGB(1, 2, 3), draw.NRGBA(230, 90, 60, 128)} {
			data, err := json.Marshal(value)
			assert.NoError(t, err)

			var decoded draw.Color
			assert.NoError(t, json.Unmarshal(data, &decoded))
			assert.Equal(t, decoded, value, value.String()+": ")
		}
	})
	t.Run("an unknown color is an error", func(t *testing.T) {
		var decoded draw.Color

		assert.Error(t, json.Unmarshal([]byte(`"orange"`), &decoded))
	})
}

var sinkString string
