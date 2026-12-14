package main

import (
	"testing"

	"github.com/gravitton/engine/examples/internal/demo"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

func TestDemo(t *testing.T) {
	demo.Skip(t)
	g, f := start(t)
	screencast := demo.NewScreencast(g)
	visit := func(widget ui.Widget) {
		screencast.Glide(boundsOf(t, f, widget).Center(), 20)
		g.Click(input.MouseButtonLeft, g.Input.Cursor)
		g.Step(25)
	}

	g.Input.Cursor = geom.Pt(80.0, 470)
	g.Click(input.MouseButtonLeft, g.Input.Cursor)
	screencast.Glide(geom.Pt(140.0, 440), 10)
	g.Click(input.MouseButtonLeft, g.Input.Cursor)
	g.Step(20)
	visit(f.showcase.tabs[2])
	visit(&f.showcase.controls.toggle)
	visit(&f.showcase.controls.sound)
	visit(&f.showcase.controls.levels[2])
	volume := boundsOf(t, f, &f.showcase.controls.volume)
	screencast.Glide(volume.Center(), 20)
	screencast.Drag(input.MouseButtonLeft, geom.Pt(volume.Max.X-10, volume.Center().Y), 30)
	visit(f.showcase.tabs[3])
	screencast.Glide(boundsOf(t, f, &f.showcase.story).Center(), 20)
	for range 4 {
		g.Scroll(-1, g.Input.Cursor)
		g.Step(6)
	}
	visit(&f.showcase.name)
	for _, letter := range []string{"A", "d", "a"} {
		g.Type(letter)
		g.Step(6)
	}
	screencast.Glide(boundsOf(t, f, &f.showcase.note).Center(), 20)
	for range 2 {
		g.Scroll(-1, g.Input.Cursor)
		g.Step(10)
	}
	g.Step(10)
	visit(f.showcase.tabs[5])
	g.Step(20)
	visit(f.showcase.tabs[1])
	visit(f.showcase.palettes[1])
	visit(f.showcase.tabs[6])
	visit(&f.showcase.listened)
	for range 3 {
		g.Press(input.KeyTab)
		g.Step(12)
	}
	g.Press(input.KeyArrowDown)
	g.Step(12)
	g.Press(input.KeyEnter)
	g.Step(20)
	visit(f.showcase.palettes[2])
	visit(f.showcase.tabs[0])
	demo.Write(t, "screencast.gif", screencast)
}
