package draw

import geom "github.com/gravitton/geometry"

// Sprite is a rectangle of the texels of a texture, which the tint of its style multiplies, drawn
// centred on the origin of its transform, one pixel per texel under the identity, so the
// transform turns and scales it about its centre. The zero texture is plain white, which the tint
// colors.
type Sprite struct {
	// Texture is the texture the texels are read from.
	Texture Texture
	// Region is the rectangle of texels.
	Region geom.Box[int]
}

// Solid returns the sprite of plain white of the size.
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
