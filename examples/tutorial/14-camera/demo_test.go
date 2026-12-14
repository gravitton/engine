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
	g.Click(input.MouseButtonLeft, geom.Pt(400.0, 200.0))
	g.Step(10)
	for range 3 {
		g.Scroll(1, g.Input.Cursor)
		g.Step(8)
	}
	g.Hold(input.KeyE, 45)
	screencast.Drag(input.MouseButtonRight, geom.Pt(240.0, 280.0), 40)
	g.Step(10)
	for range 4 {
		g.Scroll(-1, g.Input.Cursor)
		g.Step(8)
	}
	g.Hold(input.KeyQ, 45)
	g.Step(20)
	g.Press(input.KeyR)
	g.Step(10)
	demo.Write(t, "screencast.gif", screencast)
}
