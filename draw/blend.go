package draw

import "strconv"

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
	// blendCount is the number of blends, kept after the last of them.
	blendCount
)

// Blends returns every blend, in order.
func Blends() [blendCount]Blend {
	return [blendCount]Blend{BlendOver, BlendAdd, BlendMultiply}
}

// IsValid reports whether the blend is one of the constants.
func (b Blend) IsValid() bool {
	return b >= 0 && b < blendCount
}

// String returns the name of the blend without its Blend prefix, such as "Over", and the type with
// the number for a value that is none of the constants, such as "Blend(7)".
func (b Blend) String() string {
	switch b {
	case BlendOver:
		return "Over"
	case BlendAdd:
		return "Add"
	case BlendMultiply:
		return "Multiply"
	default:
		return "Blend(" + strconv.Itoa(int(b)) + ")"
	}
}
