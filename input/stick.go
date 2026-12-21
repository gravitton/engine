package input

// Stick is a stick of a gamepad.
type Stick uint8

const (
	// StickLeft is the left stick, read by GamepadAxisLeftX and GamepadAxisLeftY.
	StickLeft Stick = iota
	// StickRight is the right stick, read by GamepadAxisRightX and GamepadAxisRightY.
	StickRight
)

// String returns the name of the stick.
func (s Stick) String() string {
	switch s {
	case StickLeft:
		return "left"
	case StickRight:
		return "right"
	default:
		return "unknown"
	}
}
