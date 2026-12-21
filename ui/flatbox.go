package ui

import (
	"image"
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// FlatBoxOptions are the colors and the corners of a flat box: a fill within a border, its corners
// rounded or cut.
type FlatBoxOptions struct {
	// Fill is the color inside the border.
	Fill draw.Color
	// Border is the color of the border.
	Border draw.Color
	// Width is the width of the border in points; zero draws none.
	Width int
	// Radius is the radius of the corners in points; zero keeps them square.
	Radius int
	// Chamfer cuts each corner straight across, at 45°, this many points along each edge, in place
	// of the radius; zero leaves the corners to the radius.
	Chamfer int
}

// FlatBox returns a background of colors alone, as the options describe it, rasterized into a
// texture of its own, its edges antialiased, as a nine-slice whose corners are the radius, or the
// width where it is larger, or a chamfer with its border, so drawing it costs nine sprites rather
// than a path. It panics with engine.ErrInTick asked from a tick.
func FlatBox(textures *engine.Textures, options FlatBoxOptions) NineSlice {
	inset := max(options.Radius, options.Width, 1)
	if options.Chamfer > 0 {
		inset = max(options.Chamfer+options.Width, 1)
	}
	side := 2*inset + 1
	half := float64(float64(side) / 2)
	picture := image.NewNRGBA(image.Rect(0, 0, side, side))

	for y := range side {
		for x := range side {
			outer := options.distance(math.Abs(float64(x)+0.5-half), math.Abs(float64(y)+0.5-half), half)
			color := options.Fill
			if options.Width > 0 {
				color = options.Border.Lerp(options.Fill, options.coverage(outer+float64(options.Width)))
			}

			picture.SetNRGBA(x, y, color.MultiplyAlpha(options.coverage(outer)).NRGBA())
		}
	}

	return NineSlice{Sprite: textures.CreateFromImage(picture).Sprite(), Insets: geom.PadU(inset)}
}

// distance returns how far a point lies outside the edge of the box, negative inside, from the
// center of a box of the half side, its coordinates folded into the bottom right quarter.
func (o FlatBoxOptions) distance(x, y, half float64) float64 {
	if o.Chamfer > 0 {
		edge := max(x-half, y-half)
		cut := (x + y - 2*half + float64(o.Chamfer)) / math.Sqrt2

		return max(edge, cut)
	}

	radius := float64(o.Radius)
	cornerX, cornerY := x-(half-radius), y-(half-radius)
	outside := geom.Vec(max(cornerX, 0), max(cornerY, 0)).Length()
	inside := min(max(cornerX, cornerY), 0)

	return outside + inside - radius
}

// coverage returns how much of a texel at the distance from an edge lies inside it, over a texel.
func (o FlatBoxOptions) coverage(distance float64) float64 {
	return min(max(0.5-distance, 0), 1)
}
