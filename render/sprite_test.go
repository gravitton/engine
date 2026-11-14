package render_test

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/render"
	geom "github.com/gravitton/geometry"
)

func TestSolid(t *testing.T) {
	assert.Equal(t, render.Solid(geom.Sz(4, 5)).Region, geom.BoxFromSize(geom.Sz(4, 5)))
}

func TestTintNRGBA(t *testing.T) {
	cases := []struct {
		name       string
		r, g, b, a uint8
		expected   color.RGBA
	}{
		{"keeps an opaque color", 230, 90, 60, 255, color.RGBA{R: 230, G: 90, B: 60, A: 255}},
		{"premultiplies by the alpha, the low bits dropped", 255, 128, 1, 128, color.RGBA{R: 128, G: 64, B: 0, A: 128}},
		{"is transparent black at zero alpha", 255, 255, 255, 0, color.RGBA{}},
		{"is white at full channels", 255, 255, 255, 255, white},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, tinted(render.TintNRGBA(c.r, c.g, c.b, c.a)), c.expected)
		})
	}
}

func tinted(tint render.Tint) color.RGBA {
	var renderer render.Renderer
	renderer.List().Sprite(unit, at(0), render.Style{Tint: tint})

	return flushed(&renderer).Vertices[0].Color
}
