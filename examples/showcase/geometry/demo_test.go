package main

import (
	"testing"

	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/examples/internal/demo"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestDemo(t *testing.T) {
	demo.Skip(t)
	g := enginetest.Start(t, config, setup)
	screencast := demo.NewScreencast(g)

	g.Input.Cursor = screenAt(geom.Pt(-300.0, 140.0))
	screencast.Glide(screenAt(geom.Pt(0.0, -60.0)), 60)
	g.Press(input.KeySpace)
	screencast.Glide(screenAt(geom.Pt(300.0, 100.0)), 60)
	g.Press(input.KeySpace)
	screencast.Glide(screenAt(geom.Pt(240.0, -20.0)), 30)
	screencast.Drag(input.MouseButtonLeft, screenAt(geom.Pt(235.0, -130.0)), 40)
	screencast.Drag(input.MouseButtonLeft, screenAt(geom.Pt(40.0, -150.0)), 50)
	screencast.Drag(input.MouseButtonLeft, screenAt(geom.Pt(240.0, -20.0)), 40)
	screencast.Glide(screenAt(geom.Pt(-120.0, -200.0)), 40)
	g.Press(input.KeySpace)
	g.Step(40)
	demo.Write(t, "screencast.gif", screencast)
}
