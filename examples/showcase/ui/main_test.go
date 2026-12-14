package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

func TestShowcase(t *testing.T) {
	t.Run("shows the first page in the first palette", func(t *testing.T) {
		g, f := start(t)

		g.Step(1)
		assert.Equal(t, f.showcase.pages.Index, 0)
		assert.Equal(t, f.showcase.theme.palette.name, "Night")
		assert.Same(t, f.showcase.tabs[0].Style, &f.showcase.theme.selected)
	})
	t.Run("shows the page of the tab clicked, its tab alone selected", func(t *testing.T) {
		g, f := start(t)

		click(t, g, f, f.showcase.tabs[3])
		assert.Equal(t, f.showcase.pages.Index, 3)
		assert.Nil(t, f.showcase.tabs[0].Style)
		assert.Same(t, f.showcase.tabs[3].Style, &f.showcase.theme.selected)
	})
	t.Run("restyles the interface and the field in the palette clicked", func(t *testing.T) {
		g, f := start(t)

		click(t, g, f, f.showcase.palettes[1])
		assert.Equal(t, f.showcase.theme.palette.name, "Paper")
		assert.Equal(t, f.showcase.root.Theme.Label.Tint, palettes[1].text)
		assert.Equal(t, g.Clears()[0].Color, palettes[1].background)
	})
	t.Run("makes a spark of a click beside the panel", func(t *testing.T) {
		g, f := start(t)

		g.Click(input.MouseButtonLeft, geom.Pt(8.0, 8))
		assert.Length(t, f.sparks, 1)
	})
	t.Run("makes no spark of a click on the panel, which claims the mouse", func(t *testing.T) {
		g, f := start(t)

		click(t, g, f, f.showcase.tabs[1])
		assert.Empty(t, f.sparks)
	})
	t.Run("burns a spark out", func(t *testing.T) {
		g, f := start(t)

		g.Click(input.MouseButtonLeft, geom.Pt(8.0, 8))
		g.Step(sparkLife)
		assert.Empty(t, f.sparks)
	})
	t.Run("logs the presses, releases and clicks, and whether a handler stopped them", func(t *testing.T) {
		g, f := start(t)

		click(t, g, f, f.showcase.tabs[3])
		assert.Equal(t, f.showcase.log.lines[0].Text, "click Left, stopped")
		assert.Equal(t, f.showcase.log.lines[1].Text, "release Left")
		assert.Equal(t, f.showcase.log.lines[2].Text, "press Left")
	})
	t.Run("stops a click of another button on the box a listener hears", func(t *testing.T) {
		g, f := start(t)

		click(t, g, f, f.showcase.tabs[3])
		g.Step(1)
		g.Click(input.MouseButtonRight, boundsOf(t, f, &f.showcase.listened).Center())
		assert.Equal(t, f.showcase.log.lines[0].Text, "click Right, stopped")
	})
	t.Run("allocates nothing to tick", func(t *testing.T) {
		g, f := start(t)

		g.Click(input.MouseButtonLeft, geom.Pt(8.0, 8))
		g.Input.Cursor = boundsOf(t, f, f.showcase.tabs[0]).Center()
		g.Step(1)
		assert.Allocates(t, func() {
			g.Step(1)
		}, 0)
	})
}

// start returns a game of the showcase and the field beneath it.
func start(t *testing.T) (*enginetest.Game, *field) {
	t.Helper()
	var f *field
	g := enginetest.Start(t, config, func(services engine.Services) (engine.Scene, error) {
		scene, err := setup(services)
		f, _ = scene.(*field)

		return scene, err
	})
	g.Step(2)

	return g, f
}

// click clicks the left mouse button on the middle of the widget.
func click(t *testing.T, g *enginetest.Game, f *field, widget ui.Widget) {
	t.Helper()
	g.Click(input.MouseButtonLeft, boundsOf(t, f, widget).Center())
}

// boundsOf returns the bounds the showcase gave the widget.
func boundsOf(t *testing.T, f *field, widget ui.Widget) geom.Box[float64] {
	t.Helper()
	bounds, ok := f.showcase.root.Bounds(widget)
	assert.True(t, ok, "the widget is laid out: ")

	return bounds
}
