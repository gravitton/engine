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

	g.Hold(input.KeyArrowRight, 40)
	g.Press(input.KeySpace)
	g.Step(8)
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
