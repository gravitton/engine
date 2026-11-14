package draw_test

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
)

func TestTintNRGBA(t *testing.T) {
	t.Run("keeps the color", func(t *testing.T) {
		assert.Equal(t, draw.TintNRGBA(230, 90, 60, 128).NRGBA(), color.NRGBA{R: 230, G: 90, B: 60, A: 128})
	})
	t.Run("round-trips every channel value", func(t *testing.T) {
		for v := range 256 {
			c := uint8(v)

			assert.Equal(t, draw.TintNRGBA(c, 255-c, c/2, c).NRGBA(), color.NRGBA{R: c, G: 255 - c, B: c / 2, A: c})
		}
	})
}

func TestTint_NRGBA(t *testing.T) {
	assert.Equal(t, draw.Tint{}.NRGBA(), color.NRGBA{R: 255, G: 255, B: 255, A: 255})
}
