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
	_ ui.Widget          = (*ui.TextField)(nil)
	_ ui.Handler         = (*ui.TextField)(nil)
	_ ui.Focusable       = (*ui.TextField)(nil)
	_ ui.PressFocusable  = (*ui.TextField)(nil)
	_ engine.Snapshotter = (*ui.TextField)(nil)
)

func TestTextField_Measure(t *testing.T) {
	field := &ui.TextField{Width: 100}
	g, root := start(t, centered(field))

	g.Step(1)
	assert.Equal(t, boundsOf(t, g, root, field).Size(), geom.Sz(108.0, root.Theme.TextField.Font.LineHeight()+8))
}

func TestTextField_Draw(t *testing.T) {
	t.Run("draws the text within the padding, clipped there", func(t *testing.T) {
		field := &ui.TextField{Text: "Hi", Width: 100}
		g, root := start(t, centered(field))

		g.Step(1)
		inner := boundsOf(t, g, root, field).Inset(geom.PadU(4.0)).Int()
		assert.Equal(t, slices.Collect(root.Theme.TextField.Font.Texts(g.Annotations(), g.Commands())), []string{"Hi"})
		assert.Contains(t, tints(g.Commands()), normalText)
		assert.Equal(t, g.Commands()[len(g.Commands())-1].Style.Clip, draw.ClipTo(inner))
	})
	t.Run("draws the caret while it has the focus alone", func(t *testing.T) {
		field := &ui.TextField{Text: "Hi", Width: 100}
		g, root := start(t, centered(field))

		g.Step(1)
		assert.NotContains(t, tints(g.Commands()), outlineColor)
		root.Focus(field)
		g.Step(1)
		assert.Contains(t, tints(g.Commands()), outlineColor)
	})
	t.Run("slides a text wider than the field so the caret stays in view", func(t *testing.T) {
		field := &ui.TextField{Text: "a long line of text", Width: 30}
		g, root := start(t, centered(field))

		focusAt(t, g, root, field, 1, 6)
		g.Press(input.KeyEnd)
		inner := boundsOf(t, g, root, field).Inset(geom.PadU(4.0))
		first := g.Commands()[1]
		assert.Less(t, float64(first.Transform.C), inner.Min.X)
	})
	t.Run("draws in a style of its own", func(t *testing.T) {
		style := ui.TextFieldStyle{Text: ui.States[draw.Color]{Normal: labelText}}
		g, root := start(t, centered(&ui.TextField{Text: "Hi", Width: 100}))
		style.Font = root.Theme.TextField.Font
		field := &ui.TextField{Text: "Hi", Width: 100, Style: &style}
		root.Child = &ui.Anchor{Child: field}

		g.Step(1)
		assert.Contains(t, tints(g.Commands()), labelText)
	})
	t.Run("draws as it looks disabled", func(t *testing.T) {
		g, _ := start(t, centered(&ui.TextField{Text: "Hi", Width: 100, Disabled: true}))

		g.Step(1)
		assert.Contains(t, tints(g.Commands()), disabledText)
	})
	t.Run("clips its text within the scroll it is in", func(t *testing.T) {
		field := &ui.TextField{Text: "Hi", Width: 100}
		scroll := &ui.Scroll{Child: &ui.Column{Children: []ui.Widget{&block{size: geom.Sz(10.0, 10)}, field}}, Size: geom.Sz(120.0, 20)}
		g, root := start(t, centered(scroll))

		g.Step(1)
		clip, _ := g.Commands()[len(g.Commands())-1].Style.Clip.Box()
		assert.Equal(t, clip.Max.Y, boundsOf(t, g, root, scroll).Int().Max.Y)
	})
	t.Run("draws nothing of its text where it lies beyond the scroll it is in", func(t *testing.T) {
		field := &ui.TextField{Text: "Hi", Width: 100}
		scroll := &ui.Scroll{Child: &ui.Column{Children: []ui.Widget{&block{size: geom.Sz(10.0, 13)}, field}}, Size: geom.Sz(120.0, 14)}
		g, _ := start(t, centered(scroll))

		g.Step(1)
		clip, _ := g.Commands()[len(g.Commands())-1].Style.Clip.Box()
		assert.Equal(t, clip.Width(), 0)
	})
}

