package draw_test

import (
	"encoding/json"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
)

func TestBlends(t *testing.T) {
	t.Run("lists every one in order", func(t *testing.T) {
		assert.Equal(t, draw.Blends(), [3]draw.Blend{draw.BlendOver, draw.BlendAdd, draw.BlendMultiply})
	})
	t.Run("returns a fresh array", func(t *testing.T) {
		values := draw.Blends()
		values[0] = draw.BlendAdd

		assert.Equal(t, draw.Blends()[0], draw.BlendOver)
	})
}

func TestParseBlend(t *testing.T) {
	t.Run("every name round-trips", func(t *testing.T) {
		for _, value := range draw.Blends() {
			parsed, err := draw.ParseBlend(value.String())

			assert.NoError(t, err, value.String()+": ")
			assert.Equal(t, parsed, value, value.String()+": ")
		}
	})
	t.Run("none", func(t *testing.T) {
		parsed, err := draw.ParseBlend("None")

		assert.NoError(t, err)
		assert.Equal(t, parsed, draw.BlendNone)
	})
	t.Run("unknown is an error", func(t *testing.T) {
		parsed, err := draw.ParseBlend("Screen")

		assert.Error(t, err)
		assert.Equal(t, parsed, draw.BlendNone)
	})
}

func TestBlend_IsNone(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		assert.False(t, draw.BlendOver.IsNone())
		assert.False(t, draw.BlendAdd.IsNone())
		assert.False(t, draw.BlendMultiply.IsNone())
	})
	t.Run("none and out of range", func(t *testing.T) {
		assert.True(t, draw.BlendNone.IsNone())
		assert.True(t, draw.Blend(99).IsNone())
	})
}

func TestBlend_String(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		assert.Equal(t, draw.BlendOver.String(), "Over")
		assert.Equal(t, draw.BlendAdd.String(), "Add")
		assert.Equal(t, draw.BlendMultiply.String(), "Multiply")
	})
	t.Run("none and out of range", func(t *testing.T) {
		assert.Equal(t, draw.BlendNone.String(), "None")
		assert.Equal(t, draw.Blend(99).String(), "None")
	})
}

func TestBlend_JSON(t *testing.T) {
	t.Run("wire format is the name", func(t *testing.T) {
		assert.JSON(t, draw.BlendAdd, `"Add"`)
		assert.JSON(t, draw.BlendNone, `"None"`)
	})
	t.Run("round-trip", func(t *testing.T) {
		values := draw.Blends()
		for _, value := range append(values[:], draw.BlendNone) {
			data, err := json.Marshal(value)
			assert.NoError(t, err)

			var decoded draw.Blend
			assert.NoError(t, json.Unmarshal(data, &decoded))
			assert.Equal(t, decoded, value, value.String()+": ")
		}
	})
	t.Run("an unknown name is an error", func(t *testing.T) {
		var decoded draw.Blend

		assert.Error(t, json.Unmarshal([]byte(`"Screen"`), &decoded))
	})
}
