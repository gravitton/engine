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

	g.Step(60)
	g.Hold(input.KeyArrowRight, 90)
	g.Step(30)
	g.Press(input.KeySpace)
	g.Step(60)
	g.Hold(input.KeyArrowLeft, 90)
	g.Step(30)
	demo.Write(t, "screencast.gif", screencast)
}
