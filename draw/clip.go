package draw

import (
	geom "github.com/gravitton/geometry"
)

// Clip is the part of a target a draw is limited to: a box in the points of the screen or the
// texels of a canvas, whatever the transform or the camera. Its zero value is the whole target.
type Clip struct {
	box     geom.Box[int]
	bounded bool
}

// ClipTo returns the clip of the box, which draws nothing where the box has no area.
func ClipTo(box geom.Box[int]) Clip {
	return Clip{box: box, bounded: true}
}

// Box returns the box of the clip, and false for the whole target.
func (c Clip) Box() (geom.Box[int], bool) {
	return c.box, c.bounded
}

// ClipBox returns the clip narrowed to the box: the clip of the box for the whole target, and a
// clip of no area where the two share none.
func (c Clip) ClipBox(box geom.Box[int]) Clip {
	if !c.bounded {
		return ClipTo(box)
	}

	common, _ := c.box.ClipBox(box)

	return ClipTo(common)
}
