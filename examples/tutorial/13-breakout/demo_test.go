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

	g.Press(input.KeySpace)
	g.Step(30)
	g.Press(input.KeySpace)
	g.Step(90)
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
