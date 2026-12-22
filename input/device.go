package input

import "strconv"

// Device is a device of input a scene may claim from the scenes below it. The zero value is
// DeviceNone.
type Device uint8

const (
	// DeviceNone is the absence of a device, which a Set never holds.
	DeviceNone Device = iota
	// DeviceKeyboard is the keyboard: its keys and the text they type.
	DeviceKeyboard
	// DeviceMouse is the mouse: its buttons and its wheel, and, in the device used last alone, its
	// cursor too.
	DeviceMouse
	// DeviceGamepad is every gamepad: its buttons, sticks and triggers.
	DeviceGamepad
)

// String returns the name of the device without its Device prefix, such as "Mouse", and the type
// with the number for a value that is none of the constants, such as "Device(99)".
func (d Device) String() string {
	switch d {
	case DeviceNone:
		return "None"
	case DeviceKeyboard:
		return "Keyboard"
	case DeviceMouse:
		return "Mouse"
	case DeviceGamepad:
		return "Gamepad"
	default:
		return "Device(" + strconv.Itoa(int(d)) + ")"
	}
}
