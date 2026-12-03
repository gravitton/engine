package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

func TestScene(t *testing.T) {
	t.Run("routes to the cell under the cursor however the camera moves", func(t *testing.T) {
		g, s := started(t)
		goal := grid.Index{X: 11, Y: 1}
		g.Scroll(2, geom.Pt(400.0, 100.0))
		g.Drag(input.MouseButtonRight, geom.Pt(300.0, 200.0), geom.Pt(250.0, 260.0))

		g.Input.Cursor = screenAt(s, goal)
		g.Step(1)
		assert.Equal(t, s.route[0], start)
		assert.Equal(t, s.route[len(s.route)-1], goal)
	})
	t.Run("routes nowhere through water, nor onto it", func(t *testing.T) {
		g, s := started(t)

		for cell := range s.land.All() {
			g.Input.Cursor = screenAt(s, cell.Index())
			g.Step(1)
			if *cell.Value() == water {
				assert.Empty(t, s.route)
			}
			for _, index := range s.route {
				assert.NotEqual(t, *s.land.Cell(index).Value(), water)
			}
		}
	})
	t.Run("reaches the cells whose cheapest route costs at most the budget", func(t *testing.T) {
		g, s := started(t)

		for cell := range s.land.All() {
			g.Input.Cursor = screenAt(s, cell.Index())
			g.Step(1)
			cost, reached := s.reach.CostTo(cell.Index())
			assert.Equal(t, reached, s.route != nil && routeCost(s) <= budget)
			if reached {
				assert.EqualDelta(t, cost, routeCost(s), 1e-9)
			}
		}
	})
	t.Run("draws the route white only beyond the reach", func(t *testing.T) {
		g, s := started(t)

		g.Input.Cursor = screenAt(s, grid.Index{X: 3, Y: 3})
		g.Step(1)
		assert.Length(t, g.CommandsOfOrder(orderRoute), 1)
		assert.Empty(t, g.CommandsOfOrder(orderBeyond))
		g.Input.Cursor = screenAt(s, grid.Index{X: 11, Y: 1})
		g.Step(1)
		assert.Length(t, g.CommandsOfOrder(orderRoute), 1)
		assert.Length(t, g.CommandsOfOrder(orderBeyond), 1)
	})
	t.Run("moves the unit on a click within its reach, and not beyond", func(t *testing.T) {
		g, s := started(t)
		near, far := grid.Index{X: 3, Y: 3}, grid.Index{X: 11, Y: 1}

		g.Click(input.MouseButtonLeft, screenAt(s, far))
		assert.Equal(t, s.unit, start)
		g.Click(input.MouseButtonLeft, screenAt(s, near))
		assert.Equal(t, s.unit, near)
	})
	t.Run("moves the unit to the cell the button went down on, though the cursor left it in the frame of the press", func(t *testing.T) {
		g, s := started(t)
		clicked, left := grid.Index{X: 3, Y: 3}, grid.Index{X: 4, Y: 3}

		hover(g, s, clicked)
		g.Input.Cursor = screenAt(s, left)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(1)
		assert.Equal(t, s.unit, clicked)
	})
}

// started returns the game of the setup, its first frame run, and the scene it started with.
func started(t *testing.T) (*enginetest.Game, *scene) {
	var started *scene
	g := enginetest.Start(t, config, func(services engine.Services) (engine.Scene, error) {
		s, err := setup(services)
		started = s.(*scene)

		return s, err
	})
	g.Step(1)

	return g, started
}

// hover moves the cursor to the center of the cell of the index for a frame.
func hover(g *enginetest.Game, s *scene, index grid.Index) {
	g.Input.Cursor = screenAt(s, index)
	g.Step(1)
}

// screenAt returns the point of the screen at the center of the cell of the index.
func screenAt(s *scene, index grid.Index) geom.Point[float64] {
	return s.camera.Current().ScreenAt(config.WindowSize(), s.land.Cell(index).Center())
}

// routeCost returns what the steps of the route of the last tick cost, its start free.
func routeCost(s *scene) float64 {
	route := s.route
	cost := 0.0
	for i := 1; i < len(route); i++ {
		cost += s.stepCost(s.land.Cell(route[i-1]), s.land.Cell(route[i]))
	}

	return cost
}
