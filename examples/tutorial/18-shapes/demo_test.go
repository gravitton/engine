package main

import (
	"testing"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/examples/internal/demo"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestDemo(t *testing.T) {
	demo.Skip(t)
	g := enginetest.Start(t, engine.Config{}, setup)

	g.Click(input.MouseButtonLeft, geom.Pt(140.0, 250.0))
	g.Click(input.MouseButtonLeft, geom.Pt(300.0, 310.0))
	g.Click(input.MouseButtonLeft, geom.Pt(450.0, 250.0))
	g.Input.Cursor = geom.Pt(560.0, 320.0)
	g.Press(input.KeyJ)
	g.Press(input.KeyJ)
	g.Press(input.KeyC)
	g.Press(input.KeyC)
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
