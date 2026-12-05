package draw

import (
	geom "github.com/gravitton/geometry"
)

// Style is how a sprite or a path draws. Its zero value draws untinted and unchanged over the whole
// target, at order 0, a sprite taking the texel each of its points lies in.
type Style struct {
	// Order sorts what is drawn together: a lower order is drawn first, beneath, and the commands
	// of one order keep the order they were recorded in.
	Order int32
	// Tint multiplies the colors of a sprite, and is the color of a path.
	Tint Color
	// Filter is how a sprite reads its texels; a path reads none.
	Filter Filter
	// Effect changes the colors drawn before they land.
	Effect Effect
	// Blend combines what is drawn with the target beneath it.
	Blend Blend
	// Clip is the box of the target drawn within, in its points, or the texels of a canvas, whatever
	// the transform or the camera; the zero box is the whole target, and a box of no area draws
	// nothing.
	Clip geom.Box[int]
}
