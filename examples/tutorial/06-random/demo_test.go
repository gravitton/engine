package main

import (
	"testing"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/examples/internal/demo"
)

func TestDemo(t *testing.T) {
	demo.Skip(t)
	g := enginetest.Start(t, engine.Config{Seed: seed}, setup)

	g.Step(1)
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
