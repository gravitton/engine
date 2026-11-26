package draw_test

import (
	"encoding/json"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
)

func TestCaps(t *testing.T) {
	t.Run("lists both in order", func(t *testing.T) {
		assert.Equal(t, draw.Caps(), [3]draw.Cap{draw.CapButt, draw.CapSquare, draw.CapRound})
	})
	t.Run("returns a fresh array", func(t *testing.T) {
		values := draw.Caps()
		values[0] = draw.CapSquare

		assert.Equal(t, draw.Caps()[0], draw.CapButt)
	})
}

func TestParseCap(t *testing.T) {
	t.Run("every name round-trips", func(t *testing.T) {
		for _, value := range draw.Caps() {
			parsed, err := draw.ParseCap(value.String())

			assert.NoError(t, err, value.String()+": ")
			assert.Equal(t, parsed, value, value.String()+": ")
		}
	})
	t.Run("none", func(t *testing.T) {
		parsed, err := draw.ParseCap("None")

		assert.NoError(t, err)
		assert.Equal(t, parsed, draw.CapNone)
	})
	t.Run("unknown is an error", func(t *testing.T) {
		parsed, err := draw.ParseCap("Arrow")

		assert.Error(t, err)
		assert.Equal(t, parsed, draw.CapNone)
	})
}

func TestCap_IsNone(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		assert.False(t, draw.CapButt.IsNone())
		assert.False(t, draw.CapSquare.IsNone())
		assert.False(t, draw.CapRound.IsNone())
	})
	t.Run("none and out of range", func(t *testing.T) {
		assert.True(t, draw.CapNone.IsNone())
		assert.True(t, draw.Cap(99).IsNone())
	})
}

func TestCap_String(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		assert.Equal(t, draw.CapButt.String(), "Butt")
		assert.Equal(t, draw.CapSquare.String(), "Square")
		assert.Equal(t, draw.CapRound.String(), "Round")
	})
	t.Run("none and out of range", func(t *testing.T) {
		assert.Equal(t, draw.CapNone.String(), "None")
		assert.Equal(t, draw.Cap(99).String(), "None")
	})
}

func TestCap_JSON(t *testing.T) {
	t.Run("wire format is the name", func(t *testing.T) {
		assert.JSON(t, draw.CapSquare, `"Square"`)
		assert.JSON(t, draw.CapNone, `"None"`)
	})
	t.Run("round-trip", func(t *testing.T) {
		values := draw.Caps()
		for _, value := range append(values[:], draw.CapNone) {
			data, err := json.Marshal(value)
			assert.NoError(t, err)

			var decoded draw.Cap
			assert.NoError(t, json.Unmarshal(data, &decoded))
			assert.Equal(t, decoded, value, value.String()+": ")
		}
	})
	t.Run("an unknown name is an error", func(t *testing.T) {
		var decoded draw.Cap

		assert.Error(t, json.Unmarshal([]byte(`"Arrow"`), &decoded))
	})
}
