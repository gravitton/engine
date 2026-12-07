package draw

import "strconv"

// Filter is how a sprite reads the texels of its texture between their centers.
type Filter int

const (
	// FilterNearest takes the texel a point of the sprite lies in, so a sprite scaled up shows its
	// texels as sharp squares.
	FilterNearest Filter = iota
	// FilterLinear blends the four texels nearest to a point of the sprite by how near each is, the
	// texels at the edge of the texture standing for those past it, so a sprite scaled up is smooth.
	FilterLinear
	// filterCount is the number of filters, kept after the last of them.
	filterCount
)

// Filters returns every filter, in order.
func Filters() [filterCount]Filter {
	return [filterCount]Filter{FilterNearest, FilterLinear}
}

// IsValid reports whether the filter is one of the constants.
func (f Filter) IsValid() bool {
	return f >= 0 && f < filterCount
}

// String returns the name of the filter without its Filter prefix, such as "Nearest", and the type
// with the number for a value that is none of the constants, such as "Filter(7)".
func (f Filter) String() string {
	switch f {
	case FilterNearest:
		return "Nearest"
	case FilterLinear:
		return "Linear"
	default:
		return "Filter(" + strconv.Itoa(int(f)) + ")"
	}
}
