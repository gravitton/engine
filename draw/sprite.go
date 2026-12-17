package draw

import geom "github.com/gravitton/geometry"

// Sprite is a rectangle of the texels of a texture, which the tint of its style multiplies. It is
// drawn with its origin at the origin of its transform, one point per texel under the identity, so
// the transform turns and scales it about its origin. The zero texture is plain white, which the
// tint colors.
type Sprite struct {
	// Texture is the texture the texels are read from.
	Texture Texture
	// Region is the rectangle of texels.
	Region geom.Box[int]
	// Origin is the point drawn at the origin of the transform, in texels from the center of the
	// region, so the zero origin is its center.
	Origin geom.Point[float64]
}

// SolidSprite returns the sprite of plain white of the size.
func SolidSprite(size geom.Size[int]) Sprite {
	return Sprite{Region: geom.BoxFromSize(size)}
}

// UnitSprite returns the sprite of plain white of one texel, which the matrix of a box draws
// filling the box.
func UnitSprite() Sprite {
	return SolidSprite(geom.SzU(1))
}

// Anchored returns the sprite with its origin at the point of its region the anchor names: a corner
// for a diagonal, the middle of an edge for a cardinal, and the center for DirectionNone.
func (s Sprite) Anchored(anchor geom.Direction) Sprite {
	s.Origin = geom.BoxFromCenter(geom.Point[float64]{}, s.Region.Size().Cast[float64]()).Anchor(anchor)

	return s
}
