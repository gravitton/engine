package draw

import geom "github.com/gravitton/geometry"

// Command is one recorded draw of a sprite, as it was asked.
type Command struct {
	// Sprite is what is drawn.
	Sprite Sprite
	// Transform maps the sprite, centered on its origin, onto the screen, in the float32 it is
	// drawn in.
	Transform geom.Matrix[float32]
	// Style is how the sprite draws.
	Style Style
	// Layer sorts the command before its order: a higher layer draws above every lower one.
	Layer uint32
}
