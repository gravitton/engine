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
}

// Draw records the nine-slice stretched over the bounds in the style, one point a texel at its
// corners. Where the bounds are smaller than the insets, the insets shrink in proportion to fit
// them; bounds of no area draw nothing.
func (n NineSlice) Draw(target engine.Target, bounds geom.Box[float64], style draw.Style) {
	if bounds.Width() <= 0 || bounds.Height() <= 0 {
		return
	}

	region := n.Sprite.Region
	sources := n.parts(region, region.Inset(n.Insets))
	parts := n.parts(bounds, bounds.Inset(n.fit(bounds.Size())))

	for i, source := range sources {
		n.drawPart(target, source, parts[i], style)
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

// fit returns the insets in points, shrunk in proportion where together they pass the size.
func (n NineSlice) fit(size geom.Size[float64]) geom.Padding[float64] {
	insets := n.Insets.Float()

	return insets.Scale(min(insets.FitFactor(size), 1))
}

// drawPart records the texels of the source stretched over the part of the bounds, where both have
// an area.
func (n NineSlice) drawPart(target engine.Target, source geom.Box[int], part geom.Box[float64], style draw.Style) {
	if source.Width() <= 0 || source.Height() <= 0 || part.Width() <= 0 || part.Height() <= 0 {
		return
	}

	sprite := draw.Sprite{Texture: n.Sprite.Texture, Region: source}

	target.Draw(sprite, part.Matrix().Unscale(float64(source.Width()), float64(source.Height())), style)
}
