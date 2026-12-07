package draw

import "strconv"

// Cap is how a stroke ends at either end of an open contour.
type Cap int

const (
	// CapButt ends the stroke square at the end of its path.
	CapButt Cap = iota
	// CapSquare ends the stroke square, half its width past the end of its path.
	CapSquare
	// CapRound ends the stroke with a half circle of half its width about the end of its path.
	CapRound
	// capCount is the number of caps, kept after the last of them.
	capCount
)

// Caps returns every cap, in order.
func Caps() [capCount]Cap {
	return [capCount]Cap{CapButt, CapSquare, CapRound}
}

// IsValid reports whether the cap is one of the constants.
func (c Cap) IsValid() bool {
	return c >= 0 && c < capCount
}

// String returns the name of the cap without its Cap prefix, such as "Butt", and the type with
// the number for a value that is none of the constants, such as "Cap(7)".
func (c Cap) String() string {
	switch c {
	case CapButt:
		return "Butt"
	case CapSquare:
		return "Square"
	case CapRound:
		return "Round"
	default:
		return "Cap(" + strconv.Itoa(int(c)) + ")"
	}
}
