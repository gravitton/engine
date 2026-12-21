package ui_test

import (
	"slices"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget          = (*ui.TextArea)(nil)
	_ ui.Handler         = (*ui.TextArea)(nil)
	_ ui.Focusable       = (*ui.TextArea)(nil)
	_ ui.PressFocusable  = (*ui.TextArea)(nil)
	_ engine.Snapshotter = (*ui.TextArea)(nil)
)

func TestTextArea_Measure(t *testing.T) {
	area := &ui.TextArea{Size: geom.Sz(100.0, 40)}
	g, root := start(t, centered(area))

	g.Step(1)
	assert.Equal(t, boundsOf(t, g, root, area).Size(), geom.Sz(108.0, 48))
}

func TestTextArea_Draw(t *testing.T) {
	t.Run("draws the lines wrapped to the width within the padding, clipped there", func(t *testing.T) {
		area := &ui.TextArea{Text: "one two\nthree", Size: geom.Sz(40.0, 60)}
		g, root := start(t, centered(area))

		g.Step(1)
		inner := boundsOf(t, g, root, area).Inset(geom.PadU(4.0)).Int()
		assert.Equal(t, slices.Collect(root.Theme.TextField.Font.Texts(g.Annotations(), g.Commands())), []string{"one", "two", "three"})
		assert.Contains(t, tints(g.Commands()), normalText)
		assert.Equal(t, g.Commands()[len(g.Commands())-1].Style.Clip, draw.ClipTo(inner))
	})
	t.Run("draws the caret while it has the focus alone", func(t *testing.T) {
		area := &ui.TextArea{Text: "Hi", Size: geom.Sz(100.0, 40)}
		g, root := start(t, centered(area))

		g.Step(1)
		assert.NotContains(t, tints(g.Commands()), outlineColor)
		root.Focus(area)
		g.Step(1)
		assert.Contains(t, tints(g.Commands()), outlineColor)
	})
	t.Run("draws the lines scrolled up as the caret moves below them", func(t *testing.T) {
		area := &ui.TextArea{Text: "a\nb\nc", Size: geom.Sz(100.0, 13)}
		g, root := start(t, centered(area))

		g.Step(1)
		top := firstGlyph(g).Transform.F
		focusAt(t, g, root, area, 0, 6)
		g.Press(input.KeyArrowDown)
		g.Press(input.KeyArrowDown)
		assert.EqualDelta(t, float64(firstGlyph(g).Transform.F), float64(top)-26, 0.5)
	})
	t.Run("draws in a style of its own", func(t *testing.T) {
		style := ui.TextFieldStyle{Text: ui.States[draw.Color]{Normal: labelText}}
		g, root := start(t, centered(&ui.TextArea{Text: "Hi", Size: geom.Sz(100.0, 40)}))
		style.Font = root.Theme.TextField.Font
		area := &ui.TextArea{Text: "Hi", Size: geom.Sz(100.0, 40), Style: &style}
		root.Child = &ui.Anchor{Child: area}

		g.Step(1)
		assert.Contains(t, tints(g.Commands()), labelText)
	})
	t.Run("draws as it looks disabled", func(t *testing.T) {
		g, _ := start(t, centered(&ui.TextArea{Text: "Hi", Size: geom.Sz(100.0, 40), Disabled: true}))

		g.Step(1)
		assert.Contains(t, tints(g.Commands()), disabledText)
	})
}

