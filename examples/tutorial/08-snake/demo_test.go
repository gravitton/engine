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

	g.Press(input.KeyArrowRight)
	g.Step(40)
	g.Press(input.KeyArrowDown)
	g.Step(20)
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
