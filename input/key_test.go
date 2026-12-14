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
	_ encoding.TextMarshaler   = input.KeyNone
	_ encoding.TextUnmarshaler = (*input.Key)(nil)
)

func TestKeys(t *testing.T) {
	keys := input.Keys()

	t.Run("starts after none", func(t *testing.T) {
		assert.Equal(t, keys[0], input.KeyA)
	})
	t.Run("ends at the last key", func(t *testing.T) {
		assert.Equal(t, keys[len(keys)-1], input.KeyNumpadEqual)
		assert.Equal(t, input.KeyMax, input.KeyNumpadEqual)
	})
	t.Run("holds every key once, in increasing order", func(t *testing.T) {
		for i := 1; i < len(keys); i++ {
			assert.Equal(t, keys[i], keys[i-1]+1)
		}
	})
}

func TestParseKey(t *testing.T) {
	t.Run("returns the key of every name String prints", func(t *testing.T) {
		keys := input.Keys()
		for _, key := range append(keys[:], input.KeyNone) {
			parsed, err := input.ParseKey(key.String())

			assert.NoError(t, err)
			assert.Equal(t, parsed, key)
		}
	})
	t.Run("returns an error for any other name", func(t *testing.T) {
		for _, name := range []string{"", "KeyA", "space", "Key(200)"} {
			key, err := input.ParseKey(name)

			assert.Equal(t, err.Error(), "input: unknown key")
			errorstest.AssertFields(t, err, map[string]any{"name": name})
			assert.Equal(t, key, input.KeyNone)
		}
	})
}

func TestKey_IsNone(t *testing.T) {
	t.Run("is true for none", func(t *testing.T) {
		assert.True(t, input.KeyNone.IsNone())
	})
	t.Run("is false for every key", func(t *testing.T) {
		for _, key := range input.Keys() {
			assert.False(t, key.IsNone())
		}
	})
}

func TestKey_IsModifier(t *testing.T) {
	t.Run("is true for the modifiers", func(t *testing.T) {
		for _, key := range []input.Key{input.KeyShiftLeft, input.KeyShiftRight, input.KeyControlLeft, input.KeyControlRight, input.KeyAltLeft, input.KeyAltRight, input.KeyMetaLeft, input.KeyMetaRight} {
			assert.True(t, key.IsModifier())
		}
	})
	t.Run("is false for any other key and for none", func(t *testing.T) {
		for _, key := range []input.Key{input.KeyNone, input.KeyA, input.KeySpace, input.KeyEnter, input.KeyArrowUp} {
			assert.False(t, key.IsModifier())
		}
	})
}

func TestKey_String(t *testing.T) {
	t.Run("names the key without its prefix", func(t *testing.T) {
		assert.Equal(t, input.KeyA.String(), "A")
		assert.Equal(t, input.KeyDigit0.String(), "Digit0")
		assert.Equal(t, input.KeyShiftLeft.String(), "ShiftLeft")
		assert.Equal(t, input.KeyNumpadEqual.String(), "NumpadEqual")
	})
	t.Run("names none", func(t *testing.T) {
		assert.Equal(t, input.KeyNone.String(), "None")
	})
	t.Run("gives every key a name of its own", func(t *testing.T) {
		seen := map[string]input.Key{input.KeyNone.String(): input.KeyNone}
		for _, key := range input.Keys() {
			_, taken := seen[key.String()]

			assert.False(t, taken, key.String()+" is taken: ")
			seen[key.String()] = key
		}
	})
	t.Run("numbers a value that names no key", func(t *testing.T) {
		assert.Equal(t, (input.KeyNumpadEqual + 1).String(), fmt.Sprintf("Key(%d)", input.KeyNumpadEqual+1))
	})
}

func TestKey_MarshalText(t *testing.T) {
	text, err := input.KeyArrowLeft.MarshalText()

	assert.NoError(t, err)
	assert.Equal(t, string(text), "ArrowLeft")
}

func TestKey_UnmarshalText(t *testing.T) {
	t.Run("reads the name MarshalText writes", func(t *testing.T) {
		keys := input.Keys()
		for _, key := range append(keys[:], input.KeyNone) {
			text, _ := key.MarshalText()
			var read input.Key

			assert.NoError(t, read.UnmarshalText(text))
			assert.Equal(t, read, key)
		}
	})
	t.Run("returns an error for any other name, keeping the key", func(t *testing.T) {
		key := input.KeySpace

		errorstest.AssertFields(t, key.UnmarshalText([]byte("Spacebar")), map[string]any{"name": "Spacebar"})
		assert.Equal(t, key, input.KeySpace)
	})
}
