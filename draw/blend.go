package draw

import "github.com/gravitton/errors"

// Blend is how what a sprite or a path draws, the source, combines with the target beneath it, the
// destination, every channel of their premultiplied colors alpha included.
type Blend int

const (
	// BlendOver draws the colors over the target, hiding it as much as they are opaque: the source
	// plus the destination times one minus the alpha of the source.
	BlendOver Blend = iota
	// BlendAdd adds the colors to the target, each channel at most full, so what is drawn brightens
	// what it covers, as light does.
	BlendAdd
	// BlendMultiply multiplies the target by the colors where they are opaque, so what is drawn
	// darkens what it covers, as a shadow or colored glass does, and white leaves it as it was: the
	// source times the destination, plus the destination times one minus the alpha of the source.
	BlendMultiply

	// BlendNone is the absence of a blend.
	BlendNone Blend = -1
)

// Blends returns every blend but BlendNone, in order.
func Blends() [3]Blend {
	return [3]Blend{BlendOver, BlendAdd, BlendMultiply}
}

// ParseBlend returns the blend with the name String prints, and an error for any other string.
func ParseBlend(name string) (Blend, error) {
	if name == BlendNone.String() {
		return BlendNone, nil
	}

	for _, blend := range Blends() {
		if blend.String() == name {
			return blend, nil
		}
	}

	return BlendNone, errors.New("draw: unknown blend").WithField("name", name)
}

// IsNone reports whether the blend is none of BlendOver, BlendAdd and BlendMultiply, so every other
// value counts as BlendNone.
func (b Blend) IsNone() bool {
	return b != BlendOver && b != BlendAdd && b != BlendMultiply
}

// String returns the name of the blend without its Blend prefix, such as "Over".
func (b Blend) String() string {
	switch b {
	case BlendOver:
		return "Over"
	case BlendAdd:
		return "Add"
	case BlendMultiply:
		return "Multiply"
	default:
		return "None"
	}
}

// MarshalText implements encoding.TextMarshaler with the name String prints.
func (b Blend) MarshalText() ([]byte, error) {
	return []byte(b.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler through ParseBlend.
func (b *Blend) UnmarshalText(text []byte) error {
	blend, err := ParseBlend(string(text))
	if err != nil {
		return err
	}

	*b = blend

	return nil
}
