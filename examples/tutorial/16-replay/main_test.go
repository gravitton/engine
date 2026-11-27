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

func TestReplay(t *testing.T) {
	t.Run("scatters the same drifters from one seed, and others from another", func(t *testing.T) {
		assert.Equal(t, scattered(t, seed), scattered(t, seed))
		assert.NotEqual(t, scattered(t, seed+1), scattered(t, seed))
	})
	t.Run("steers the player by the arrows and by WASD, as fast across as along", func(t *testing.T) {
		for _, keys := range [][2]input.Key{{input.KeyArrowRight, input.KeyArrowDown}, {input.KeyD, input.KeyS}} {
			g := enginetest.Start(t, config, setup)
			g.Step(1)
			before := player(g)

			g.Input.Keys = input.SetOf(keys[:]...)
			g.Step(11)
			geomtest.AssertVector(t, player(g).Subtract(before), geom.DirectionDownRight.Vector[float32](10*steerSpeed))
		}
	})
	t.Run("plays back a run as it was drawn, whatever is held", func(t *testing.T) {
		recording := config
		recording.RecordTo = &engine.Replay{}
		g := enginetest.Start(t, recording, setup)
		recorded := steered(g, 90, input.KeyArrowRight, input.KeyArrowUp)

		playing := config
		playing.PlayFrom = recording.RecordTo
		g = enginetest.Start(t, playing, setup)
		assert.Equal(t, steered(g, 90, input.KeyArrowLeft), recorded)
		g.Step(1)
		assert.True(t, g.IsEnded())
	})
	t.Run("plays back a run read from the bytes it was written to", func(t *testing.T) {
		recording := config
		recording.RecordTo = &engine.Replay{}
		g := enginetest.Start(t, recording, setup)
		recorded := steered(g, 60, input.KeyArrowDown)
		data, err := recording.RecordTo.MarshalBinary()
		assert.NoError(t, err)

		playing := config
		playing.PlayFrom = &engine.Replay{}
		assert.NoError(t, playing.PlayFrom.UnmarshalBinary(data))
		g = enginetest.Start(t, playing, setup)
		assert.Equal(t, steered(g, 60), recorded)
	})
	t.Run("ends a replay holding every value it recorded", func(t *testing.T) {
		enginetest.CheckReplay(t, config, setup, func(g *enginetest.Game) {
			steered(g, 40, input.KeyArrowLeft)
			steered(g, 40, input.KeyArrowDown, input.KeyD)
		})
	})
}

// scattered returns where the drifters of a game of the seed are first drawn.
func scattered(t *testing.T, seed uint64) []geom.Point[float32] {
	seeded := config
	seeded.Seed = seed
	g := enginetest.Start(t, seeded, setup)
	g.Step(1)

	return centers(g.CommandsOfOrder(orderDrifter))
}

// centers returns the points the sprites are drawn centered on.
func centers(commands []draw.Command) []geom.Point[float32] {
	points := make([]geom.Point[float32], len(commands))
	for i, command := range commands {
		points[i] = enginetest.Center(command)
	}

	return points
}

// steered holds the keys for the frames, and returns where every box was drawn in each.
func steered(g *enginetest.Game, frames int, keys ...input.Key) [][]geom.Point[float32] {
	g.Input.Keys = input.SetOf(keys...)
	drawn := make([][]geom.Point[float32], frames)
	for i := range drawn {
		g.Step(1)
		drawn[i] = append(centers(g.CommandsOfOrder(orderDrifter)), player(g))
	}
	g.Input.Keys = input.Set[input.Key]{}

	return drawn
}

// player returns where the player was drawn in the last frame.
func player(g *enginetest.Game) geom.Point[float32] {
	return enginetest.Center(g.CommandsOfOrder(orderPlayer)[0])
}
