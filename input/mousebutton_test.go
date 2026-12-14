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
	_ encoding.TextMarshaler   = input.MouseButtonNone
	_ encoding.TextUnmarshaler = (*input.MouseButton)(nil)
)

func TestMouseButtons(t *testing.T) {
	t.Run("every button but none in increasing order", func(t *testing.T) {
		assert.Equal(t, input.MouseButtons(), [5]input.MouseButton{
			input.MouseButtonLeft,
			input.MouseButtonRight,
			input.MouseButtonMiddle,
			input.MouseButtonBack,
			input.MouseButtonForward,
		})
	})
	t.Run("ends at the last button", func(t *testing.T) {
		assert.Equal(t, input.MouseButtonMax, input.MouseButtonForward)
	})
}

func TestParseMouseButton(t *testing.T) {
	t.Run("returns the button of every name String prints", func(t *testing.T) {
		buttons := input.MouseButtons()
		for _, button := range append(buttons[:], input.MouseButtonNone) {
			parsed, err := input.ParseMouseButton(button.String())

			assert.NoError(t, err)
			assert.Equal(t, parsed, button)
		}
	})
	t.Run("returns an error for any other name", func(t *testing.T) {
		for _, name := range []string{"", "MouseButtonLeft", "left", "MouseButton(9)"} {
			button, err := input.ParseMouseButton(name)

			assert.Equal(t, err.Error(), "input: unknown mouse button")
			errorstest.AssertFields(t, err, map[string]any{"name": name})
			assert.Equal(t, button, input.MouseButtonNone)
		}
	})
}

func TestMouseButton_IsNone(t *testing.T) {
	t.Run("is true for none", func(t *testing.T) {
		assert.True(t, input.MouseButtonNone.IsNone())
	})
	t.Run("is false for every button", func(t *testing.T) {
		for _, button := range input.MouseButtons() {
			assert.False(t, button.IsNone())
		}
	})
}

func TestMouseButton_String(t *testing.T) {
	t.Run("names the button without its prefix", func(t *testing.T) {
		assert.Equal(t, input.MouseButtonLeft.String(), "Left")
		assert.Equal(t, input.MouseButtonForward.String(), "Forward")
	})
	t.Run("names none", func(t *testing.T) {
		assert.Equal(t, input.MouseButtonNone.String(), "None")
	})
	t.Run("gives every button a name of its own", func(t *testing.T) {
		seen := map[string]input.MouseButton{input.MouseButtonNone.String(): input.MouseButtonNone}
		for _, button := range input.MouseButtons() {
			_, taken := seen[button.String()]

			assert.False(t, taken, button.String()+" is taken: ")
			seen[button.String()] = button
		}
	})
	t.Run("numbers a value that names no button", func(t *testing.T) {
		assert.Equal(t, (input.MouseButtonForward + 1).String(), fmt.Sprintf("MouseButton(%d)", input.MouseButtonForward+1))
	})
}

func TestMouseButton_MarshalText(t *testing.T) {
	text, err := input.MouseButtonRight.MarshalText()

	assert.NoError(t, err)
	assert.Equal(t, string(text), "Right")
}

func TestMouseButton_UnmarshalText(t *testing.T) {
	t.Run("reads the name MarshalText writes", func(t *testing.T) {
		buttons := input.MouseButtons()
		for _, button := range append(buttons[:], input.MouseButtonNone) {
			text, _ := button.MarshalText()
			var read input.MouseButton

			assert.NoError(t, read.UnmarshalText(text))
			assert.Equal(t, read, button)
		}
	})
	t.Run("returns an error for any other name, keeping the button", func(t *testing.T) {
		button := input.MouseButtonMiddle

		errorstest.AssertFields(t, button.UnmarshalText([]byte("Wheel")), map[string]any{"name": "Wheel"})
		assert.Equal(t, button, input.MouseButtonMiddle)
	})
}
