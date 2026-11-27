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

	g.Click(input.MouseButtonLeft, geom.Pt(160.0, 100.0))
	g.Click(input.MouseButtonLeft, geom.Pt(450.0, 250.0))
	g.Click(input.MouseButtonLeft, geom.Pt(300.0, 180.0))
	g.Step(10)
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
