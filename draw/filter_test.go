package draw_test

import (
	"encoding/json"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
)

func TestFilters(t *testing.T) {
	t.Run("lists both in order", func(t *testing.T) {
		assert.Equal(t, draw.Filters(), [2]draw.Filter{draw.FilterNearest, draw.FilterLinear})
	})
	t.Run("returns a fresh array", func(t *testing.T) {
		values := draw.Filters()
		values[0] = draw.FilterLinear

		assert.Equal(t, draw.Filters()[0], draw.FilterNearest)
	})
}

func TestParseFilter(t *testing.T) {
	t.Run("every name round-trips", func(t *testing.T) {
		for _, value := range draw.Filters() {
			parsed, err := draw.ParseFilter(value.String())

			assert.NoError(t, err, value.String()+": ")
			assert.Equal(t, parsed, value, value.String()+": ")
		}
	})
	t.Run("none", func(t *testing.T) {
		parsed, err := draw.ParseFilter("None")

		assert.NoError(t, err)
		assert.Equal(t, parsed, draw.FilterNone)
	})
	t.Run("unknown is an error", func(t *testing.T) {
		parsed, err := draw.ParseFilter("Cubic")

		assert.Error(t, err)
		assert.Equal(t, parsed, draw.FilterNone)
	})
}

func TestFilter_IsNone(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		assert.False(t, draw.FilterNearest.IsNone())
		assert.False(t, draw.FilterLinear.IsNone())
	})
	t.Run("none and out of range", func(t *testing.T) {
		assert.True(t, draw.FilterNone.IsNone())
		assert.True(t, draw.Filter(99).IsNone())
	})
}

func TestFilter_String(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		assert.Equal(t, draw.FilterNearest.String(), "Nearest")
		assert.Equal(t, draw.FilterLinear.String(), "Linear")
	})
	t.Run("none and out of range", func(t *testing.T) {
		assert.Equal(t, draw.FilterNone.String(), "None")
		assert.Equal(t, draw.Filter(99).String(), "None")
	})
}

func TestFilter_JSON(t *testing.T) {
	t.Run("wire format is the name", func(t *testing.T) {
		assert.JSON(t, draw.FilterLinear, `"Linear"`)
		assert.JSON(t, draw.FilterNone, `"None"`)
	})
	t.Run("round-trip", func(t *testing.T) {
		values := draw.Filters()
		for _, value := range append(values[:], draw.FilterNone) {
			data, err := json.Marshal(value)
			assert.NoError(t, err)

			var decoded draw.Filter
			assert.NoError(t, json.Unmarshal(data, &decoded))
			assert.Equal(t, decoded, value, value.String()+": ")
		}
	})
	t.Run("an unknown name is an error", func(t *testing.T) {
		var decoded draw.Filter

		assert.Error(t, json.Unmarshal([]byte(`"Cubic"`), &decoded))
	})
}
