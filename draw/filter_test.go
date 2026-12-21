package draw_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
)

func TestFilters(t *testing.T) {
	t.Run("lists every one in order", func(t *testing.T) {
		assert.Equal(t, draw.Filters(), [2]draw.Filter{draw.FilterNearest, draw.FilterLinear})
	})
	t.Run("returns a fresh array", func(t *testing.T) {
		values := draw.Filters()
		values[0] = draw.FilterLinear

		assert.Equal(t, draw.Filters()[0], draw.FilterNearest)
	})
}

func TestFilter_IsValid(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		for _, value := range draw.Filters() {
			assert.True(t, value.IsValid(), value.String()+": ")
		}
	})
	t.Run("out of range", func(t *testing.T) {
		values := draw.Filters()

		assert.False(t, draw.Filter(255).IsValid())
		assert.False(t, (values[len(values)-1] + 1).IsValid())
	})
}

func TestFilter_String(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		assert.Equal(t, draw.FilterNearest.String(), "Nearest")
		assert.Equal(t, draw.FilterLinear.String(), "Linear")
	})
	t.Run("names every one", func(t *testing.T) {
		for _, value := range draw.Filters() {
			assert.NotContains(t, value.String(), "(", value.String()+": ")
		}
	})
	t.Run("out of range", func(t *testing.T) {
		assert.Equal(t, draw.Filter(255).String(), "Filter(255)")
		assert.Equal(t, draw.Filter(99).String(), "Filter(99)")
	})
}
