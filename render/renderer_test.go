package render_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/render"
)

func TestRenderer_List(t *testing.T) {
	var renderer render.Renderer

	assert.Same(t, renderer.List(), renderer.List())
}

func TestRenderer_Flush(t *testing.T) {
	t.Run("appends to what the frame holds", func(t *testing.T) {
		var renderer render.Renderer
		renderer.List().Clear(faint)
		frame := driver.Frame{Clears: []driver.Clear{{Color: darkPremultiplied}}}
		renderer.Flush(&frame)

		assert.Equal(t, frame.Clears, []driver.Clear{{Color: darkPremultiplied}, {Color: faintPremultiplied}})
	})
	t.Run("empties the list", func(t *testing.T) {
		var renderer render.Renderer
		renderer.List().Clear(dark)
		renderer.Flush(&driver.Frame{})

		assert.Empty(t, flushed(&renderer).Clears)
	})
	t.Run("leaves the zero renderer empty", func(t *testing.T) {
		var renderer render.Renderer

		assert.Equal(t, flushed(&renderer), driver.Frame{})
	})
	t.Run("allocates nothing once the frame has room", func(t *testing.T) {
		var renderer render.Renderer
		var frame driver.Frame
		record := func() {
			frame.Reset()
			renderer.List().Clear(dark)
			renderer.Flush(&frame)
		}
		record()

		assert.Equal(t, testing.AllocsPerRun(100, record), 0.0)
	})
}
