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
	g := enginetest.Start(t, engine.Config{Files: files()}, setup)

	g.Step(40)
	g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
	g.Step(1)
	g.Input.MouseButtons = input.Set[input.MouseButton]{}
	g.Step(7)
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
