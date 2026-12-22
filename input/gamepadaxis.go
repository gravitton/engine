package input

import "strconv"

// GamepadAxis is an axis of a gamepad: a direction of a stick or a trigger.
type GamepadAxis uint8

const (
	// GamepadAxisLeftX is the left stick across, from minus one at the left to one at the right.
	GamepadAxisLeftX GamepadAxis = iota
	// GamepadAxisLeftY is the left stick down, from minus one at the top to one at the bottom.
	GamepadAxisLeftY
	// GamepadAxisRightX is the right stick across, from minus one at the left to one at the right.
	GamepadAxisRightX
	// GamepadAxisRightY is the right stick down, from minus one at the top to one at the bottom.
	GamepadAxisRightY
	// GamepadAxisLeftTrigger is the left trigger, from nothing let go to one pulled in.
	GamepadAxisLeftTrigger
	// GamepadAxisRightTrigger is the right trigger, from nothing let go to one pulled in.
	GamepadAxisRightTrigger
	// GamepadAxisMax is the last axis, so an array indexed by an axis has GamepadAxisMax + 1
	// elements.
	GamepadAxisMax = GamepadAxisRightTrigger
)

// String returns the name of the axis without its GamepadAxis prefix, such as "LeftX", and the type
// with the number for a value that is none of the constants, such as "GamepadAxis(99)".
func (a GamepadAxis) String() string {
	switch a {
	case GamepadAxisLeftX:
		return "LeftX"
	case GamepadAxisLeftY:
		return "LeftY"
	case GamepadAxisRightX:
		return "RightX"
	case GamepadAxisRightY:
		return "RightY"
	case GamepadAxisLeftTrigger:
		return "LeftTrigger"
	case GamepadAxisRightTrigger:
		return "RightTrigger"
	default:
		return "GamepadAxis(" + strconv.Itoa(int(a)) + ")"
	}
}
