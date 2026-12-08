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
	var s *scene
	g := enginetest.Start(t, config, func(services engine.Services) (engine.Scene, error) {
		first, err := setup(services)
		s, _ = first.(*scene)

		return first, err
	})
	screencast := demo.NewScreencast(g)

	g.Step(20)
	g.Click(input.MouseButtonLeft, geom.Pt(150.0, 480.0))
	walkTo(g, s, 0.5)
	g.Press(input.KeyDigit2)
	walkTo(g, s, 1)
	g.Click(input.MouseButtonLeft, geom.Pt(850.0, 330.0))
	walkTo(g, s, 0.5)
	g.Press(input.KeyDigit3)
	walkTo(g, s, 1)
	g.Click(input.MouseButtonLeft, geom.Pt(250.0, 470.0))
	walkTo(g, s, 0.5)
	g.Press(input.KeyDigit4)
	walkTo(g, s, 1)
	g.Click(input.MouseButtonLeft, geom.Pt(296.0, 256.0))
	walkTo(g, s, 0.5)
	g.Press(input.KeyDigit1)
	walkTo(g, s, 1)
	g.Step(21)
	demo.Write(t, "screencast.gif", screencast)
}

// walkTo runs the game until the scout has come the share of the way along its path, or the
// game has ended.
func walkTo(g *enginetest.Game, s *scene, share float64) {
	for !g.IsEnded() && s.walk.along.Current() < share*float64(len(s.walk.path)-1) {
		g.Step(1)
	}
}
