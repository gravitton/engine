package raylib

import (
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
)

func TestSampler_Held(t *testing.T) {
	t.Run("holds the keys raylib reports held", func(t *testing.T) {
		held := sampler{}.held(keys, func(key int32) bool {
			return key == rl.KeyA || key == rl.KeyZ
		})

		assert.Equal(t, held, input.SetOf(input.KeyA, input.KeyZ))
	})
	t.Run("holds the mouse buttons raylib reports held", func(t *testing.T) {
		held := sampler{}.held(mouseButtons, func(button rl.MouseButton) bool {
			return button == rl.MouseButtonLeft
		})

		assert.Equal(t, held, input.SetOf(input.MouseButtonLeft))
	})
	t.Run("holds nothing when raylib reports nothing held", func(t *testing.T) {
		held := sampler{}.held(keys, func(int32) bool {
			return false
		})

		assert.Equal(t, held, input.Set[input.Key]{})
	})
}

func TestKeys(t *testing.T) {
	t.Run("holds every key", func(t *testing.T) {
		all := input.Keys()
		held := sampler{}.held(keys, func(int32) bool {
			return true
		})

		assert.Equal(t, held, input.SetOf(all[:]...))
	})
	t.Run("pairs every key once, in order", func(t *testing.T) {
		all := input.Keys()
		assert.Length(t, keys, len(all))
		for i, row := range keys {
			assert.Equal(t, row.button, all[i], row.button.String()+": ")
		}
	})
}

func TestMouseButtons(t *testing.T) {
	t.Run("holds every button", func(t *testing.T) {
		all := input.MouseButtons()
		held := sampler{}.held(mouseButtons, func(rl.MouseButton) bool {
			return true
		})

		assert.Equal(t, held, input.SetOf(all[:]...))
	})
	t.Run("pairs every button once, in order", func(t *testing.T) {
		all := input.MouseButtons()
		assert.Length(t, mouseButtons, len(all))
		for i, row := range mouseButtons {
			assert.Equal(t, row.button, all[i], row.button.String()+": ")
		}
	})
}

func TestSampler_Gamepads(t *testing.T) {
	t.Run("connects the gamepads raylib reports available, each in its place", func(t *testing.T) {
		gamepads := sampler{}.gamepads(fake(1, 3))

		assert.Equal(t, []bool{gamepads[0].Connected, gamepads[1].Connected, gamepads[2].Connected, gamepads[3].Connected}, []bool{false, true, false, true})
	})
	t.Run("reports the buttons held, the sticks, and the triggers from nothing to one", func(t *testing.T) {
		query := fake(0)
		query.down = func(_, button int32) bool {
			return button == rl.GamepadButtonRightFaceDown || button == rl.GamepadButtonLeftFaceUp
		}
		query.axis = func(_, axis int32) float32 {
			if axis == rl.GamepadAxisLeftTrigger {
				return -1
			}
			if axis == rl.GamepadAxisRightTrigger {
				return 1
			}

			return float32(axis) + 0.5
		}
		gamepad := sampler{}.gamepads(query)[0]

		assert.Equal(t, gamepad.Buttons, input.SetOf(input.GamepadButtonSouth, input.GamepadButtonDpadUp))
		assert.Equal(t, gamepad.Axes, [input.GamepadAxisMax + 1]float64{0.5, 1.5, 2.5, 3.5, 0, 1})
	})
}

func TestGamepadButtons(t *testing.T) {
	all := input.GamepadButtons()
	assert.Length(t, gamepadButtons, len(all))
	for i, row := range gamepadButtons {
		assert.Equal(t, row.button, all[i], row.button.String()+": ")
	}
}

func TestSampler_Text(t *testing.T) {
	queue := []int32{'h', 'é', 0, 'x'}
	text := sampler{}.text(func() int32 {
		next := queue[0]
		queue = queue[1:]

		return next
	})

	assert.Equal(t, text.String(), "hé")
}

// fake returns the query of the gamepads available in the places given, of nothing held and every
// stick and trigger at rest.
func fake(available ...int32) pads {
	return pads{
		available: func(gamepad int32) bool {
			return slices.Contains(available, gamepad)
		},
		down: func(int32, int32) bool {
			return false
		},
		axis: func(int32, int32) float32 {
			return 0
		},
	}
}
