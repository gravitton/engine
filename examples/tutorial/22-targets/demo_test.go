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
	screencast := demo.NewScreencast(g)

	g.Step(20)
	for _, stroke := range [][2]geom.Point[float64]{
		{geom.Pt(60.0, 80.0), geom.Pt(260.0, 280.0)},
		{geom.Pt(260.0, 80.0), geom.Pt(60.0, 280.0)},
		{geom.Pt(60.0, 180.0), geom.Pt(260.0, 180.0)},
		{geom.Pt(160.0, 80.0), geom.Pt(160.0, 280.0)},
	} {
		screencast.Glide(stroke[0], 10)
		screencast.Drag(input.MouseButtonLeft, stroke[1], 30)
	}
	g.Step(60)
	demo.Write(t, "screencast.gif", screencast)
}
