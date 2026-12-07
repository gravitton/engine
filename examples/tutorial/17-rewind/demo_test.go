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

	toppled(g, 300, 320, 340, 360, 380, 400, 420, 440, 460, 480, 500, 520, 540, 560, 580)
	g.Step(120)
	g.Input.Keys = g.Input.Keys.Add(input.KeyR)
	g.Step(95)
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