func TestTextArea_Handle(t *testing.T) {
	t.Run("puts the text typed in at the caret and breaks the line by Enter, calling OnChange", func(t *testing.T) {
		changes := 0
		area := &ui.TextArea{Size: geom.Sz(100.0, 40), OnChange: func(*ui.Event) {
			changes++
		}}
		g, root := start(t, centered(area))

		focusAt(t, g, root, area, 0, 0)
		g.Type("hé")
		g.Press(input.KeyEnter)
		g.Type("llo")
		g.Press(input.KeyNumpadEnter)
		assert.Equal(t, area.Text, "hé\nllo\n")
		assert.Equal(t, changes, 4)
	})
	t.Run("puts the caret at the rune nearest a press, on the line under it", func(t *testing.T) {
		area := &ui.TextArea{Text: "abcd\nefgh", Size: geom.Sz(100.0, 40)}
		g, root := start(t, centered(area))

		focusAt(t, g, root, area, 15, 19)
		g.Type("X")
		assert.Equal(t, area.Text, "abcd\nefXgh")
	})
	t.Run("puts the caret at the end of the line for a press nearer it than its last rune", func(t *testing.T) {
		area := &ui.TextArea{Text: "abcd\nefgh", Size: geom.Sz(100.0, 40)}
		g, root := start(t, centered(area))

		focusAt(t, g, root, area, 26, 6)
		g.Type("X")
		assert.Equal(t, area.Text, "abcdX\nefgh")
	})
	t.Run("puts the caret at the end for a press below the lines", func(t *testing.T) {
		area := &ui.TextArea{Text: "ab", Size: geom.Sz(100.0, 40)}
		g, root := start(t, centered(area))

		focusAt(t, g, root, area, 0, 30)
		g.Type("X")
		assert.Equal(t, area.Text, "abX")
	})
	t.Run("puts the caret on the line after a trailing newline", func(t *testing.T) {
		area := &ui.TextArea{Text: "ab\n", Size: geom.Sz(100.0, 40)}
		g, root := start(t, centered(area))

		focusAt(t, g, root, area, 0, 19)
		g.Press(input.KeyArrowUp)
		g.Press(input.KeyArrowDown)
		g.Type("X")
		assert.Equal(t, area.Text, "ab\nX")
	})
	t.Run("moves the caret a line by the up and down arrows, keeping how far into it", func(t *testing.T) {
		area := &ui.TextArea{Text: "abcd\nefgh", Size: geom.Sz(100.0, 40)}
		g, root := start(t, centered(area))

		focusAt(t, g, root, area, 90, 19)
		g.Press(input.KeyArrowUp)
		g.Type("X")
		g.Press(input.KeyArrowDown)
		g.Type("Y")
		assert.Equal(t, area.Text, "abcdX\nefghY")
	})
	t.Run("moves the caret between the lines a long one wraps into", func(t *testing.T) {
		area := &ui.TextArea{Text: "one two", Size: geom.Sz(28.0, 40)}
		g, root := start(t, centered(area))

		focusAt(t, g, root, area, 27, 6)
		g.Press(input.KeyArrowDown)
		g.Type("Y")
		g.Press(input.KeyArrowUp)
		g.Press(input.KeyHome)
		g.Type("X")
		assert.Equal(t, area.Text, "Xone twoY")
	})
	t.Run("moves the caret to the ends of its line by Home and End", func(t *testing.T) {
		area := &ui.TextArea{Text: "abcd\nefgh", Size: geom.Sz(100.0, 40)}
		g, root := start(t, centered(area))

		focusAt(t, g, root, area, 15, 19)
		g.Press(input.KeyHome)
		g.Type("X")
		g.Press(input.KeyEnd)
		g.Type("Y")
		assert.Equal(t, area.Text, "abcd\nXefghY")
	})
	t.Run("edits the text and moves the caret by the rune across the lines", func(t *testing.T) {
		area := &ui.TextArea{Text: "é\nbc", Size: geom.Sz(100.0, 40)}
		g, root := start(t, centered(area))

		focusAt(t, g, root, area, 0, 19)
		g.Press(input.KeyArrowLeft)
		g.Press(input.KeyArrowLeft)
		g.Type("X")
		g.Press(input.KeyArrowRight)
		g.Press(input.KeyDelete)
		g.Press(input.KeyBackspace)
		g.Press(input.KeyBackspace)
		assert.Equal(t, area.Text, "bc")
	})
	t.Run("edits nothing past the ends", func(t *testing.T) {
		area := &ui.TextArea{Text: "ab", Size: geom.Sz(100.0, 40)}
		g, root := start(t, centered(area))

		focusAt(t, g, root, area, 0, 6)
		g.Press(input.KeyBackspace)
		g.Press(input.KeyArrowLeft)
		g.Press(input.KeyEnd)
		g.Press(input.KeyDelete)
		g.Press(input.KeyArrowRight)
		assert.Equal(t, area.Text, "ab")
	})
	t.Run("keeps the caret within a text the game changed, at the start of a rune", func(t *testing.T) {
		area := &ui.TextArea{Text: "abcd", Size: geom.Sz(100.0, 40)}
		g, root := start(t, centered(area))

		focusAt(t, g, root, area, 21, 6)
		area.Text = "éé"
		g.Type("X")
		area.Text = "a"
		g.Type("Y")
		assert.Equal(t, area.Text, "aY")
	})
	t.Run("scrolls the lines by the wheel, a step a notch, within how far they pass the area", func(t *testing.T) {
		area := &ui.TextArea{Text: "a\nb\nc\nd\ne", Size: geom.Sz(100.0, 26)}
		g, root := start(t, centered(area))

		g.Step(1)
		top := firstGlyph(g).Transform.F
		center := boundsOf(t, g, root, area).Center()
		g.Scroll(-1, center)
		assert.EqualDelta(t, float64(firstGlyph(g).Transform.F), float64(top)-20, 0.5)
		g.Scroll(-5, center)
		assert.EqualDelta(t, float64(firstGlyph(g).Transform.F), float64(top)-39, 0.5)
		g.Scroll(10, center)
		assert.EqualDelta(t, float64(firstGlyph(g).Transform.F), float64(top), 0.5)
	})
	t.Run("leaves the wheel at either end to the handlers holding it", func(t *testing.T) {
		area := &ui.TextArea{Text: "a\nb\nc", Size: geom.Sz(100.0, 26)}
		heard := 0
		listener := &ui.Listener{Child: area, OnEvent: func(event *ui.Event) {
			if event.Kind == ui.EventScroll {
				heard++
			}
		}}
		g, root := start(t, centered(listener))

		center := boundsOf(t, g, root, area).Center()
		g.Scroll(1, center)
		assert.Equal(t, heard, 1)
		g.Scroll(-1, center)
		assert.Equal(t, heard, 1)
		g.Scroll(-1, center)
		assert.Equal(t, heard, 2)
	})
	t.Run("scrolls the lines back to the line of the caret as it moves", func(t *testing.T) {
		area := &ui.TextArea{Text: "a\nb\nc\nd\ne", Size: geom.Sz(100.0, 26)}
		g, root := start(t, centered(area))

		focusAt(t, g, root, area, 0, 6)
		top := firstGlyph(g).Transform.F
		g.Scroll(-5, boundsOf(t, g, root, area).Center())
		g.Press(input.KeyArrowRight)
		assert.EqualDelta(t, float64(firstGlyph(g).Transform.F), float64(top), 0.5)
	})
	t.Run("puts the caret at the rune nearest a press on the lines scrolled", func(t *testing.T) {
		area := &ui.TextArea{Text: "a\nb\nc\nd\ne", Size: geom.Sz(100.0, 26)}
		g, root := start(t, centered(area))

		g.Scroll(-5, boundsOf(t, g, root, area).Center())
		focusAt(t, g, root, area, 0, 6)
		g.Type("X")
		assert.Equal(t, area.Text, "a\nb\nc\nXd\ne")
	})
	t.Run("leaves the arrows past the first and the last line and the keys it does not edit by to the root", func(t *testing.T) {
		above := &ui.Button{Text: "Above"}
		area := &ui.TextArea{Size: geom.Sz(100.0, 40)}
		below := &ui.Button{Text: "Below"}
		g, root := start(t, centered(&ui.Column{Children: []ui.Widget{above, area, below}}))

		focusAt(t, g, root, area, 0, 0)
		g.Press(input.KeyArrowUp)
		assert.Equal[ui.Widget](t, root.Focused(), above)
		focusAt(t, g, root, area, 0, 0)
		g.Press(input.KeyArrowDown)
		assert.Equal[ui.Widget](t, root.Focused(), below)
		focusAt(t, g, root, area, 0, 0)
		g.Press(input.KeyTab)
		assert.Equal[ui.Widget](t, root.Focused(), below)
	})
	t.Run("leaves the caret from a press of another button", func(t *testing.T) {
		area := &ui.TextArea{Text: "ab", Size: geom.Sz(100.0, 40)}
		g, root := start(t, centered(area))

		focusAt(t, g, root, area, 0, 0)
		g.Click(input.MouseButtonRight, boundsOf(t, g, root, area).Center())
		g.Type("X")
		assert.Equal(t, area.Text, "Xab")
	})
	t.Run("ignores the keys and the text while disabled, and takes no focus", func(t *testing.T) {
		area := &ui.TextArea{Text: "ab", Size: geom.Sz(100.0, 40), Disabled: true}
		g, root := start(t, centered(area))

		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, area).Center())
		assert.Nil(t, root.Focused())
		root.Focus(area)
		g.Step(1)
		g.Type("X")
		assert.Equal(t, area.Text, "ab")
	})
}

