package main

import (
	"image/color"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestScene(t *testing.T) {
	t.Run("keeps a drag painted into the tile in the frames after it", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Drag(input.MouseButtonLeft, geom.Pt(96.0, 116.0), geom.Pt(224.0, 116.0))
		g.Step(10)

		capture := g.Capture()
		assert.Equal(t, capture.RGBAAt(160, 116), color.RGBA{R: 255, G: 255, B: 255, A: 255})
		assert.Equal(t, capture.RGBAAt(160, 250), opaque(paper))
	})
	t.Run("starts a stroke where the button went down, before the cursor moved on", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Input.Cursor = geom.Pt(96.0, 116.0)
		g.Step(1)
		g.Input.MouseButtons = g.Input.MouseButtons.Add(input.MouseButtonLeft)
		g.Input.Cursor = geom.Pt(224.0, 116.0)

		g.Step(1)
		assert.Equal(t, g.Capture().RGBAAt(100, 116), color.RGBA{R: 255, G: 255, B: 255, A: 255})
	})
	t.Run("draws the tile and its copies as sprites alone, however much was painted", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Drag(input.MouseButtonLeft, geom.Pt(96.0, 116.0), geom.Pt(224.0, 244.0))

		g.Step(1)
		assert.Length(t, g.Commands(), 2+len(copies))
	})
	t.Run("clears the tile on Backspace", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Drag(input.MouseButtonLeft, geom.Pt(96.0, 116.0), geom.Pt(224.0, 116.0))

		g.Press(input.KeyBackspace)
		assert.Equal(t, g.Capture().RGBAAt(160, 116), opaque(paper))
	})
	t.Run("maps a point of the panel onto the texel beneath it", func(t *testing.T) {
		s := &scene{}

		assert.Equal(t, s.texel(geom.Pt(32.0, 52.0)), geom.Pt(0.0, 0.0))
		assert.Equal(t, s.texel(geom.Pt(160.0, 180.0)), geom.Pt(32.0, 32.0))
	})
}

func opaque(c draw.Color) color.RGBA {
	n := c.NRGBA()

	return color.RGBA{R: n.R, G: n.G, B: n.B, A: 255}
}
