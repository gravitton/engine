package ebitengine

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
)

func TestKeys(t *testing.T) {
	t.Run("holds every key", func(t *testing.T) {
		var held input.Set[input.Key]
		for _, key := range keys {
			held = held.Add(key)
		}

		for _, key := range input.Keys() {
			assert.True(t, held.Contains(key), key.String()+" is not held: ")
		}
	})
	t.Run("holds every key once", func(t *testing.T) {
		assert.Equal(t, len(keys), len(input.Keys()))
	})
}

func TestMouseButtons(t *testing.T) {
	t.Run("holds every button", func(t *testing.T) {
		var held input.Set[input.MouseButton]
		for _, button := range mouseButtons {
			held = held.Add(button)
		}

		for _, button := range input.MouseButtons() {
			assert.True(t, held.Contains(button), button.String()+" is not held: ")
		}
	})
	t.Run("holds every button once", func(t *testing.T) {
		assert.Equal(t, len(mouseButtons), len(input.MouseButtons()))
	})
}
