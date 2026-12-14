package ui

import (
	"image"
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// FlatBox is a background of colors alone: a fill within a border, its corners rounded, drawn
// once into a nine-slice, so drawing it costs nine sprites rather than a path.
type FlatBox struct {
	// Fill is the color inside the border.
	Fill draw.Color
	// Border is the color of the border.
	Border draw.Color
	// Width is the width of the border in points; zero draws none.
	Width int
	// Radius is the radius of the corners in points; zero keeps them square.
	Radius int
}

// NineSlice returns the box rasterized into a texture of its own, its edges antialiased, as a
// nine-slice whose corners are the radius, or the width where it is larger.
func (f FlatBox) NineSlice(textures *engine.Textures) NineSlice {
	inset := max(f.Radius, f.Width, 1)
	side := 2*inset + 1
	half := float64(side) / 2
	picture := image.NewNRGBA(image.Rect(0, 0, side, side))

	for y := range side {
		for x := range side {
			outer := f.distance(math.Abs(float64(x)+0.5-half), math.Abs(float64(y)+0.5-half), half)
			color := f.Fill
			if f.Width > 0 {
				color = f.Border.Lerp(f.Fill, f.coverage(outer+float64(f.Width)))
			}

			picture.SetNRGBA(x, y, color.MultiplyAlpha(f.coverage(outer)).NRGBA())
		}
	}

	return NineSlice{Sprite: textures.CreateFromImage(picture).Sprite(), Insets: geom.PadU(inset)}
}

// distance returns how far a point lies outside the edge of the box, negative inside, from the
// center of a box of the half side, its coordinates folded into the bottom right quarter.
func (f FlatBox) distance(x, y, half float64) float64 {
	radius := float64(f.Radius)
	cornerX, cornerY := x-(half-radius), y-(half-radius)
	outside := geom.Vec(max(cornerX, 0), max(cornerY, 0)).Length()
	inside := min(max(cornerX, cornerY), 0)

	return outside + inside - radius
}

// coverage returns how much of a texel at the distance from an edge lies inside it, over a texel.
func (f FlatBox) coverage(distance float64) float64 {
	return min(max(0.5-distance, 0), 1)
}
