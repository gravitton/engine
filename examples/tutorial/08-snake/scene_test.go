package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/grid"
)

func TestScene(t *testing.T) {
	middle := []grid.Index{geom.Pt(6, 3), geom.Pt(5, 3), geom.Pt(4, 3)}
	corner := geom.Pt(0, 0)

	t.Run("waits for an arrow", func(t *testing.T) {
		g, s := start(t, seed, nil)

		g.Step(3 * stepTicks)
		assert.Equal(t, cells(s), middle)
	})
	t.Run("jumps a cell on the first arrow, then a cell every few ticks", func(t *testing.T) {
		g, s := start(t, seed, func(s *scene) {
			lay(s, geom.DirectionRight, corner, middle...)
		})

		g.Press(input.KeyArrowUp)
		assert.Equal(t, cells(s), []grid.Index{geom.Pt(6, 2), geom.Pt(6, 3), geom.Pt(5, 3)})
		g.Step(stepTicks - 2)
		assert.Equal(t, s.body.At(0), geom.Pt(6, 2))
		g.Step(1)
		assert.Equal(t, s.body.At(0), geom.Pt(6, 1))
	})
	t.Run("ignores an arrow back into itself", func(t *testing.T) {
		g, s := start(t, seed, nil)

		g.Press(input.KeyArrowLeft)
		g.Step(stepTicks)
		assert.Equal(t, cells(s), middle)
		assert.Equal(t, texts(g, s.heading), []string{"SNAKE"})
	})
	t.Run("never doubles back on two arrows within a step", func(t *testing.T) {
		g, s := start(t, seed, func(s *scene) {
			lay(s, geom.DirectionRight, corner, middle...)
		})

		g.Press(input.KeyArrowRight)
		g.Press(input.KeyArrowUp)
		g.Press(input.KeyArrowLeft)
		g.Step(stepTicks)
		assert.Equal(t, cells(s)[:2], []grid.Index{geom.Pt(7, 2), geom.Pt(7, 3)})
	})
	t.Run("grows by the apple it eats, counts it and puts another on a free cell", func(t *testing.T) {
		g, s := start(t, seed, func(s *scene) {
			lay(s, geom.DirectionRight, geom.Pt(7, 3), middle...)
		})

		g.Press(input.KeyArrowRight)
		assert.Equal(t, cells(s), []grid.Index{geom.Pt(7, 3), geom.Pt(6, 3), geom.Pt(5, 3), geom.Pt(4, 3)})
		assert.Contains(t, texts(g, s.font), "SCORE 1")
		apples := applesOf(s)
		assert.Equal(t, apples.Len(), 1)
		assert.NotContains(t, cells(s), apples.At(0))
	})
	t.Run("crashes into a wall and stands frozen", func(t *testing.T) {
		edge := []grid.Index{geom.Pt(11, 3), geom.Pt(10, 3), geom.Pt(9, 3)}
		g, s := start(t, seed, func(s *scene) {
			lay(s, geom.DirectionRight, corner, edge...)
		})

		g.Press(input.KeyArrowRight)
		g.Step(3 * stepTicks)
		assert.Equal(t, cells(s), edge)
		assert.Equal(t, texts(g, s.heading), []string{"GAME OVER"})
		assert.Contains(t, texts(g, s.font), "SPACE TO PLAY AGAIN - SCORE 0")
	})
	t.Run("crashes into itself", func(t *testing.T) {
		coil := []grid.Index{geom.Pt(5, 5), geom.Pt(6, 5), geom.Pt(6, 6), geom.Pt(5, 6), geom.Pt(4, 6)}
		g, s := start(t, seed, func(s *scene) {
			lay(s, geom.DirectionLeft, corner, coil...)
		})

		g.Press(input.KeyArrowDown)
		assert.Equal(t, cells(s), coil)
		assert.Equal(t, texts(g, s.heading), []string{"GAME OVER"})
	})
	t.Run("follows its tail into the cell it leaves", func(t *testing.T) {
		g, s := start(t, seed, func(s *scene) {
			lay(s, geom.DirectionLeft, corner, geom.Pt(5, 5), geom.Pt(6, 5), geom.Pt(6, 6), geom.Pt(5, 6))
		})

		g.Press(input.KeyArrowDown)
		assert.Equal(t, cells(s), []grid.Index{geom.Pt(5, 6), geom.Pt(5, 5), geom.Pt(6, 5), geom.Pt(6, 6)})
		assert.Empty(t, texts(g, s.heading))
	})
	t.Run("starts another game on Space once it is over", func(t *testing.T) {
		g, s := start(t, seed, func(s *scene) {
			lay(s, geom.DirectionRight, geom.Pt(10, 3), geom.Pt(9, 3), geom.Pt(8, 3))
		})
		g.Press(input.KeyArrowRight)
		g.Step(2 * stepTicks)

		g.Press(input.KeySpace)
		assert.Equal(t, cells(s), middle)
		assert.Equal(t, texts(g, s.font), []string{"SCORE 0", "ARROWS TO START"})
	})
	t.Run("ends once the board is full", func(t *testing.T) {
		g, s := start(t, seed, func(s *scene) {
			lay(s, geom.DirectionRight, geom.Pt(7, 3), middle...)
			for cell := range s.board.All() {
				if *cell.Value() == tileEmpty {
					cell.Set(tileSnake)
				}
			}
		})

		g.Press(input.KeyArrowRight)
		assert.Equal(t, texts(g, s.heading), []string{"BOARD FULL"})
	})
}

// lay clears the board and lays the snake on it, its head first and facing the direction, and the
// apple on its cell, in place of the one the scene entered with.
func lay(s *scene, facing geom.Direction, apple grid.Index, body ...grid.Index) {
	s.board.Fill(tileEmpty)
	s.body.Clear()
	for _, index := range body {
		s.body.PushBack(index)
		s.board.Cell(index).Set(tileSnake)
	}
	s.board.Cell(apple).Set(tileApple)
	s.facing, s.turn = facing, facing
}

// cells returns the cells of the snake, its head first.
func cells(s *scene) []grid.Index {
	cells := make([]grid.Index, 0, s.body.Len())
	for _, index := range s.body.All() {
		cells = append(cells, index)
	}

	return cells
}