func TestTextArea_IsFocusable(t *testing.T) {
	t.Run("true while not disabled", func(t *testing.T) {
		assert.True(t, (&ui.TextArea{}).IsFocusable())
	})
	t.Run("false while disabled", func(t *testing.T) {
		assert.False(t, (&ui.TextArea{Disabled: true}).IsFocusable())
	})
}

func TestTextArea_IsPressFocusable(t *testing.T) {
	assert.True(t, (&ui.TextArea{}).IsPressFocusable())
}

func TestTextArea_Snapshot(t *testing.T) {
	area := &ui.TextArea{Text: "a\nb\nc\nd\ne", Size: geom.Sz(100.0, 26)}
	g, root := start(t, centered(area))
	focusAt(t, g, root, area, 0, 6)
	center := boundsOf(t, g, root, area).Center()
	g.Scroll(-1, center)
	scrolled := firstGlyph(g).Transform.F
	capture := captureOf(area)

	g.Scroll(10, center)
	g.Type("X")
	restore(t, capture, area)
	g.Step(1)
	assert.EqualDelta(t, float64(firstGlyph(g).Transform.F), float64(scrolled), 0.5)
	g.Press(input.KeyEnd)
	g.Type("Y")
	assert.Equal(t, area.Text, "aY\nb\nc\nd\ne")
}

// firstGlyph returns the first glyph of the first text noted in the last frame, the first line of
// an area.
func firstGlyph(g *enginetest.Game) draw.Command {
	return g.Commands()[g.Annotations()[0].First]
}
