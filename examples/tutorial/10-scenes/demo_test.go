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

	g.Press(input.KeyEnter)
	g.Step(120)
	g.Input.Keys = g.Input.Keys.Add(input.KeyTab)
	g.Step(5)
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
