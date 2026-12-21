package draw_test

import (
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

func TestBlend_IsValid(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		for _, value := range draw.Blends() {
			assert.True(t, value.IsValid(), value.String()+": ")
		}
	})
	t.Run("out of range", func(t *testing.T) {
		values := draw.Blends()

		assert.False(t, draw.Blend(255).IsValid())
		assert.False(t, (values[len(values)-1] + 1).IsValid())
	})
}

func TestBlend_String(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		assert.Equal(t, draw.BlendOver.String(), "Over")
		assert.Equal(t, draw.BlendAdd.String(), "Add")
		assert.Equal(t, draw.BlendMultiply.String(), "Multiply")
	})
	t.Run("names every one", func(t *testing.T) {
		for _, value := range draw.Blends() {
			assert.NotContains(t, value.String(), "(", value.String()+": ")
		}
	})
	t.Run("out of range", func(t *testing.T) {
		assert.Equal(t, draw.Blend(255).String(), "Blend(255)")
		assert.Equal(t, draw.Blend(99).String(), "Blend(99)")
	})
}
