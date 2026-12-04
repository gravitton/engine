package draw

import (
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// Texture is a texture of the driver, named by the ID it was created with. The zero value is plain
// opaque white, of no size.
type Texture struct {
	// ID is the name of the texture in the driver's frame.
	ID driver.TextureID
	// Size is the size of the texture in texels.
	Size geom.Size[int]
	// Target is whether the texture was created to be drawn into.
	Target bool
}

// Sprite returns the sprite of the whole texture.
func (t Texture) Sprite() Sprite {
	return Sprite{Texture: t, Region: geom.BoxFromSize(t.Size)}
}
