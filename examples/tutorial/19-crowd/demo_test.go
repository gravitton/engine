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

	g.Step(60)
	g.Press(input.KeySpace)
	g.Step(6)
	g.Press(input.KeyH)
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
