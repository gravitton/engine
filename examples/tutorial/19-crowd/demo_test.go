package main

import (
	"testing"

	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/examples/internal/demo"
	"github.com/gravitton/engine/input"
)

func TestDemo(t *testing.T) {
	demo.Skip(t)
	g := enginetest.Start(t, config, setup)
	screencast := demo.NewScreencastEvery(g, 4)

	g.Step(20)
	g.Press(input.KeySpace)
	g.Step(70)
	g.Press(input.KeyH)
	g.Step(70)
	demo.Write(t, "screencast.gif", screencast)
}
