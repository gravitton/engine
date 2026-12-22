//engine:simulation

package ui

import "strconv"

// Align is where a widget sits along one axis of the bounds it is given. The zero alignment, and
// any that names no other, centers it.
type Align uint8

const (
	// AlignCenter centers the widget at the size it asks for.
	AlignCenter Align = iota
	// AlignStart puts the widget at the left or top edge at the size it asks for.
	AlignStart
	// AlignEnd puts the widget at the right or bottom edge at the size it asks for.
	AlignEnd
	// AlignFill stretches the widget over the whole length.
	AlignFill
)

// String returns the name of the alignment without its Align prefix, such as "Start", and the type
// with the number for a value that is none of the constants, such as "Align(99)".
func (a Align) String() string {
	switch a {
	case AlignCenter:
		return "Center"
	case AlignStart:
		return "Start"
	case AlignEnd:
		return "End"
	case AlignFill:
		return "Fill"
	default:
		return "Align(" + strconv.Itoa(int(a)) + ")"
	}
}

// place returns where a widget asking for the size starts along a length from the start, and the
// length it takes.
func (a Align) place(start, length, size float64) (float64, float64) {
	switch a {
	case AlignStart:
		return start, size
	case AlignEnd:
		return start + length - size, size
	case AlignFill:
		return start, length
	default:
		return start + float64((length-size)/2), size
	}
}
