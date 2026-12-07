package draw

import "strconv"

// Kind is what a command draws.
type Kind uint8

const (
	// KindSprite draws the sprite of the command.
	KindSprite Kind = iota
	// KindFill fills the path of the shape of the command.
	KindFill
	// KindStroke strokes the path of the shape of the command with its stroke.
	KindStroke
)

// String returns the name of the kind without its Kind prefix, such as "Fill", and the type with
// the number for a value that is none of the constants, such as "Kind(7)".
func (k Kind) String() string {
	switch k {
	case KindSprite:
		return "Sprite"
	case KindFill:
		return "Fill"
	case KindStroke:
		return "Stroke"
	default:
		return "Kind(" + strconv.Itoa(int(k)) + ")"
	}
}
