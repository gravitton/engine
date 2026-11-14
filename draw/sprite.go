package draw

import geom "github.com/gravitton/geometry"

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
	// Order sorts the sprites drawn together: a lower order is drawn first, beneath, and the
	// sprites of one order keep the order they were recorded in.
	Order int32
	// Tint multiplies the colors of the sprite.
	Tint Tint
}
