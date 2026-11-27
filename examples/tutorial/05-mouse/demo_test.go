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

	g.Click(input.MouseButtonLeft, geom.Pt(180.0, 140.0))
	g.Click(input.MouseButtonLeft, geom.Pt(260.0, 200.0))
	g.Scroll(4, geom.Pt(420.0, 220.0))
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
