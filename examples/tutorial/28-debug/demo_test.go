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
	g := enginetest.Start(t, config, newTools(&engine.Replay{}).setup)
	screencast := demo.NewScreencastEvery(g, 3)

	g.Step(40)
	g.Input.Keys = input.SetOf(input.KeyBackquote)
	g.Input.Text = input.Text{}
	g.Step(1)
	g.Input.Keys, g.Input.Text = input.Set[input.Key]{}, input.Text{}
	for _, letter := range "spawn 25" {
		g.Input.Text = input.Text{}.Add(letter)
		g.Step(1)
		g.Input.Text = input.Text{}
		g.Step(2)
	}
	g.Press(input.KeyEnter)
	g.Step(30)
	g.Press(input.KeyBackquote)
	g.Press(input.KeyF3)
	g.Step(60)
	g.Press(input.KeyF5)
	g.Step(90)
	g.Press(input.KeyF5)
	g.Step(20)
	demo.Write(t, "screencast.gif", screencast)
}
