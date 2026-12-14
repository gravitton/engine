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

	g.Step(60)
	g.Click(input.MouseButtonLeft, geom.Pt(200.0, 120.0))
	g.Step(60)
	g.Click(input.MouseButtonLeft, geom.Pt(440.0, 240.0))
	g.Step(60)
	g.Click(input.MouseButtonLeft, geom.Pt(320.0, 300.0))
	g.Step(180)
	demo.Write(t, "screencast.gif", screencast)
}
