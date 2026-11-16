package raylib

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
)

func TestKeys(t *testing.T) {
	t.Run("holds every key", func(t *testing.T) {
		for _, key := range input.Keys() {
			_, ok := keys[key]
			assert.True(t, ok, key.String()+" is not held: ")
		}
	})
	t.Run("holds every raylib key once", func(t *testing.T) {
		seen := map[int32]bool{}
		for _, raylibKey := range keys {
			seen[raylibKey] = true
		}

		assert.Equal(t, len(seen), len(keys))
	})
}

func TestMouseButtons(t *testing.T) {
	t.Run("holds every button", func(t *testing.T) {
		for _, button := range input.MouseButtons() {
			_, ok := mouseButtons[button]
			assert.True(t, ok, button.String()+" is not held: ")
		}
	})
	t.Run("holds every raylib button once", func(t *testing.T) {
		seen := map[int32]bool{}
		for _, raylibButton := range mouseButtons {
			seen[int32(raylibButton)] = true
		}

		assert.Equal(t, len(seen), len(mouseButtons))
	})
}
