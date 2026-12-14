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
		{input.DeviceNone, "none"},
		{input.DeviceKeyboard, "keyboard"},
		{input.DeviceMouse, "mouse"},
		{input.DeviceGamepad, "gamepad"},
		{input.Device(99), "unknown"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.device.String(), c.name)
		})
	}
}
