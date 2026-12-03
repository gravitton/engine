package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestScene(t *testing.T) {
	t.Run("leaves a copy of the box where it is clicked", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Click(input.MouseButtonLeft, geom.Pt(200.0, 100.0))
		g.Input.Cursor = geom.Pt(400.0, 300.0)

		g.Step(1)
		assert.Equal(t, enginetest.Center(g.Commands()[0]), geom.Pt[float32](200, 100))
		assert.Equal(t, enginetest.Center(g.Commands()[1]), geom.Pt[float32](400, 300))
	})
	t.Run("leaves the copy at the size the wheel gave it in the same tick", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Input.Cursor = geom.Pt(200.0, 100.0)
		g.Input.Wheel = geom.Vec(0.0, 1.0)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)

		g.Step(1)
		assert.Equal(t, side(g.Commands()[0]), startSide*growStep)
	})
	t.Run("grows the box by its step a notch of the wheel", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(1)
		before := last(g)

		g.Scroll(1, geom.Pt(0.0, 0.0))
		assert.Equal(t, last(g), before*growStep)
	})
	t.Run("keeps the box between its smallest and largest size", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Scroll(100, geom.Pt(0.0, 0.0))
		assert.Equal(t, last(g), maxSide)
		g.Scroll(-100, geom.Pt(0.0, 0.0))
		assert.Equal(t, last(g), minSide)
	})
}

func last(g *enginetest.Game) float32 {
	commands := g.Commands()

	return side(commands[len(commands)-1])
}

func side(command draw.Command) float32 {
	return command.Transform.Scaling().X
}
