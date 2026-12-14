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
	g.Step(2)
	screencast := demo.NewScreencast(g)
	press := func(key input.Key) {
		g.Press(key)
		g.Step(12)
	}

	g.Step(20)
	press(input.KeyArrowDown)
	press(input.KeyEnter)
	for _, r := range "Ada" {
		g.Type(string(r))
		g.Step(6)
	}
	press(input.KeyArrowDown)
	press(input.KeyArrowLeft)
	press(input.KeyArrowLeft)
	press(input.KeyArrowDown)
	press(input.KeySpace)
	press(input.KeySpace)
	press(input.KeyEscape)
	g.Step(20)
	press(input.KeyArrowDown)
	press(input.KeyArrowDown)
	press(input.KeyEnter)
	g.Step(20)
	press(input.KeyEnter)
	g.Step(20)
	demo.Write(t, "screencast.gif", screencast)
}
