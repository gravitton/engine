package ebitengine

import (
	"slices"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestSampler_Held(t *testing.T) {
	t.Run("holds the keys Ebitengine reports held", func(t *testing.T) {
		held := (&sampler{}).held(keys, func(key ebiten.Key) bool {
			return key == ebiten.KeyA || key == ebiten.KeyZ
		})

		assert.Equal(t, held, input.SetOf(input.KeyA, input.KeyZ))
	})
	t.Run("holds the mouse buttons Ebitengine reports held", func(t *testing.T) {
		held := (&sampler{}).held(mouseButtons, func(button ebiten.MouseButton) bool {
			return button == ebiten.MouseButtonLeft
		})

		assert.Equal(t, held, input.SetOf(input.MouseButtonLeft))
	})
	t.Run("holds nothing when Ebitengine reports nothing held", func(t *testing.T) {
		held := (&sampler{}).held(keys, func(ebiten.Key) bool {
			return false
		})

		assert.Equal(t, held, input.Set[input.Key]{})
	})
}

func TestKeys(t *testing.T) {
	t.Run("holds every key", func(t *testing.T) {
		all := input.Keys()
		held := (&sampler{}).held(keys, func(ebiten.Key) bool {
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
		held := (&sampler{}).held(mouseButtons, func(ebiten.MouseButton) bool {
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
	t.Run("puts each gamepad of the standard layout in the first place free", func(t *testing.T) {
		var s sampler
		gamepads := s.gamepads([]ebiten.GamepadID{4, 9, 2}, fake(9))

		assert.True(t, gamepads[0].Connected)
		assert.True(t, gamepads[1].Connected)
		assert.False(t, gamepads[2].Connected)
		assert.Equal(t, s.places[0].id, ebiten.GamepadID(4))
		assert.Equal(t, s.places[1].id, ebiten.GamepadID(2))
	})
	t.Run("keeps a gamepad in its place while it stays connected, and frees the place of one gone", func(t *testing.T) {
		var s sampler
		s.gamepads([]ebiten.GamepadID{4, 2}, fake())
		gamepads := s.gamepads([]ebiten.GamepadID{2, 7}, fake())

		assert.Equal(t, s.places[0].id, ebiten.GamepadID(7))
		assert.Equal(t, s.places[1].id, ebiten.GamepadID(2))
		assert.True(t, gamepads[0].Connected)
	})
	t.Run("puts no gamepad past the places there are", func(t *testing.T) {
		var s sampler
		gamepads := s.gamepads([]ebiten.GamepadID{1, 2, 3, 4, 5}, fake())

		for _, gamepad := range gamepads {
			assert.True(t, gamepad.Connected)
		}
		assert.False(t, s.placed(5))
	})
	t.Run("reports the buttons held, the sticks and the triggers", func(t *testing.T) {
		var s sampler
		query := fake()
		query.pressed = func(_ ebiten.GamepadID, button ebiten.StandardGamepadButton) bool {
			return button == ebiten.StandardGamepadButtonRightBottom || button == ebiten.StandardGamepadButtonLeftTop
		}
		query.axis = func(_ ebiten.GamepadID, axis ebiten.StandardGamepadAxis) float64 {
			return float64(axis) + 0.5
		}
		query.value = func(_ ebiten.GamepadID, button ebiten.StandardGamepadButton) float64 {
			if button == ebiten.StandardGamepadButtonFrontBottomRight {
				return 0.75
			}

			return 0.25
		}
		gamepad := s.gamepads([]ebiten.GamepadID{1}, query)[0]

		assert.Equal(t, gamepad.Buttons, input.SetOf(input.GamepadButtonSouth, input.GamepadButtonDpadUp))
		assert.Equal(t, gamepad.Axes, [input.GamepadAxisMax + 1]float64{0.5, 1.5, 2.5, 3.5, 0.25, 0.75})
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
	assert.Equal(t, (&sampler{}).text([]rune("hé")).String(), "hé")
}

// fake returns the query of gamepads of the standard layout but those of the IDs given, of nothing
// held and every stick and trigger at rest.
func fake(nonstandard ...ebiten.GamepadID) pads {
	return pads{
		standard: func(id ebiten.GamepadID) bool {
			return !slices.Contains(nonstandard, id)
		},
		pressed: func(ebiten.GamepadID, ebiten.StandardGamepadButton) bool {
			return false
		},
		value: func(ebiten.GamepadID, ebiten.StandardGamepadButton) float64 {
			return 0
		},
		axis: func(ebiten.GamepadID, ebiten.StandardGamepadAxis) float64 {
			return 0
		},
	}
}
