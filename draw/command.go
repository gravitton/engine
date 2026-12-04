package draw

import (
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// Command is one recorded draw, as it was asked: a shape mapped onto its target by the transform,
// filled, or stroked where the stroke has a width, and tinted by the style. The shape is the path,
// or the rectangle of the sprite where the path is empty; the sprite's rectangle is painted with
// its texels, and a path plain.
type Command struct {
	// Target is the texture drawn into, the screen for the zero ID.
	Target driver.TextureID
	// Sprite is the rectangle of texels drawn, centered on the origin of the transform, where the
	// path is empty.
	Sprite Sprite
	// Path is the shape drawn, in the space the transform maps; empty, the sprite is drawn.
	Path Path
	// Stroke strokes the path with a band of its width, and fills it where it has none.
	Stroke Stroke
	// Transform maps the shape onto the target, in the float32 it is drawn in.
	Transform geom.Matrix[float32]
	// Style is how the command draws.
	Style Style
	// Layer sorts the command before its order: a higher layer draws above every lower one.
	Layer uint32
}
