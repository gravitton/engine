package main

import (
	"testing"

	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/examples/internal/demo"
	"github.com/gravitton/engine/input"
)

func TestDemo(t *testing.T) {
	demo.Skip(t)
	g := enginetest.Start(t, config, setupIn(t))

	g.Press(input.KeySpace)
	g.Step(2*fadeTicks + 2)
	g.Scroll(-3, g.Input.Cursor)
	g.Hold(input.KeyArrowRight, 19)
	g.Input.Keys = input.SetOf(input.KeySpace, input.KeyArrowUp)
	g.Step(70)
	g.Input.Keys = input.SetOf(input.KeySpace, input.KeyTab)
	g.Step(64)
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
