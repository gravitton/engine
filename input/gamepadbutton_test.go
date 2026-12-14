package input_test

import (
	"encoding"
	"fmt"
	"testing"

	"github.com/gravitton/errors/errorstest"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
)

var (
	_ encoding.TextMarshaler   = input.GamepadButtonNone
	_ encoding.TextUnmarshaler = (*input.GamepadButton)(nil)
)

func TestGamepadButtons(t *testing.T) {
	t.Run("every button but none in increasing order", func(t *testing.T) {
		buttons := input.GamepadButtons()
		for i, button := range buttons {
			assert.Equal(t, button, input.GamepadButton(i+1))
		}
	})
	t.Run("ends at the last button", func(t *testing.T) {
		assert.Equal(t, input.GamepadButtonMax, input.GamepadButtonDpadRight)
	})
}

func TestParseGamepadButton(t *testing.T) {
	t.Run("returns the button of every name String prints", func(t *testing.T) {
		buttons := input.GamepadButtons()
		for _, button := range append(buttons[:], input.GamepadButtonNone) {
			parsed, err := input.ParseGamepadButton(button.String())

			assert.NoError(t, err)
			assert.Equal(t, parsed, button)
		}
	})
	t.Run("returns an error for any other name", func(t *testing.T) {
		for _, name := range []string{"", "GamepadButtonSouth", "south", "GamepadButton(99)"} {
			button, err := input.ParseGamepadButton(name)

			assert.Equal(t, err.Error(), "input: unknown gamepad button")
			errorstest.AssertFields(t, err, map[string]any{"name": name})
			assert.Equal(t, button, input.GamepadButtonNone)
		}
	})
}

func TestGamepadButton_IsNone(t *testing.T) {
	t.Run("is true for none", func(t *testing.T) {
		assert.True(t, input.GamepadButtonNone.IsNone())
	})
	t.Run("is false for every button", func(t *testing.T) {
		for _, button := range input.GamepadButtons() {
			assert.False(t, button.IsNone())
		}
	})
}

func TestGamepadButton_String(t *testing.T) {
	t.Run("names the button without its prefix", func(t *testing.T) {
		assert.Equal(t, input.GamepadButtonSouth.String(), "South")
		assert.Equal(t, input.GamepadButtonDpadRight.String(), "DpadRight")
	})
	t.Run("names none", func(t *testing.T) {
		assert.Equal(t, input.GamepadButtonNone.String(), "None")
	})
	t.Run("gives every button a name of its own", func(t *testing.T) {
		seen := map[string]input.GamepadButton{input.GamepadButtonNone.String(): input.GamepadButtonNone}
		for _, button := range input.GamepadButtons() {
			_, taken := seen[button.String()]

			assert.False(t, taken, button.String()+" is taken: ")
			seen[button.String()] = button
		}
	})
	t.Run("numbers a value that names no button", func(t *testing.T) {
		assert.Equal(t, (input.GamepadButtonDpadRight + 1).String(), fmt.Sprintf("GamepadButton(%d)", input.GamepadButtonDpadRight+1))
	})
}

func TestGamepadButton_MarshalText(t *testing.T) {
	text, err := input.GamepadButtonEast.MarshalText()

	assert.NoError(t, err)
	assert.Equal(t, string(text), "East")
}

func TestGamepadButton_UnmarshalText(t *testing.T) {
	t.Run("reads the name MarshalText writes", func(t *testing.T) {
		buttons := input.GamepadButtons()
		for _, button := range append(buttons[:], input.GamepadButtonNone) {
			text, _ := button.MarshalText()
			var read input.GamepadButton

			assert.NoError(t, read.UnmarshalText(text))
			assert.Equal(t, read, button)
		}
	})
	t.Run("returns an error for any other name, keeping the button", func(t *testing.T) {
		button := input.GamepadButtonWest

		errorstest.AssertFields(t, button.UnmarshalText([]byte("Wheel")), map[string]any{"name": "Wheel"})
		assert.Equal(t, button, input.GamepadButtonWest)
	})
}
