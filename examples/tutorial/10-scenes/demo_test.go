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

	g.Step(40)
	g.Press(input.KeyEnter)
	g.Step(80)
	g.Press(input.KeyEscape)
	g.Step(50)
	g.Press(input.KeyEscape)
	g.Step(40)
	g.Hold(input.KeyTab, 90)
	g.Step(40)
	demo.Write(t, "screencast.gif", screencast)
}
