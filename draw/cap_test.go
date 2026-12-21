package draw_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
)

func TestCaps(t *testing.T) {
	t.Run("lists every one in order", func(t *testing.T) {
		assert.Equal(t, draw.Caps(), [3]draw.Cap{draw.CapButt, draw.CapSquare, draw.CapRound})
	})
	t.Run("returns a fresh array", func(t *testing.T) {
		values := draw.Caps()
		values[0] = draw.CapSquare

		assert.Equal(t, draw.Caps()[0], draw.CapButt)
	})
}

func TestCap_IsValid(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		for _, value := range draw.Caps() {
			assert.True(t, value.IsValid(), value.String()+": ")
		}
	})
	t.Run("out of range", func(t *testing.T) {
		values := draw.Caps()

		assert.False(t, draw.Cap(255).IsValid())
		assert.False(t, (values[len(values)-1] + 1).IsValid())
	})
}

func TestCap_String(t *testing.T) {
	t.Run("the constants", func(t *testing.T) {
		assert.Equal(t, draw.CapButt.String(), "Butt")
		assert.Equal(t, draw.CapSquare.String(), "Square")
		assert.Equal(t, draw.CapRound.String(), "Round")
	})
	t.Run("names every one", func(t *testing.T) {
		for _, value := range draw.Caps() {
			assert.NotContains(t, value.String(), "(", value.String()+": ")
		}
	})
	t.Run("out of range", func(t *testing.T) {
		assert.Equal(t, draw.Cap(255).String(), "Cap(255)")
		assert.Equal(t, draw.Cap(99).String(), "Cap(99)")
	})
}
