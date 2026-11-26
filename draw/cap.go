package draw

import "fmt"

// Cap is how a stroke ends at either end of an open contour.
type Cap int

const (
	// CapButt ends the stroke square at the end of its path.
	CapButt Cap = iota
	// CapSquare ends the stroke square, half its width past the end of its path.
	CapSquare

	// CapNone is the absence of a cap.
	CapNone Cap = -1
)

// Caps returns every cap but CapNone, in order.
func Caps() [2]Cap {
	return [2]Cap{CapButt, CapSquare}
}

// ParseCap returns the cap with the name String prints, and an error for any other string.
func ParseCap(name string) (Cap, error) {
	if name == CapNone.String() {
		return CapNone, nil
	}

	for _, c := range Caps() {
		if c.String() == name {
			return c, nil
		}
	}

	return CapNone, fmt.Errorf("draw: unknown cap %q", name)
}

// IsNone reports whether the cap is neither CapButt nor CapSquare, so every other value counts as
// CapNone.
func (c Cap) IsNone() bool {
	return c != CapButt && c != CapSquare
}

// String returns the name of the cap without its Cap prefix, such as "Butt".
func (c Cap) String() string {
	switch c {
	case CapButt:
		return "Butt"
	case CapSquare:
		return "Square"
	default:
		return "None"
	}
}

// MarshalText implements encoding.TextMarshaler with the name String prints.
func (c Cap) MarshalText() ([]byte, error) {
	return []byte(c.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler through ParseCap.
func (c *Cap) UnmarshalText(text []byte) error {
	parsed, err := ParseCap(string(text))
	if err != nil {
		return err
	}

	*c = parsed

	return nil
}
