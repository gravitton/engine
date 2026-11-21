package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestActions(t *testing.T) {
	t.Run("stands the box in the middle of the floor", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Step(1)
		assert.Equal(t, box(g), geom.Pt[float32](320, 360-floorHeight-side/2))
	})
	t.Run("moves the box by the arrows, A and D and the mouse buttons alike", func(t *testing.T) {
		cases := []struct {
			name  string
			hold  func(g *enginetest.Game)
			moved float32
		}{
			{"the right arrow", holdKey(input.KeyArrowRight), runSpeed},
			{"D", holdKey(input.KeyD), runSpeed},
			{"the right mouse button", holdButton(input.MouseButtonRight), runSpeed},
			{"the left arrow", holdKey(input.KeyArrowLeft), -runSpeed},
			{"A", holdKey(input.KeyA), -runSpeed},
			{"the left mouse button", holdButton(input.MouseButtonLeft), -runSpeed},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				g := enginetest.Start(t, engine.Config{}, setup)
				g.Step(1)
				before := box(g).X

				c.hold(g)
				g.Step(11)
				assert.Equal(t, box(g).X-before, 10*c.moved)
			})
		}
	})
	t.Run("keeps the box still while left and right are both held", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Input.Keys = input.SetOf(input.KeyA, input.KeyArrowRight)

		g.Step(10)
		assert.Equal(t, box(g).X, 320)
	})
	t.Run("keeps the box on the screen", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Hold(input.KeyArrowRight, 100)
		assert.Equal(t, box(g).X, 640-side/2)
	})
	t.Run("jumps on Space, W and the up arrow", func(t *testing.T) {
		for _, key := range []input.Key{input.KeySpace, input.KeyW, input.KeyArrowUp} {
			g := enginetest.Start(t, engine.Config{}, setup)

			g.Press(key)
			g.Step(10)
			assert.Greater(t, height(g), 0, key.String()+": ")
		}
	})
	t.Run("jumps as it lands for a jump pressed a few ticks before", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Press(input.KeySpace)
		g.Step(41)

		g.Press(input.KeySpace)
		g.Step(12)
		assert.Greater(t, height(g), 0)
	})
	t.Run("lands for a jump pressed long before", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Press(input.KeySpace)
		g.Step(20)

		g.Press(input.KeySpace)
		g.Step(33)
		assert.Equal(t, height(g), 0)
	})
	t.Run("opens the menu on Escape over the play, which goes on beneath it", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Press(input.KeyEscape)
		before := box(g).X

		g.Hold(input.KeyArrowRight, 10)
		assert.Length(t, g.CommandsOfOrder(orderShade), 1)
		assert.Equal(t, box(g).X-before, 10*runSpeed)
	})
	t.Run("closes the menu on Escape rather than opening another", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Press(input.KeyEscape)

		g.Press(input.KeyEscape)
		g.Step(1)
		assert.Length(t, g.CommandsOfOrder(orderShade), 0)
	})
	t.Run("keeps the menu open while the Escape that opened it is held", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Hold(input.KeyEscape, 30)
		assert.Length(t, g.CommandsOfOrder(orderShade), 1)
	})
	t.Run("puts the box back at the start on Space in the menu rather than jumping", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Hold(input.KeyArrowRight, 10)
		g.Press(input.KeyEscape)

		g.Press(input.KeySpace)
		g.Step(10)
		assert.Length(t, g.CommandsOfOrder(orderShade), 0)
		assert.Equal(t, box(g), geom.Pt[float32](320, 360-floorHeight-side/2))
	})
}

// holdKey returns what holds the key from the next frame on.
func holdKey(key input.Key) func(g *enginetest.Game) {
	return func(g *enginetest.Game) {
		g.Input.Keys = input.SetOf(key)
	}
}

// holdButton returns what holds the mouse button from the next frame on.
func holdButton(button input.MouseButton) func(g *enginetest.Game) {
	return func(g *enginetest.Game) {
		g.Input.MouseButtons = input.SetOf(button)
	}
}

// box returns where the box is drawn.
func box(g *enginetest.Game) geom.Point[float32] {
	return enginetest.Center(g.CommandsOfOrder(orderBox)[0])
}

// height returns how far the box is drawn above the floor.
func height(g *enginetest.Game) float32 {
	return 360 - floorHeight - side/2 - box(g).Y
}
