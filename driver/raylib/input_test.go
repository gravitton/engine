package raylib

import (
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
