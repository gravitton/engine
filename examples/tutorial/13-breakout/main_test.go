package main

import (
	"slices"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

func TestSetup(t *testing.T) {
	t.Run("opens on the title", func(t *testing.T) {
		g := enginetest.Start(t, config, setup)
		g.Step(1)
		title := g.Commands()

		g.Press(input.KeySpace)
		assert.NotEqual(t, g.Commands(), title)
	})
	t.Run("launches on the same lean in every game of one seed, and on another of another", func(t *testing.T) {
		assert.Equal(t, launch(t, seed), launch(t, seed))
		assert.NotEqual(t, launch(t, seed), launch(t, seed+1))
	})
}

// launch returns the velocity of the first launch of a game of the seed.
func launch(t *testing.T, seed uint64) geom.Vector[float64] {
	var p *play
	g, _ := start(t, seed, func(shared *game) engine.Scene {
		p = newPlay(shared)

		return p
	})
	g.Press(input.KeySpace)

	return p.velocity
}

// start returns the game started on the scene, made of the game every scene shares, its random
// source seeded with the seed, and that shared game.
func start(t *testing.T, seed uint64, scene func(shared *game) engine.Scene) (*enginetest.Game, *game) {
	t.Helper()

	seeded := config
	seeded.Seed = seed
	var shared *game
	g := enginetest.Start(t, seeded, func(services engine.Services) (engine.Scene, error) {
		loaded, err := load(services)
		if err != nil {
			return nil, err
		}
		shared = loaded

		return scene(loaded), nil
	})

	return g, shared
}

// texts returns the texts the last frame drew in the font.
func texts(g *enginetest.Game, font text.Font) []string {
	return slices.Collect(font.Texts(g.Annotations(), g.Commands()))
}
