package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

func TestKeyboard(t *testing.T) {
	for _, row := range []struct {
		name      string
		keys      input.Set[input.Key]
		direction geom.Direction
	}{
		{"right", input.SetOf(input.KeyArrowRight), geom.DirectionRight},
		{"right and up", input.SetOf(input.KeyArrowRight, input.KeyArrowUp), geom.DirectionUpRight},
		{"left and down", input.SetOf(input.KeyArrowLeft, input.KeyArrowDown), geom.DirectionDownLeft},
		{"neither left nor right", input.SetOf(input.KeyArrowLeft, input.KeyArrowRight), geom.DirectionNone},
	} {
		t.Run("moves the box by its speed a tick "+row.name, func(t *testing.T) {
			g := enginetest.Start(t, engine.Config{}, setup)
			g.Input.Keys = row.keys
			g.Step(1)
			before := enginetest.Center(g.Commands()[0])

			g.Step(10)
			expected := before.Add(row.direction.Vector[float32](10 * speed))
			geomtest.AssertPoint(t, enginetest.Center(g.Commands()[0]), expected)
		})
	}
	t.Run("switches the color once however long Space is held", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(1)
		first := tint(g)

		g.Hold(input.KeySpace, 10)
		assert.NotEqual(t, tint(g), first)
	})
	t.Run("switches the color back with Space pressed again", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(1)
		first := tint(g)
		g.Press(input.KeySpace)

		g.Press(input.KeySpace)
		assert.Equal(t, tint(g), first)
	})
	t.Run("lights the screen while any key is held", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(1)
		dark := g.Clears()[0]
		g.Input.Keys = input.SetOf(input.KeyQ)
		g.Step(1)
		lit := g.Clears()[0]

		g.Input.Keys = input.Set[input.Key]{}
		g.Step(1)
		assert.NotEqual(t, lit, dark)
		assert.Equal(t, g.Clears()[0], dark)
	})
}

func tint(g *enginetest.Game) draw.Color {
	return g.Commands()[0].Style.Tint
}
