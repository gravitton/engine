package main

import (
	"slices"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/grid"
)

func TestSeeded(t *testing.T) {
	t.Run("opens on a board waiting for an arrow", func(t *testing.T) {
		g, s := start(t, seed, nil)

		g.Step(1)
		assert.Equal(t, texts(g, s.heading), []string{"SNAKE"})
		assert.Equal(t, texts(g, s.font), []string{"SCORE 0", "ARROWS TO START"})
	})
	t.Run("puts the apple on the same cell in every game of one seed, and on another of another", func(t *testing.T) {
		assert.Equal(t, firstApples(t, seed), firstApples(t, seed))
		assert.NotEqual(t, firstApples(t, seed), firstApples(t, seed+1))
	})
}

// firstApples returns the cells with an apple on the first board of a game of the seed.
func firstApples(t *testing.T, seed uint64) grid.Region {
	_, s := start(t, seed, nil)

	return applesOf(s)
}

// start returns the game of its board after its first tick, its random source seeded with the
// seed, and the scene, arranged then by arrange where it is not nil.
func start(t *testing.T, seed uint64, arrange func(s *scene)) (*enginetest.Game, *scene) {
	t.Helper()

	seeded := config
	seeded.Seed = seed
	var s *scene
	g := enginetest.Start(t, seeded, func(services engine.Services) (engine.Scene, error) {
		first, err := setup(services)
		if err != nil {
			return nil, err
		}
		s = first.(*scene)

		return s, nil
	})
	g.Step(1)
	if arrange != nil {
		arrange(s)
	}

	return g, s
}

// applesOf returns the cells of the board with an apple on them.
func applesOf(s *scene) grid.Region {
	return s.board.Select(func(cell grid.Cell[tile]) bool {
		return *cell.Value() == tileApple
	})
}

// texts returns the texts the last frame drew in the font.
func texts(g *enginetest.Game, font text.Font) []string {
	return slices.Collect(font.Texts(g.Annotations(), g.Commands()))
}
