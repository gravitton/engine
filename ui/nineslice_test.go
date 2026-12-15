package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

func TestNineSlice_Draw(t *testing.T) {
	sprite := draw.SolidSprite(geom.Sz(9, 9))

	t.Run("cuts the sprite into nine parts, the corners one point a texel", func(t *testing.T) {
		var target recorder
		ui.NineSlice{Sprite: sprite, Insets: geom.PadU(3)}.Draw(&target, geom.BoxFromSize(geom.Sz(30.0, 20)), draw.Style{})

		assert.Equal(t, target.regions(), []geom.Box[int]{
			box(0, 0, 3, 3), box(3, 0, 6, 3), box(6, 0, 9, 3),
			box(0, 3, 3, 6), box(3, 3, 6, 6), box(6, 3, 9, 6),
			box(0, 6, 3, 9), box(3, 6, 6, 9), box(6, 6, 9, 9),
		})
		assert.Equal(t, target.covered(), []geom.Box[float64]{
			boxOf(0, 0, 3, 3), boxOf(3, 0, 27, 3), boxOf(27, 0, 30, 3),
			boxOf(0, 3, 3, 17), boxOf(3, 3, 27, 17), boxOf(27, 3, 30, 17),
			boxOf(0, 17, 3, 20), boxOf(3, 17, 27, 20), boxOf(27, 17, 30, 20),
		})
	})
	t.Run("draws in the style", func(t *testing.T) {
		var target recorder
		style := draw.Style{Order: 3, Tint: draw.RGB(1, 2, 3)}
		ui.NineSlice{Sprite: sprite, Insets: geom.PadU(3)}.Draw(&target, geom.BoxFromSize(geom.Sz(30.0, 20)), style)

		for _, drawn := range target {
			assert.Equal(t, drawn.style, style)
		}
	})
	t.Run("shrinks the insets in proportion where the bounds are smaller", func(t *testing.T) {
		var target recorder
		ui.NineSlice{Sprite: sprite, Insets: geom.PadU(3)}.Draw(&target, geom.BoxFromSize(geom.Sz(4.0, 12)), draw.Style{})

		covered := target.covered()
		assert.Equal(t, covered[0], boxOf(0, 0, 2, 2))
		assert.Equal(t, covered[len(covered)-1], boxOf(2, 10, 4, 12))
	})
	t.Run("leaves out the parts of no area", func(t *testing.T) {
		var target recorder
		ui.NineSlice{Sprite: sprite, Insets: geom.PadU(3)}.Draw(&target, geom.BoxFromSize(geom.Sz(6.0, 12)), draw.Style{})

		assert.Length(t, target, 6)
	})
	t.Run("stretches the whole sprite with no insets", func(t *testing.T) {
		var target recorder
		ui.NineSlice{Sprite: sprite}.Draw(&target, geom.BoxFromSize(geom.Sz(30.0, 20)), draw.Style{})

		assert.Equal(t, target.covered(), []geom.Box[float64]{boxOf(0, 0, 30, 20)})
	})
	t.Run("draws nothing over bounds inside out", func(t *testing.T) {
		var target recorder
		ui.NineSlice{Sprite: sprite, Insets: geom.PadU(3)}.Draw(&target, geom.Box[float64]{Min: geom.Pt(10.0, 10), Max: geom.Pt(0.0, 0)}, draw.Style{})

		assert.Empty(t, target)
	})
	t.Run("draws nothing for the zero value", func(t *testing.T) {
		var target recorder
		ui.NineSlice{}.Draw(&target, geom.BoxFromSize(geom.Sz(30.0, 20)), draw.Style{})

		assert.Empty(t, target)
	})
}

// recorder is a target keeping the sprites drawn onto it.
type recorder []drawn

// drawn is a sprite drawn by a transform in a style.
type drawn struct {
	sprite    draw.Sprite
	transform geom.Matrix[float64]
	style     draw.Style
}

func (r *recorder) Draw(sprite draw.Sprite, transform geom.Matrix[float64], style draw.Style) {
	*r = append(*r, drawn{sprite: sprite, transform: transform, style: style})
}

func (r *recorder) Fill(*draw.Path, geom.Matrix[float64], draw.Style) {
}

func (r *recorder) Stroke(*draw.Path, draw.Stroke, geom.Matrix[float64], draw.Style) {
}

func (r *recorder) Annotate(string, int) {
}

// regions returns the regions of the sprites drawn, in the order drawn.
func (r recorder) regions() []geom.Box[int] {
	regions := make([]geom.Box[int], len(r))
	for i, drawn := range r {
		regions[i] = drawn.sprite.Region
	}

	return regions
}

// covered returns the boxes the sprites drawn cover, in the order drawn.
func (r recorder) covered() []geom.Box[float64] {
	covered := make([]geom.Box[float64], len(r))
	for i, drawn := range r {
		size := drawn.sprite.Region.Size().Float()
		center := geom.Pt(drawn.transform.C, drawn.transform.F)
		covered[i] = geom.BoxFromCenter(center, geom.Sz(drawn.transform.A*size.Width, drawn.transform.E*size.Height))
	}

	return covered
}

// box returns the box of texels from the corner to the corner.
func box(minX, minY, maxX, maxY int) geom.Box[int] {
	return geom.BoxFromMinMax(geom.Pt(minX, minY), geom.Pt(maxX, maxY))
}

// boxOf returns the box of points from the corner to the corner.
func boxOf(minX, minY, maxX, maxY float64) geom.Box[float64] {
	return geom.BoxFromMinMax(geom.Pt(minX, minY), geom.Pt(maxX, maxY))
}
