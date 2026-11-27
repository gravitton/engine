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
	a := demo.NewAnimation(g)

	g.Input.Cursor = screenAt(geom.Pt(-300.0, 140.0))
	a.Glide(screenAt(geom.Pt(0.0, -60.0)), 60)
	a.Press(input.KeySpace)
	a.Glide(screenAt(geom.Pt(300.0, 100.0)), 60)
	a.Press(input.KeySpace)
	a.Glide(screenAt(geom.Pt(240.0, -20.0)), 30)
	a.Drag(input.MouseButtonLeft, screenAt(geom.Pt(235.0, -130.0)), 40)
	a.Drag(input.MouseButtonLeft, screenAt(geom.Pt(40.0, -150.0)), 50)
	a.Drag(input.MouseButtonLeft, screenAt(geom.Pt(240.0, -20.0)), 40)
	a.Glide(screenAt(geom.Pt(-120.0, -200.0)), 40)
	a.Press(input.KeySpace)
	a.Step(40)
	demo.Write(t, "animation.gif", a)
}
