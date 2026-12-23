package draw

import geom "github.com/gravitton/geometry"

// Corners is a set of the corners of a box, those that are cut or rounded while the others stay
// square. The zero value, a set of none, stands for every corner.
type Corners struct {
	// TopLeft is the corner at the left end of the top side.
	TopLeft bool
	// TopRight is the corner at the right end of the top side.
	TopRight bool
	// BottomRight is the corner at the right end of the bottom side.
	BottomRight bool
	// BottomLeft is the corner at the left end of the bottom side.
	BottomLeft bool
}

// Has reports whether the set holds the corner in the direction from the center of the box, and for
// the zero value whether the direction is one of a corner at all.
func (c Corners) Has(corner geom.Direction) bool {
	every := c == Corners{}

	switch corner {
	case geom.DirectionUpLeft:
		return every || c.TopLeft
	case geom.DirectionUpRight:
		return every || c.TopRight
	case geom.DirectionDownRight:
		return every || c.BottomRight
	case geom.DirectionDownLeft:
		return every || c.BottomLeft
	default:
		return false
	}
}
