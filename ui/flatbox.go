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
	// Corners are the corners rounded or cut, the others kept square; the zero value has them all.
	Corners draw.Corners
}

// FlatBox returns a background of colors alone, as the options describe it, rasterized into a
// texture of its own, its edges antialiased, as a nine-slice whose corners are the radius, or the
// width where it is larger, or a chamfer with its border, so drawing it costs nine sprites rather
// than a path. On a display where a point spans other than a pixel it is rasterized again at the
// density of the display, so its corners are as sharp as the pixels. It panics with
// engine.ErrInTick asked from a tick.
func FlatBox(textures *engine.Textures, options FlatBoxOptions) NineSlice {
	inset := max(options.Radius, options.Width, 1)
	if options.Chamfer > 0 {
		inset = max(options.Chamfer+options.Width, 1)
	}

	box := NineSlice{
		Sprite: textures.CreateFromImage(options.picture(inset, 1)).Sprite(),
		Insets: geom.PadU(inset),
		dense:  &denseSlice{},
	}
	textures.Bake(func(scale float64) {
		*box.dense = denseSlice{}
		if scale != 1 {
			*box.dense = denseSlice{sprite: textures.CreateFromImage(options.picture(inset, scale)).Sprite(), scale: scale}
		}
	})

	return box
}

// picture returns the box of the insets and a texel between them, at the scale, the texels a point
// spans, its border whole texels wide.
func (o FlatBoxOptions) picture(inset int, scale float64) *image.NRGBA {
	side := 2*geom.Cast[int](float64(inset)*scale) + 1
	half := float64(float64(side) / 2)
	width := math.Round(float64(o.Width) * scale)
	if o.Width > 0 {
		width = max(width, 1)
	}
	picture := image.NewNRGBA(image.Rect(0, 0, side, side))

	for y := range side {
		for x := range side {
			outer := o.distance(float64(x)+0.5-half, float64(y)+0.5-half, half, scale)
			color := o.Fill
			if o.Width > 0 {
				color = o.Border.Lerp(o.Fill, o.coverage(outer+width))
			}

			picture.SetNRGBA(x, y, color.MultiplyAlpha(o.coverage(outer)).NRGBA())
		}
	}

	return picture
}

// distance returns how far a point from the center of a box of the half side lies outside its edge,
// negative inside, all in texels of the scale.
func (o FlatBoxOptions) distance(x, y, half, scale float64) float64 {
	square := !o.Corners.Has(o.cornerAt(x, y))
	x, y = math.Abs(x), math.Abs(y)
	if square {
		return max(x-half, y-half)
	}

	if o.Chamfer > 0 {
		edge := max(x-half, y-half)
		cut := (x + y - 2*half + float64(float64(o.Chamfer)*scale)) / math.Sqrt2

		return max(edge, cut)
	}

	radius := float64(float64(o.Radius) * scale)
	cornerX, cornerY := x-(half-radius), y-(half-radius)
	outside := geom.Vec(max(cornerX, 0), max(cornerY, 0)).Length()
	inside := min(max(cornerX, cornerY), 0)

	return outside + inside - radius
}

// cornerAt returns the direction of the corner nearest to a point from the center of a box.
func (o FlatBoxOptions) cornerAt(x, y float64) geom.Direction {
	if y < 0 {
		if x < 0 {
			return geom.DirectionUpLeft
		}

		return geom.DirectionUpRight
	}

	if x < 0 {
		return geom.DirectionDownLeft
	}

	return geom.DirectionDownRight
}

// coverage returns how much of a texel at the distance from an edge lies inside it, over a texel.
func (o FlatBoxOptions) coverage(distance float64) float64 {
	return min(max(0.5-distance, 0), 1)
}
