package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestScenes(t *testing.T) {
	t.Run("keeps the title until Enter is pressed", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(60)
		title := g.Commands()

		begin(g)
		assert.NotEqual(t, g.Commands(), title)
	})
	t.Run("fades out of the title and into the play", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Press(input.KeyEnter)

		g.Step(fadeTicks - 1)
		assert.Length(t, g.Commands(), 2)
		assert.Equal(t, g.Commands()[1].Style.Tint, black)
		g.Step(fadeTicks)
		assert.Length(t, g.Commands(), 1)
	})
	t.Run("moves the box of the play by its speed a tick, wrapping round", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		begin(g)
		before := x(g)

		g.Step(1)
		assert.Equal(t, x(g)-before, speed)
		g.Step(170)
		assert.Greater(t, x(g), 600)
		g.Step(10)
		assert.Less(t, x(g), 0)
	})
	t.Run("freezes the play under the pause", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		begin(g)
		g.Press(input.KeyEscape)
		before := x(g)

		g.Step(10)
		assert.Length(t, g.Commands(), 2)
		assert.Equal(t, x(g), before)
	})
	t.Run("lets the play move on once the pause is popped", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		begin(g)
		g.Press(input.KeyEscape)
		before := x(g)

		g.Press(input.KeyEscape)
		g.Step(1)
		assert.Length(t, g.Commands(), 1)
		assert.Greater(t, x(g), before)
	})
	t.Run("shows the minimap while Tab is held, the play moving on beneath it", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		begin(g)
		g.Input.Keys = input.SetOf(input.KeyTab)
		g.Step(1)
		before := x(g)

		g.Step(10)
		assert.Length(t, g.Commands(), 3)
		assert.Equal(t, x(g)-before, 10*speed)
	})
	t.Run("draws the box on the minimap where it is on the screen", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		begin(g)
		g.Input.Keys = input.SetOf(input.KeyTab)

		g.Step(30)
		box, frame, mapped := enginetest.Center(g.Commands()[0]), enginetest.Center(g.Commands()[1]), enginetest.Center(g.Commands()[2])
		fromMiddle := box.Subtract(geom.Pt[float32](320, 180))
		assert.Equal(t, mapped, frame.Add(fromMiddle.Multiply(minimapZoom)))
	})
	t.Run("hides the minimap once Tab is let go", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		begin(g)

		g.Hold(input.KeyTab, 10)
		assert.Length(t, g.Commands(), 1)
	})
	t.Run("freezes the play and the minimap under the pause", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		begin(g)
		g.Input.Keys = input.SetOf(input.KeyTab)
		g.Step(1)
		g.Input.Keys = input.SetOf(input.KeyTab, input.KeyEscape)
		g.Step(1)
		before := x(g)

		g.Step(10)
		assert.Length(t, g.Commands(), 4)
		assert.Equal(t, x(g), before)
	})
}

// begin starts the play from the title, runs the fade into it, which ticks first in the frame
// Enter is let go in, and the first tick of the play.
func begin(g *enginetest.Game) {
	g.Press(input.KeyEnter)
	g.Step(2 * fadeTicks)
}

func x(g *enginetest.Game) float32 {
	return enginetest.Center(g.Commands()[0]).X
}
