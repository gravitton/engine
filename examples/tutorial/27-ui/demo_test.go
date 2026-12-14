package main

import (
	"testing"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/examples/internal/demo"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

func TestDemo(t *testing.T) {
	demo.Skip(t)
	var m *menu
	g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		first, err := setup(services)
		m, _ = first.(*menu)

		return first, err
	})
	g.Step(1)
	screencast := demo.NewScreencast(g)
	centerOf := func(root *ui.Root, widget ui.Widget) geom.Point[float64] {
		bounds, _ := root.Bounds(widget)

		return bounds.Center()
	}

	g.Input.Cursor = geom.Pt(320.0, 330)
	screencast.Glide(centerOf(&m.root, &m.add), 20)
	g.Click(input.MouseButtonLeft, g.Input.Cursor)
	g.Step(10)
	g.Click(input.MouseButtonLeft, g.Input.Cursor)
	g.Step(10)
	g.Click(input.MouseButtonLeft, g.Input.Cursor)
	g.Step(10)
	screencast.Glide(centerOf(&m.root, &m.crate), 20)
	g.Click(input.MouseButtonRight, g.Input.Cursor)
	g.Step(10)
	screencast.Glide(centerOf(&m.root, &m.clear), 20)
	g.Click(input.MouseButtonLeft, g.Input.Cursor)
	g.Step(10)
	screencast.Glide(centerOf(&m.popup.root, &m.popup.yes), 20)
	g.Click(input.MouseButtonLeft, g.Input.Cursor)
	g.Step(30)
	demo.Write(t, "screencast.gif", screencast)
}
