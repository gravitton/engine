package input_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
)

func TestGamepadAxis_String(t *testing.T) {
	cases := []struct {
		axis input.GamepadAxis
		name string
	}{
		{input.GamepadAxisLeftX, "LeftX"},
		{input.GamepadAxisLeftY, "LeftY"},
		{input.GamepadAxisRightX, "RightX"},
		{input.GamepadAxisRightY, "RightY"},
		{input.GamepadAxisLeftTrigger, "LeftTrigger"},
		{input.GamepadAxisRightTrigger, "RightTrigger"},
		{input.GamepadAxisMax + 1, "GamepadAxis(6)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.axis.String(), c.name)
		})
	}
}
