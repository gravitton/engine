package draw

import (
	geom "github.com/gravitton/geometry"
)

// TextureID names a texture of the driver. The engine assigns the IDs, counting from one; the zero
// ID is plain opaque white, so a draw of solid colors needs no texture of its own.
type TextureID uint32

// Texture is a texture of the driver, named by the ID it was created with. The zero value is plain
// opaque white, of no size.
type Texture struct {
	// ID is the name of the texture in the driver's frame.
	ID TextureID
	// Size is the size of the texture in texels.
	Size geom.Size[int]
	// Target is whether the texture was created to be drawn into.
	Target bool
}

// Sprite returns the sprite of the whole texture.
func (t Texture) Sprite() Sprite {
	return Sprite{Texture: t, Region: geom.BoxFromSize(t.Size)}
}
