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

	for _, stroke := range [][2]geom.Point[float64]{
		{geom.Pt(60.0, 80.0), geom.Pt(260.0, 280.0)},
		{geom.Pt(260.0, 80.0), geom.Pt(60.0, 280.0)},
		{geom.Pt(60.0, 180.0), geom.Pt(260.0, 180.0)},
		{geom.Pt(160.0, 80.0), geom.Pt(160.0, 280.0)},
	} {
		g.Drag(input.MouseButtonLeft, stroke[0], stroke[1])
	}
	g.Step(30)
	demo.Write(t, "screenshot.png", demo.ScreenshotFromGame(g))
}
