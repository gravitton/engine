package ui

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// NineSlice is a sprite cut into nine by its insets, so it stretches over bounds of any size: its
// corners keep their size, its edges stretch along them and its middle both ways. The zero insets
// stretch the whole sprite; the zero value draws nothing.
type NineSlice struct {
	// Sprite is the picture cut; its origin is not read.
	Sprite draw.Sprite
	// Insets are the texels of each edge of the sprite that keep their size.
	Insets geom.Padding[int]

	dense *denseSlice
}

// Draw records the nine-slice stretched over the bounds in the style, one point a texel at its
// corners. Where the bounds are smaller than the insets, the insets shrink in proportion to fit
// them; bounds of no area draw nothing. The bounds and the cuts within them are moved to the nearest
// whole points, or pixels for a picture made at the density of the display, so an edge a texel wide
// is as wide all along.
func (n NineSlice) Draw(target engine.Target, bounds geom.Box[float64], style draw.Style) {
	if bounds.Width() <= 0 || bounds.Height() <= 0 {
		return
	}

	sprite, insets, scale := n.Sprite, n.Insets, 1.0
	if n.dense != nil && n.dense.scale > 0 {
		scale = n.dense.scale
		sprite, insets = n.dense.sprite, insets.Scale(scale)
	}
	outer := n.snap(bounds, scale)
	inner := n.snap(outer.Inset(n.fit(insets.Float().Unscale(scale), outer.Size())), scale)
	sources := n.parts(sprite.Region, sprite.Region.Inset(insets))
	parts := n.parts(outer, inner)

	for i, source := range sources {
		n.drawPart(target, draw.Sprite{Texture: sprite.Texture, Region: source}, parts[i], style)
	}
}

// parts returns the nine parts the inner box cuts the outer one into, row by row from the top
// left.
func (n NineSlice) parts[T geom.Number](outer, inner geom.Box[T]) [9]geom.Box[T] {
	x := [4]T{outer.Min.X, inner.Min.X, inner.Max.X, outer.Max.X}
	y := [4]T{outer.Min.Y, inner.Min.Y, inner.Max.Y, outer.Max.Y}
	var parts [9]geom.Box[T]
	for row := range 3 {
		for column := range 3 {
			parts[3*row+column] = geom.BoxFromMinMax(geom.Pt(x[column], y[row]), geom.Pt(x[column+1], y[row+1]))
		}
	}

	return parts
}

// snap returns the box with its corners at the nearest whole pixels, given how many a point spans.
func (n NineSlice) snap(box geom.Box[float64], scale float64) geom.Box[float64] {
	return geom.BoxFromMinMax(box.Min.Multiply(scale).Round().Divide(scale), box.Max.Multiply(scale).Round().Divide(scale))
}

// fit returns the insets in points, shrunk in proportion where together they pass the size.
func (n NineSlice) fit(insets geom.Padding[float64], size geom.Size[float64]) geom.Padding[float64] {
	return insets.Scale(min(insets.FitFactor(size), 1))
}

// drawPart records the sprite of a part of the picture stretched over the part of the bounds, where
// both have an area.
func (n NineSlice) drawPart(target engine.Target, sprite draw.Sprite, part geom.Box[float64], style draw.Style) {
	source := sprite.Region.Size()
	if source.Width <= 0 || source.Height <= 0 || part.Width() <= 0 || part.Height() <= 0 {
		return
	}

	target.Draw(sprite, part.Matrix().Unscale(float64(source.Width), float64(source.Height)), style)
}

// denseSlice is the picture of a nine-slice at a scale, the texels a point spans, drawn in place of
// its sprite on a display that dense, and none of no scale. The copies of a nine-slice share it.
type denseSlice struct {
	sprite draw.Sprite
	scale  float64
}
