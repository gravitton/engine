package draw

import "github.com/gravitton/errors"

// Filter is how a sprite reads the texels of its texture between their centers.
type Filter int

const (
	// FilterNearest takes the texel a point of the sprite lies in, so a sprite scaled up shows its
	// texels as sharp squares.
	FilterNearest Filter = iota
	// FilterLinear blends the four texels nearest to a point of the sprite by how near each is, the
	// texels at the edge of the texture standing for those past it, so a sprite scaled up is smooth.
	FilterLinear

	// FilterNone is the absence of a filter.
	FilterNone Filter = -1
)

// Filters returns every filter but FilterNone, in order.
func Filters() [2]Filter {
	return [2]Filter{FilterNearest, FilterLinear}
}

// ParseFilter returns the filter with the name String prints, and an error for any other string.
func ParseFilter(name string) (Filter, error) {
	if name == FilterNone.String() {
		return FilterNone, nil
	}

	for _, filter := range Filters() {
		if filter.String() == name {
			return filter, nil
		}
	}

	return FilterNone, errors.New("draw: unknown filter").WithField("name", name)
}

// IsNone reports whether the filter is none of FilterNearest and FilterLinear, so every other value
// counts as FilterNone.
func (f Filter) IsNone() bool {
	return f != FilterNearest && f != FilterLinear
}

// String returns the name of the filter without its Filter prefix, such as "Nearest".
func (f Filter) String() string {
	switch f {
	case FilterNearest:
		return "Nearest"
	case FilterLinear:
		return "Linear"
	default:
		return "None"
	}
}

// MarshalText implements encoding.TextMarshaler with the name String prints.
func (f Filter) MarshalText() ([]byte, error) {
	return []byte(f.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler through ParseFilter.
func (f *Filter) UnmarshalText(text []byte) error {
	filter, err := ParseFilter(string(text))
	if err != nil {
		return err
	}

	*f = filter

	return nil
}