func TestTextField_Handle(t *testing.T) {
	t.Run("puts the text typed in at the caret, calling OnChange", func(t *testing.T) {
		changes := 0
		field := &ui.TextField{Width: 100, OnChange: func(*ui.Event) {
			changes++
		}}
		g, root := start(t, centered(field))

		focusAt(t, g, root, field, 0, 6)
		g.Type("hé")
		g.Type("llo")
		assert.Equal(t, field.Text, "héllo")
		assert.Equal(t, changes, 2)
	})
	t.Run("puts the caret at the rune nearest a press", func(t *testing.T) {
		field := &ui.TextField{Text: "abcd", Width: 100}
		g, root := start(t, centered(field))

		focusAt(t, g, root, field, 15, 6)
		g.Type("X")
		assert.Equal(t, field.Text, "abXcd")
	})
	t.Run("puts the caret at the end for a press past the text", func(t *testing.T) {
		field := &ui.TextField{Text: "ab", Width: 100}
		g, root := start(t, centered(field))

		focusAt(t, g, root, field, 90, 6)
		g.Type("X")
		assert.Equal(t, field.Text, "abX")
	})
	t.Run("edits the text and moves the caret by its keys", func(t *testing.T) {
		field := &ui.TextField{Text: "abcd", Width: 100}
		g, root := start(t, centered(field))

		focusAt(t, g, root, field, 90, 6)
		g.Press(input.KeyBackspace)
		g.Press(input.KeyHome)
		g.Press(input.KeyDelete)
		g.Press(input.KeyArrowRight)
		g.Type("X")
		g.Press(input.KeyArrowLeft)
		g.Press(input.KeyArrowLeft)
		g.Type("Y")
		g.Press(input.KeyEnd)
		g.Type("Z")
		assert.Equal(t, field.Text, "YbXcZ")
	})
	t.Run("edits nothing past the ends", func(t *testing.T) {
		field := &ui.TextField{Text: "ab", Width: 100}
		g, root := start(t, centered(field))

		focusAt(t, g, root, field, 0, 6)
		g.Press(input.KeyBackspace)
		g.Press(input.KeyArrowLeft)
		g.Press(input.KeyEnd)
		g.Press(input.KeyDelete)
		g.Press(input.KeyArrowRight)
		assert.Equal(t, field.Text, "ab")
	})
	t.Run("keeps the caret within a text the game changed, at the start of a rune", func(t *testing.T) {
		field := &ui.TextField{Text: "abcd", Width: 100}
		g, root := start(t, centered(field))

		focusAt(t, g, root, field, 90, 6)
		field.Text = "aéé"
		g.Type("X")
		assert.Equal(t, field.Text, "aéXé")
		field.Text = "a"
		g.Type("Y")
		assert.Equal(t, field.Text, "aY")
	})
	t.Run("leaves the keys it does not edit by to the root, which moves the focus by them", func(t *testing.T) {
		field := &ui.TextField{Width: 100}
		below := &ui.Button{Text: "Below"}
		g, root := start(t, centered(&ui.Column{Children: []ui.Widget{field, below}}))

		focusAt(t, g, root, field, 0, 6)
		g.Press(input.KeyArrowLeft)
		assert.Equal[ui.Widget](t, root.Focused(), field)
		g.Press(input.KeyArrowDown)
		assert.Equal[ui.Widget](t, root.Focused(), below)
	})
	t.Run("takes no focus from a press of another button", func(t *testing.T) {
		field := &ui.TextField{Width: 100}
		g, root := start(t, centered(field))

		g.Click(input.MouseButtonRight, boundsOf(t, g, root, field).Center())
		assert.Equal[ui.Widget](t, root.Focused(), field)
		g.Type("X")
		assert.Equal(t, field.Text, "X")
	})
	t.Run("ignores the keys and the text while disabled, and takes no focus", func(t *testing.T) {
		field := &ui.TextField{Text: "ab", Width: 100, Disabled: true}
		g, root := start(t, centered(field))

		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, field).Center())
		assert.Nil(t, root.Focused())
		root.Focus(field)
		g.Step(1)
		g.Type("X")
		assert.Equal(t, field.Text, "ab")
	})
}

func TestTextField_IsFocusable(t *testing.T) {
	t.Run("true while not disabled", func(t *testing.T) {
		assert.True(t, (&ui.TextField{}).IsFocusable())
	})
	t.Run("false while disabled", func(t *testing.T) {
		assert.False(t, (&ui.TextField{Disabled: true}).IsFocusable())
	})
}

func TestTextField_IsPressFocusable(t *testing.T) {
	assert.True(t, (&ui.TextField{}).IsPressFocusable())
}

func TestTextField_Snapshot(t *testing.T) {
	field := &ui.TextField{Text: "abcd", Width: 100}
	g, root := start(t, centered(field))
	focusAt(t, g, root, field, 90, 6)
	capture := captureOf(field)

	g.Type("X")
	g.Press(input.KeyHome)
	restore(t, capture, field)
	g.Type("Y")
	assert.Equal(t, field.Text, "abcdY")
}

// focusAt clicks the widget at the offsets from the corner of its inside, within its padding,
// giving it the focus there.
func focusAt(t *testing.T, g *enginetest.Game, root *ui.Root, widget ui.Widget, x, y float64) {
	t.Helper()
	inner := boundsOf(t, g, root, widget).Inset(geom.PadU(4.0))
	g.Click(input.MouseButtonLeft, inner.Min.AddXY(x, y))
	assert.Equal[ui.Widget](t, root.Focused(), widget)
}
