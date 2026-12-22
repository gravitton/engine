package input

import "strconv"

// Stick is a stick of a gamepad.
type Stick uint8

const (
	// StickLeft is the left stick, read by GamepadAxisLeftX and GamepadAxisLeftY.
	StickLeft Stick = iota
	// StickRight is the right stick, read by GamepadAxisRightX and GamepadAxisRightY.
	StickRight
)

// String returns the name of the stick without its Stick prefix, such as "Left", and the type with
// the number for a value that is none of the constants, such as "Stick(99)".
func (s Stick) String() string {
	switch s {
	case StickLeft:
		return "Left"
	case StickRight:
		return "Right"
	default:
		return "Stick(" + strconv.Itoa(int(s)) + ")"
	}
}
