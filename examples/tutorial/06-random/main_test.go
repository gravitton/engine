package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestScene(t *testing.T) {
	t.Run("scatters a field on the first tick", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{Seed: seed}, setup)

		g.Step(1)
		assert.Length(t, g.Commands(), count)
	})
	t.Run("centers every box on the screen", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{Seed: seed}, setup)
		screen := geom.BoxFromSize(geom.Sz[float32](640, 360))

		g.Step(1)
		for _, command := range g.Commands() {
			assert.True(t, screen.Contains(enginetest.Center(command)))
		}
	})
	t.Run("scatters another field where it is clicked", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{Seed: seed}, setup)
		g.Step(1)
		before := g.Commands()

		g.Click(input.MouseButtonLeft, geom.Pt(320.0, 180.0))
		assert.NotEqual(t, g.Commands(), before)
	})
	t.Run("scatters the same fields from one seed", func(t *testing.T) {
		first := scattered(t, seed)
		again := scattered(t, seed)

		assert.Equal(t, again.Commands(), first.Commands())
		first.Click(input.MouseButtonLeft, geom.Pt(320.0, 180.0))
		again.Click(input.MouseButtonLeft, geom.Pt(320.0, 180.0))
		assert.Equal(t, again.Commands(), first.Commands())
	})
	t.Run("scatters another field from another seed", func(t *testing.T) {
		assert.NotEqual(t, scattered(t, seed+1).Commands(), scattered(t, seed).Commands())
	})
}

func scattered(t *testing.T, seed uint64) *enginetest.Game {
	g := enginetest.Start(t, engine.Config{Seed: seed}, setup)
	g.Step(1)

	return g
}
