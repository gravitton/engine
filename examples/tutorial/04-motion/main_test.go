package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
)

func TestMotion(t *testing.T) {
	t.Run("moves the box by its speed a tick", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)
		g.Step(10)
		before := x(g)

		g.Step(1)
		assert.Equal(t, x(g)-before, speed)
	})
	t.Run("wraps the box round once it has left the screen", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, setup)

		g.Step((640+size)/speed + 1)
		assert.Less(t, x(g), 0)
	})
	reference := after(t, tick)
	for _, frame := range []time.Duration{tick / 2, 2 * tick, 3 * tick} {
		t.Run(fmt.Sprintf("draws the box in the same place after a second of frames of %v", frame), func(t *testing.T) {
			assert.Equal(t, after(t, frame), reference)
		})
	}
}

func after(t *testing.T, frame time.Duration) float32 {
	g := enginetest.Start(t, engine.Config{}, setup)
	g.Input.Elapsed = frame

	g.Step(int(time.Second / frame))

	return x(g)
}

const tick = time.Second / 60

func x(g *enginetest.Game) float32 {
	return enginetest.Center(g.Commands()[0]).X
}
