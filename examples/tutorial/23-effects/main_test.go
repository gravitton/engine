package main

import (
	"image/color"
	"testing"

	"github.com/gravitton/engine/clock"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestScene(t *testing.T) {
	t.Run("adds the lights over a black stage, white where all three meet", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(1)

		assert.Equal(t, lights(g)[0].Style.Blend, draw.BlendAdd)
		assert.Equal(t, g.Capture().RGBAAt(320, 180), color.RGBA{R: 255, G: 255, B: 255, A: 255})
	})
	t.Run("multiplies the lights over a white stage after B, black where all three meet", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Press(input.KeyB)
		assert.Equal(t, lights(g)[0].Style.Blend, draw.BlendMultiply)
		assert.Equal(t, g.Capture().RGBAAt(320, 180), color.RGBA{A: 255})
	})
	t.Run("cuts the lights at the edges of the stage", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(1)

		for _, light := range lights(g) {
			assert.Equal(t, light.Style.Clip, draw.ClipTo(geom.BoxFromCenter(geom.Pt(320, 180), stage)))
		}
		assert.Equal(t, g.Capture().RGBAAt(298, 285), opaque(background))
	})
	t.Run("switches the filter of the glow on F", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(1)
		assert.Equal(t, lights(g)[0].Style.Filter, draw.FilterNearest)

		g.Press(input.KeyF)
		assert.Equal(t, lights(g)[0].Style.Filter, draw.FilterLinear)
	})
	t.Run("fades every color to gray on D, and back on D again", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Press(input.KeyD)
		g.Step(clock.TickRate)
		for _, command := range g.Commands() {
			assert.Equal(t, command.Style.Effect, draw.Effect{Desaturation: 1})
		}

		g.Press(input.KeyD)
		g.Step(clock.TickRate)
		for _, command := range g.Commands() {
			assert.Equal(t, command.Style.Effect, draw.Effect{})
		}
	})
}

func lights(g *enginetest.Game) []draw.Command {
	return g.Commands()[1:]
}

func opaque(c draw.Color) color.RGBA {
	n := c.NRGBA()

	return color.RGBA{R: n.R, G: n.G, B: n.B, A: 255}
}
