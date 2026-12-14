package input

// Device is a device of input a scene may claim from the scenes below it. The zero value is
// DeviceNone.
type Device uint8

const (
	// DeviceNone is the absence of a device, which a Set never holds.
	DeviceNone Device = iota
	// DeviceKeyboard is the keyboard: its keys.
	DeviceKeyboard
	// DeviceMouse is the mouse: its buttons and its wheel.
	DeviceMouse
)

// String returns the name of the device.
func (d Device) String() string {
	switch d {
	case DeviceNone:
		return "none"
	case DeviceKeyboard:
		return "keyboard"
	case DeviceMouse:
		return "mouse"
	default:
		return "unknown"
	}
}
