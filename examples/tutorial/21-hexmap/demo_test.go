package main

import (
	"testing"

	"github.com/gravitton/engine/examples/internal/demo"
	"github.com/gravitton/grid"
)

func TestDemo(t *testing.T) {
	demo.Skip(t)
	g, s := started(t)

	g.Input.Cursor = screenAt(s, grid.Index{X: 10, Y: 2})
	g.Step(1)
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
