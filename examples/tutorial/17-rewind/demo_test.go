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

	g.Hold(input.KeyArrowRight, 60)
	g.Step(200)
	g.Input.Keys = g.Input.Keys.Add(input.KeyR)
	g.Step(60)
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
