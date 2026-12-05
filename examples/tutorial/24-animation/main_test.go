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
	t.Run("stands breathing, a frame of the first row every half a second", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Step(1)
		assert.Equal(t, frame(g), geom.Pt(0, 0))
		g.Step(30)
		assert.Equal(t, frame(g), geom.Pt(1, 0))
		g.Step(30)
		assert.Equal(t, frame(g), geom.Pt(0, 0))
	})
	t.Run("walks the frames of the second row while an arrow is held, moving by its speed", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Input.Keys = input.SetOf(input.KeyArrowRight)

		var columns []int
		for range 4 {
			g.Step(1)
			before := enginetest.Center(walker(g)).X
			g.Step(7)
			columns = append(columns, frame(g).X)
			assert.Equal(t, frame(g).Y, 1)
			assert.Equal(t, enginetest.Center(walker(g)).X-before, float32(7*speed))
		}
		assert.Equal(t, columns, []int{0, 1, 2, 3})
	})
	t.Run("faces the way it walks", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Hold(input.KeyArrowLeft, 5)
		assert.Less(t, walker(g).Transform.A, float32(0))
		g.Hold(input.KeyArrowRight, 5)
		assert.Greater(t, walker(g).Transform.A, float32(0))
	})
	t.Run("stops at the edge of the screen", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Hold(input.KeyArrowRight, 600)
		assert.Equal(t, enginetest.Center(walker(g)).X, float32(640))
	})
	t.Run("waves once on Space, standing still whatever is held, then walks or stands again", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(1)
		before := enginetest.Center(walker(g))

		g.Press(input.KeySpace)
		g.Input.Keys = input.SetOf(input.KeyArrowRight)
		columns := []int{frame(g).X}
		for range 4 {
			g.Step(8)
			columns = append(columns, frame(g).X)
			assert.Equal(t, frame(g).Y, 2)
		}
		assert.Equal(t, columns, []int{0, 1, 0, 1, 0})
		assert.Equal(t, enginetest.Center(walker(g)), before)

		g.Step(8)
		assert.Equal(t, frame(g).Y, 1)
		g.Input.Keys = input.Set[input.Key]{}
		g.Step(1)
		assert.Equal(t, frame(g).Y, 0)
	})
	t.Run("waves again on Space pressed at the tick the wave ends", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Press(input.KeySpace)
		g.Step(38)
		g.Press(input.KeySpace)
		assert.Equal(t, frame(g), geom.Pt(0, 2))
		g.Step(8)
		assert.Equal(t, frame(g), geom.Pt(1, 2))
	})
}

func walker(g *enginetest.Game) draw.Command {
	return g.Commands()[1]
}

func frame(g *enginetest.Game) geom.Point[int] {
	return walker(g).Sprite.Region.Min.Divide(cell)
}
