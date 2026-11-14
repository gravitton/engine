package render_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/render"
	geom "github.com/gravitton/geometry"
)

func TestRenderer_List(t *testing.T) {
	var renderer render.Renderer

	assert.Same(t, renderer.List(), renderer.List())
}

func TestRenderer_Resize(t *testing.T) {
	var renderer render.Renderer
	renderer.Resize(geom.Sz(640, 360))
	renderer.Resize(geom.Sz(1280, 720))

	assert.Equal(t, renderer.List().Screen(), geom.Sz(1280, 720))
}

func TestRenderer_Flush(t *testing.T) {
	t.Run("appends to what the frame holds", func(t *testing.T) {
		var renderer render.Renderer
		renderer.List().Clear(faint)
		frame := driver.Frame{Clears: []driver.Clear{{Color: darkPremultiplied}}}
		renderer.Flush(&frame)

		assert.Equal(t, frame.Clears, []driver.Clear{{Color: darkPremultiplied}, {Color: faintPremultiplied}})
	})
	t.Run("sorts the sprites by order", func(t *testing.T) {
		var renderer render.Renderer
		list := renderer.List()
		list.Sprite(unit, at(0), render.Style{Order: 2})
		list.Sprite(unit, at(1), render.Style{Order: -1})
		list.Sprite(unit, at(2), render.Style{Order: 0})

		assert.Equal(t, origins(flushed(&renderer)), []float32{1, 2, 0})
	})
	t.Run("keeps the order recorded within a layer", func(t *testing.T) {
		var renderer render.Renderer
		list := renderer.List()
		for x := range 5 {
			list.Sprite(unit, at(float32(x)), render.Style{Order: 1})
		}

		assert.Equal(t, origins(flushed(&renderer)), []float32{0, 1, 2, 3, 4})
	})
	t.Run("runs the sprites in one draw of two triangles each", func(t *testing.T) {
		var renderer render.Renderer
		renderer.List().Sprite(unit, at(0), render.Style{})
		renderer.List().Sprite(unit, at(1), render.Style{})
		frame := flushed(&renderer)

		assert.Equal(t, frame.Draws, []driver.Draw{{Vertices: driver.Span{Count: 8}, Indices: driver.Span{Count: 12}}})
		assert.Equal(t, frame.Indices, []uint16{0, 1, 2, 0, 2, 3, 4, 5, 6, 4, 6, 7})
	})
	t.Run("starts a draw where the vertices of one are full", func(t *testing.T) {
		var renderer render.Renderer
		for range 1<<14 + 1 {
			renderer.List().Sprite(unit, at(0), render.Style{})
		}
		frame := flushed(&renderer)

		assert.Equal(t, frame.Draws, []driver.Draw{
			{Vertices: driver.Span{Count: 1 << 16}, Indices: driver.Span{Count: 6 << 14}},
			{Vertices: driver.Span{First: 1 << 16, Count: 4}, Indices: driver.Span{First: 6 << 14, Count: 6}},
		})
		assert.Equal(t, frame.Indices[len(frame.Indices)-6:], []uint16{0, 1, 2, 0, 2, 3})
	})
	t.Run("empties the list", func(t *testing.T) {
		var renderer render.Renderer
		renderer.List().Clear(dark)
		renderer.List().Sprite(unit, at(0), render.Style{})
		renderer.Flush(&driver.Frame{})
		frame := flushed(&renderer)

		assert.Empty(t, frame.Clears)
		assert.Empty(t, frame.Draws)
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
			renderer.List().Sprite(unit, at(0), render.Style{Order: 1})
			renderer.List().Sprite(unit, at(1), render.Style{})
			renderer.Flush(&frame)
		}
		record()

		assert.Equal(t, testing.AllocsPerRun(100, record), 0.0)
	})
}
