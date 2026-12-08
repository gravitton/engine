package main

import (
	"testing"

	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/examples/internal/demo"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const chasedApples = 5

func TestDemo(t *testing.T) {
	demo.Skip(t)
	g := enginetest.Start(t, config, setup)
	screencast := demo.NewScreencast(g)

	g.Step(40)
	for range chasedApples {
		chase(g)
	}
	g.Hold(input.KeyArrowUp, 4*stepTicks)
	g.Step(80)
	demo.Write(t, "screencast.gif", screencast)
}

// chase steers the snake toward the apple, an arrow a step, until it eats it.
func chase(g *enginetest.Game) {
	for apple := applePosition(g); applePosition(g) == apple; {
		g.Press(arrowToward(apple.Subtract(headPosition(g))))
		g.Step(stepTicks - 2)
	}
}

// arrowToward returns the arrow along the axis the offset is longer on, the way it points.
func arrowToward(offset geom.Vector[float32]) input.Key {
	length := offset.Abs()
	if length.Y > length.X {
		if offset.Y < 0 {
			return input.KeyArrowUp
		}

		return input.KeyArrowDown
	}

	if offset.X < 0 {
		return input.KeyArrowLeft
	}

	return input.KeyArrowRight
}

// applePosition returns the point of the screen the apple is drawn at.
func applePosition(g *enginetest.Game) geom.Point[float32] {
	return enginetest.Center(g.CommandsOfOrder(orderApple)[0])
}

// headPosition returns the point of the screen the head of the snake is drawn at.
func headPosition(g *enginetest.Game) geom.Point[float32] {
	return enginetest.Center(g.CommandsOfOrder(orderSnake)[0])
}
