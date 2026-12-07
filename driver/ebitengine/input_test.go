package ebitengine

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestSampler_Held(t *testing.T) {
	t.Run("holds the keys Ebitengine reports held", func(t *testing.T) {
		held := sampler{}.held(keys, func(key ebiten.Key) bool {
			return key == ebiten.KeyA || key == ebiten.KeyZ
		})

		assert.Equal(t, held, input.SetOf(input.KeyA, input.KeyZ))
	})
	t.Run("holds the mouse buttons Ebitengine reports held", func(t *testing.T) {
		held := sampler{}.held(mouseButtons, func(button ebiten.MouseButton) bool {
			return button == ebiten.MouseButtonLeft
		})

		assert.Equal(t, held, input.SetOf(input.MouseButtonLeft))
	})
	t.Run("holds nothing when Ebitengine reports nothing held", func(t *testing.T) {
		held := sampler{}.held(keys, func(ebiten.Key) bool {
			return false
		})

		assert.Equal(t, held, input.Set[input.Key]{})
	})
}

func TestKeys(t *testing.T) {
	t.Run("holds every key", func(t *testing.T) {
		all := input.Keys()
		held := sampler{}.held(keys, func(ebiten.Key) bool {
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
		held := sampler{}.held(mouseButtons, func(ebiten.MouseButton) bool {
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
