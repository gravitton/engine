package draw

import (
	geom "github.com/gravitton/geometry"
)

// Command is one recorded draw, as it was asked: a sprite, or a path filled or stroked, mapped onto
// its target by the transform and tinted by the style. A sprite's rectangle is painted with its
// texels, and a path plain.
type Command struct {
	// Kind is what the command draws.
	Kind Kind
	// Target is the texture drawn into, the screen for the zero ID.
	Target TextureID
	// Sprite is the rectangle of texels a sprite draws, its origin on the origin of the transform.
	Sprite Sprite
	// Shape is the place of the path and the stroke of a fill or a stroke among the shapes recorded
	// beside the commands.
	Shape int
	// Transform maps what is drawn onto the target, in the float32 it is drawn in.
	Transform geom.Matrix[float32]
	// Style is how the command draws.
	Style Style
	// Layer sorts the command before its order: a higher layer draws above every lower one.
	Layer uint32
}

// Shape is what a fill or a stroke draws, recorded beside the commands.
type Shape struct {
	// Path is the shape drawn, in the space the transform of its command maps.
	Path Path
	// Stroke strokes the path with a band of its width; a fill has none.
	Stroke Stroke
}
