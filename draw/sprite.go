package draw

import geom "github.com/gravitton/geometry"

// Sprite is a rectangle of the texels of a texture, which the tint of its style multiplies. It is
// drawn centered on the origin of its transform, one pixel per texel under the identity, so the
// transform turns and scales it about its center. The zero texture is plain white, which the tint
// colors.
type Sprite struct {
	// Texture is the texture the texels are read from.
	Texture Texture
	// Region is the rectangle of texels.
	Region geom.Box[int]
}

// SolidSprite returns the sprite of plain white of the size.
func SolidSprite(size geom.Size[int]) Sprite {
	return Sprite{Region: geom.BoxFromSize(size)}
}
