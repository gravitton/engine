package main

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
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

		click(t, g, f, f.showcase.tabs[6])
		assert.Equal(t, f.showcase.pages.Index, 6)
		assert.Nil(t, f.showcase.tabs[0].Style)
		assert.Same(t, f.showcase.tabs[6].Style, &f.showcase.theme.selected)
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

		click(t, g, f, f.showcase.tabs[6])
		assert.Equal(t, f.showcase.log.lines[0].Text, "click Left, stopped")
		assert.Equal(t, f.showcase.log.lines[1].Text, "release Left")
		assert.Equal(t, f.showcase.log.lines[2].Text, "press Left")
	})
	t.Run("stops a click of another button on the box a listener hears", func(t *testing.T) {
		g, f := start(t)

		click(t, g, f, f.showcase.tabs[6])
		g.Step(1)
		g.Click(input.MouseButtonRight, boundsOf(t, f, &f.showcase.listened).Center())
		assert.Equal(t, f.showcase.log.lines[0].Text, "click Right, stopped")
	})
	t.Run("flips the toggle and counts the clicks of the counter", func(t *testing.T) {
		g, f := start(t)
		controls := &f.showcase.controls
		openPage(t, g, f, 2)

		click(t, g, f, &controls.toggle)
		click(t, g, f, &controls.counter)
		click(t, g, f, &controls.counter)
		assert.True(t, controls.toggle.Checked)
		assert.Equal(t, controls.counter.Text, "Clicked 2 times")
	})
	t.Run("tells whether the sound is on as its checkbox flips", func(t *testing.T) {
		g, f := start(t)
		controls := &f.showcase.controls
		openPage(t, g, f, 2)

		click(t, g, f, &controls.sound)
		assert.Equal(t, controls.status.Text, "Sound is off")
	})
	t.Run("checks one level alone, as radio buttons do", func(t *testing.T) {
		g, f := start(t)
		controls := &f.showcase.controls
		openPage(t, g, f, 2)

		click(t, g, f, &controls.levels[2])
		click(t, g, f, &controls.levels[2])
		assert.Equal(t, controls.difficulty, 2)
		assert.Equal(t, []bool{controls.levels[0].Checked, controls.levels[1].Checked, controls.levels[2].Checked}, []bool{false, false, true})
		assert.Equal(t, controls.level.Text, "Difficulty: Hard")
	})
	t.Run("sets the volume by the slider dragged", func(t *testing.T) {
		g, f := start(t)
		controls := &f.showcase.controls
		openPage(t, g, f, 2)

		bounds := boundsOf(t, f, &controls.volume)
		g.Drag(input.MouseButtonLeft, bounds.Center(), geom.Pt(bounds.Max.X, bounds.Center().Y))
		assert.Equal(t, controls.volume.Value, 100.0)
		assert.Equal(t, controls.value.Text, "Volume 100")
	})
	t.Run("fills the progress bars and empties them again", func(t *testing.T) {
		g, f := start(t)
		controls := &f.showcase.controls

		g.Step(progressPeriod/2 - controls.ticks)
		assert.Equal(t, controls.bars[0].Value, 1.0)
		g.Step(progressPeriod / 4)
		assert.Equal(t, controls.bars[1].Value, 0.5)
	})
	t.Run("moves the focus by Tab and presses the button with it by Enter", func(t *testing.T) {
		g, f := start(t)

		g.Press(input.KeyTab)
		g.Press(input.KeyTab)
		g.Press(input.KeyTab)
		assert.Same(t, f.showcase.root.Focused(), ui.Widget(f.showcase.palettes[2]))
		g.Press(input.KeyEnter)
		assert.Equal(t, f.showcase.theme.palette.name, "Moss")
	})
	t.Run("scrolls the text by the wheel over it", func(t *testing.T) {
		g, f := start(t)
		openPage(t, g, f, 3)

		g.Scroll(-2, boundsOf(t, f, &f.showcase.story).Center())
		assert.Equal(t, f.showcase.story.Offset, 2*f.showcase.theme.Scroll.Step)
	})
	t.Run("draws the icons of the sheet tinted by the palette, texel by texel", func(t *testing.T) {
		g, f := start(t)
		openPage(t, g, f, 5)

		tinted := 0
		for _, command := range g.Commands() {
			if command.Style.Tint == palettes[0].accent && command.Style.Filter == draw.FilterNearest {
				tinted++
			}
		}
		assert.Greater(t, tinted, len(iconNames))
	})
	t.Run("greets whoever is typed into the name field", func(t *testing.T) {
		g, f := start(t)
		openPage(t, g, f, 3)

		click(t, g, f, &f.showcase.name)
		g.Type("Ada")
		assert.Equal(t, f.showcase.greeting.Text, "Hello, Ada")
		g.Press(input.KeyBackspace)
		g.Press(input.KeyBackspace)
		g.Press(input.KeyBackspace)
		assert.Equal(t, f.showcase.greeting.Text, "Hello, stranger")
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

// openPage clicks the tab of the page at the index, and lays the page out.
func openPage(t *testing.T, g *enginetest.Game, f *field, index int) {
	t.Helper()
	click(t, g, f, f.showcase.tabs[index])
	g.Step(1)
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
