package main

import (
	"testing"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/examples/internal/demo"
)

const crossingTicks = 175

func TestDemo(t *testing.T) {
	demo.Skip(t)
	g := enginetest.Start(t, engine.Config{}, setup)
	screencast := demo.NewScreencast(g)

	g.Step(2 * crossingTicks)
	demo.Write(t, "screencast.gif", screencast)
}
