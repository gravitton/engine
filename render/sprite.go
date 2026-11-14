package render

import (
	"image/color"

	geom "github.com/gravitton/geometry"
)

// Sprite is a rectangle of plain white texels, which the tint of its style colors, drawn centred
// on the origin of its transform, one pixel per texel under the identity, so the transform turns
// and scales it about its centre.
type Sprite struct {
	// Region is the rectangle of texels.
	Region geom.Box[int]
}

// Solid returns the sprite of the size.
func Solid(size geom.Size[int]) Sprite {
	return Sprite{Region: geom.BoxFromSize(size)}
}

// Style is how a sprite draws. Its zero value draws untinted, at order 0.
type Style struct {
	// Order sorts the draws of a layer: a lower order is drawn first, beneath, and the draws of
	// one order keep the order they were recorded in.
	Order int32
	// Tint multiplies the colors of the sprite.
	Tint Tint
}

// Tint is the color the texels of a sprite are multiplied by. Its zero value is opaque white,
// which leaves them unchanged.
type Tint struct {
	inverse [4]uint8
}

// TintNRGBA returns the tint of a color.
func TintNRGBA(r, g, b, a uint8) Tint {
	return Tint{[4]uint8{255 - r, 255 - g, 255 - b, 255 - a}}
}

// color returns the tint premultiplied.
func (t Tint) color() color.RGBA {
	return premultiplied(color.NRGBA{R: 255 - t.inverse[0], G: 255 - t.inverse[1], B: 255 - t.inverse[2], A: 255 - t.inverse[3]})
}

// premultiplied returns the color with every channel multiplied by its alpha, as the standard
// library does, the low bits dropped.
func premultiplied(c color.NRGBA) color.RGBA {
	r, g, b, a := c.RGBA()

	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}
