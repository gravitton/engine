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

	g.Step(2 * maxFuse)
	screencast := demo.NewScreencast(g)
	g.Step(60)
	g.Press(input.KeySpace)
	g.Step(2 * maxFuse)
	demo.Write(t, "screencast.gif", screencast)
}
