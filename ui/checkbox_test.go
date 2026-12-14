package ui_test

import (
	"slices"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget    = (*ui.Checkbox)(nil)
	_ ui.Focusable = (*ui.Checkbox)(nil)
)

func TestCheckbox_Measure(t *testing.T) {
	t.Run("the box and the text beside it, the spacing between", func(t *testing.T) {
		checkbox := &ui.Checkbox{Text: "Sound"}
		g, root := start(t, centered(checkbox))

		g.Step(1)
		text := root.Theme.Checkbox.Font.Measure("Sound")
		assert.Equal(t, boundsOf(t, g, root, checkbox).Size(), geom.Sz(18+text.Width, text.Height))
	})
	t.Run("the box alone without a text", func(t *testing.T) {
		checkbox := &ui.Checkbox{}
		g, root := start(t, centered(checkbox))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, checkbox).Size(), geom.SzU(12.0))
	})
}

func TestCheckbox_Draw(t *testing.T) {
	t.Run("draws the box and the text", func(t *testing.T) {
		checkbox := &ui.Checkbox{Text: "Sound"}
		g, root := start(t, centered(checkbox))

		g.Step(1)
		bounds := boundsOf(t, g, root, checkbox)
		picture := g.Capture()
		assert.Equal(t, picture.RGBAAt(int(bounds.Min.X)+6, int(bounds.Center().Y)), opaque(panelFill))
		assert.Equal(t, slices.Collect(root.Theme.Checkbox.Font.Texts(g.Commands())), []string{"Sound"})
		assert.Contains(t, tints(g.Commands()), normalText)
	})
	t.Run("draws the mark over the box while checked", func(t *testing.T) {
		checkbox := &ui.Checkbox{Text: "Sound", Checked: true}
		g, root := start(t, centered(checkbox))

		g.Step(1)
		bounds := boundsOf(t, g, root, checkbox)
		assert.Equal(t, g.Capture().RGBAAt(int(bounds.Min.X)+6, int(bounds.Center().Y)), opaque(markFill))
	})
	t.Run("draws the text as it looks disabled", func(t *testing.T) {
		g, _ := start(t, centered(&ui.Checkbox{Text: "Sound", Disabled: true}))

		g.Step(1)
		assert.Contains(t, tints(g.Commands()), disabledText)
	})
	t.Run("draws in a style of its own", func(t *testing.T) {
		g, _ := start(t, func(textures *engine.Textures) ui.Widget {
			style := newTheme(textures).Checkbox
			style.Text.Normal = labelText

			return &ui.Anchor{Child: &ui.Checkbox{Text: "Sound", Style: &style}}
		})

		g.Step(1)
		assert.Contains(t, tints(g.Commands()), labelText)
	})
}

func TestCheckbox_Handle(t *testing.T) {
	t.Run("flips its check on a click of the left button, stops it and calls OnChange", func(t *testing.T) {
		var changes []bool
		checkbox := &ui.Checkbox{Text: "Sound"}
		checkbox.OnChange = func(*ui.Event) {
			changes = append(changes, checkbox.Checked)
		}
		g, root := start(t, centered(checkbox))

		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, checkbox).Center())
		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, checkbox).Center())
		assert.Equal(t, changes, []bool{true, false})
	})
	t.Run("flips its check on Space pressed while it has the focus", func(t *testing.T) {
		checkbox := &ui.Checkbox{Text: "Sound"}
		g, root := start(t, centered(checkbox))

		root.Focus(checkbox)
		g.Step(1)
		g.Press(input.KeySpace)
		assert.True(t, checkbox.Checked)
	})
	t.Run("flips its check with no OnChange", func(t *testing.T) {
		checkbox := &ui.Checkbox{Text: "Sound"}
		g, root := start(t, centered(checkbox))

		g.Click(input.MouseButtonLeft, boundsOf(t, g, root, checkbox).Center())
		assert.True(t, checkbox.Checked)
	})
	t.Run("leaves a click of another button to the handlers holding it", func(t *testing.T) {
		checkbox := &ui.Checkbox{Text: "Sound"}
		held := heardOver(t, checkbox, input.MouseButtonRight)

		assert.False(t, checkbox.Checked)
		assert.Equal(t, held, []string{"press", "release", "click"})
	})
	t.Run("leaves its clicks to the handlers holding it while disabled", func(t *testing.T) {
		checkbox := &ui.Checkbox{Text: "Sound", Disabled: true}
		held := heardOver(t, checkbox, input.MouseButtonLeft)

		assert.False(t, checkbox.Checked)
		assert.Equal(t, held, []string{"press", "release", "click"})
	})
}

func TestCheckbox_IsFocusable(t *testing.T) {
	t.Run("true while not disabled", func(t *testing.T) {
		assert.True(t, (&ui.Checkbox{}).IsFocusable())
	})
	t.Run("false while disabled", func(t *testing.T) {
		assert.False(t, (&ui.Checkbox{Disabled: true}).IsFocusable())
	})
}

// heardOver returns the kinds of the events a listener around the widget hears of a click of the
// mouse button over it.
func heardOver(t *testing.T, widget ui.Widget, mouse input.MouseButton) []string {
	t.Helper()
	var held []string
	listener := &ui.Listener{Child: widget, OnEvent: func(event *ui.Event) {
		held = append(held, event.Kind.String())
	}}
	g, root := start(t, centered(listener))
	g.Click(mouse, boundsOf(t, g, root, widget).Center())

	return held
}
