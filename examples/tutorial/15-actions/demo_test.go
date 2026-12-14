package main

import (
	"testing"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/examples/internal/demo"
	"github.com/gravitton/engine/input"
)

func TestDemo(t *testing.T) {
	demo.Skip(t)
	g := enginetest.Start(t, engine.Config{}, setup)
	screencast := demo.NewScreencast(g)

	g.Step(20)
	g.Input.Keys = input.SetOf(input.KeyArrowRight)
	g.Step(20)
	g.Press(input.KeySpace)
	g.Step(44)
	g.Press(input.KeyW)
	g.Step(30)
	g.Input.Keys = input.Set[input.Key]{}
	g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
	g.Step(30)
	g.Press(input.KeyArrowUp)
	g.Step(60)
	g.Input.MouseButtons = input.Set[input.MouseButton]{}
	g.Step(20)
	g.Press(input.KeyEscape)
	g.Step(50)
	g.Press(input.KeySpace)
	g.Step(20)
	demo.Write(t, "screencast.gif", screencast)
}
