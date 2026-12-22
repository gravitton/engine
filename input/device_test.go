package input_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
)

func TestDevice_String(t *testing.T) {
	cases := []struct {
		device input.Device
		name   string
	}{
		{input.DeviceNone, "None"},
		{input.DeviceKeyboard, "Keyboard"},
		{input.DeviceMouse, "Mouse"},
		{input.DeviceGamepad, "Gamepad"},
		{input.Device(99), "Device(99)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.device.String(), c.name)
		})
	}
}
