package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/audio"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
	"github.com/gravitton/geometry/geomtest"
)

func TestScene(t *testing.T) {
	t.Run("starts the tune looping quietly with the first frame", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Step(1)
		assert.Equal(t, g.Plays(), []audio.Play{{Clip: 1, Playback: audio.Playback{Volume: musicVolume, Loop: true, Bus: musicBus}}})
	})
	t.Run("stops the tune with M and starts it again from its start with M", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(1)

		g.Press(input.KeyM)
		g.Step(1)
		assert.Empty(t, g.Plays())
		g.Input.Keys = input.SetOf(input.KeyM)
		g.Step(1)
		assert.Equal(t, g.Plays(), []audio.Play{{Clip: 1, Playback: audio.Playback{Volume: musicVolume, Loop: true, Bus: musicBus}}})
	})
	t.Run("plays nothing more without a click", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(1)

		g.Step(10)
		assert.Empty(t, g.Plays())
	})
	t.Run("knocks once a click, panned to its side and quieter the lower it is", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(1)

		assert.Equal(t, click(g, geom.Pt(160.0, 0.0)), []audio.Play{{Clip: 2, Playback: audio.Playback{Pan: -0.5}}})
		assert.Equal(t, click(g, geom.Pt(480.0, 270.0)), []audio.Play{{Clip: 2, Playback: audio.Playback{Volume: -18, Pan: 0.5}}})
	})
	t.Run("leaves a mark where each click was", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Click(input.MouseButtonLeft, geom.Pt(160.0, 90.0))
		g.Click(input.MouseButtonLeft, geom.Pt(480.0, 270.0))

		commands := g.CommandsOfOrder(0)
		assert.Length(t, commands, 2)
		geomtest.AssertPoint(t, enginetest.Center(commands[0]), geom.Pt[float32](160, 90))
		geomtest.AssertPoint(t, enginetest.Center(commands[1]), geom.Pt[float32](480, 270))
	})
	t.Run("starts the bar of the volume at half its length", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Step(1)
		assert.EqualDelta(t, bar(g), float32(barLength/2), 1e-4)
	})
	t.Run("lengthens the bar a step a press of the arrow up and shortens it with the arrow down", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Press(input.KeyArrowUp)
		assert.EqualDelta(t, bar(g), float32(barLength*9/16), 1e-4)
		g.Press(input.KeyArrowDown)
		g.Press(input.KeyArrowDown)
		assert.EqualDelta(t, bar(g), float32(barLength*7/16), 1e-4)
	})
	t.Run("stops the bar at its full length and at none", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		for range 9 {
			g.Press(input.KeyArrowUp)
		}
		assert.EqualDelta(t, bar(g), float32(barLength), 1e-4)
		for range 17 {
			g.Press(input.KeyArrowDown)
		}
		assert.EqualDelta(t, bar(g), 0, 1e-4)
	})
}

// bar returns the length of the bar of the volume in the last frame.
func bar(g *enginetest.Game) float32 {
	return g.CommandsOfOrder(1)[0].Transform.Scaling().X
}

// click clicks the left button at the point and returns the clips the frame of the press played.
func click(g *enginetest.Game, point geom.Point[float64]) []audio.Play {
	g.Input.Cursor = point
	g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
	g.Step(1)
	plays := g.Plays()
	g.Input.MouseButtons = input.Set[input.MouseButton]{}
	g.Step(1)

	return plays
}
