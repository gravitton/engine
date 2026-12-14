package ui_test

import (
	"slices"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

var (
	_ ui.Widget    = (*ui.Button)(nil)
	_ ui.Focusable = (*ui.Button)(nil)
)

func TestButton_Measure(t *testing.T) {
	t.Run("the size of the text with the padding around it", func(t *testing.T) {
		button := &ui.Button{Text: "Go"}
		g, root := start(t, centered(button))

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, button).Size(), root.Theme.Button.Font.Measure("Go").GrowXY(16, 8))
	})
	t.Run("the icon and the text, the spacing between them, with the padding around them", func(t *testing.T) {
		var button *ui.Button
		g, root := start(t, func(textures *engine.Textures) ui.Widget {
			button = &ui.Button{Text: "Go", Icon: ui.FlatBox{Fill: markFill}.NineSlice(textures)}

			return &ui.Anchor{Child: button}
		})

		g.Step(1)
		text := root.Theme.Button.Font.Measure("Go")
		assert.Equal(t, boundsOf(t, g, root, button).Size(), geom.Sz(10+4+text.Width+16, max(10, text.Height)+8))
	})
	t.Run("the icon alone without a text", func(t *testing.T) {
		var button *ui.Button
		g, root := start(t, func(textures *engine.Textures) ui.Widget {
			button = &ui.Button{Icon: ui.FlatBox{Fill: markFill}.NineSlice(textures)}

			return &ui.Anchor{Child: button}
		})

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, button).Size(), geom.Sz(26.0, 18))
	})
	t.Run("at least the insets of the background", func(t *testing.T) {
		var button *ui.Button
		g, root := start(t, func(textures *engine.Textures) ui.Widget {
			style := newTheme(textures).Button
			style.Background.Normal = ui.FlatBox{Radius: 30}.NineSlice(textures)
			button = &ui.Button{Text: "Go", Style: &style}

			return &ui.Anchor{Child: button}
		})

		g.Step(1)
		assert.Equal(t, boundsOf(t, g, root, button).Size(), geom.Sz(60.0, 60))
	})
}

func TestButton_Draw(t *testing.T) {
	t.Run("draws the text as it looks where the pointer leaves it", func(t *testing.T) {
		button := &ui.Button{Text: "Go"}
		g, root := start(t, centered(button))

		g.Step(1)
		assert.Contains(t, tints(g.Commands()), normalText)
		g.Input.Cursor = boundsOf(t, g, root, button).Center()
		g.Step(1)
		assert.Contains(t, tints(g.Commands()), hoveredText)
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(1)
		assert.Contains(t, tints(g.Commands()), pressedText)
	})
	t.Run("draws the text as it looks disabled, wherever the pointer is", func(t *testing.T) {
		button := &ui.Button{Text: "Go", Disabled: true}
		g, root := start(t, centered(button))

		g.Input.Cursor = boundsOf(t, g, root, button).Center()
		g.Input.MouseButtons = input.SetOf(input.MouseButtonLeft)
		g.Step(2)
		assert.Contains(t, tints(g.Commands()), disabledText)
		assert.NotContains(t, tints(g.Commands()), pressedText)
	})
	t.Run("draws the icon before the text, in the color of the text", func(t *testing.T) {
		var button *ui.Button
		g, root := start(t, func(textures *engine.Textures) ui.Widget {
			button = &ui.Button{Text: "Go", Icon: ui.FlatBox{Fill: draw.RGB(255, 255, 255)}.NineSlice(textures)}

			return &ui.Anchor{Child: button}
		})

		g.Step(1)
		bounds := boundsOf(t, g, root, button)
		assert.Equal(t, g.Capture().RGBAAt(int(bounds.Min.X)+12, int(bounds.Center().Y)), opaque(normalText))
		assert.Equal(t, slices.Collect(root.Theme.Button.Font.Texts(g.Commands())), []string{"Go"})
	})
	t.Run("draws the text as it looks pressed while checked", func(t *testing.T) {
		g, _ := start(t, centered(&ui.Button{Text: "Go", Checked: true}))

		g.Step(1)
		assert.Contains(t, tints(g.Commands()), pressedText)
	})
	t.Run("draws in a style of its own", func(t *testing.T) {
		var button *ui.Button
		tint := draw.RGB(1, 2, 3)
		g, _ := start(t, func(textures *engine.Textures) ui.Widget {
			style := newTheme(textures).Button
			style.Text.Normal = tint
			button = &ui.Button{Text: "Go", Style: &style}

			return &ui.Anchor{Child: button}
		})

		g.Step(1)
		assert.Contains(t, tints(g.Commands()), tint)
	})
}

func TestButton_Handle(t *testing.T) {
	t.Run("calls OnClick on a click of the left button and stops it", func(t *testing.T) {
		clicks := 0
		button := &ui.Button{Text: "Go", OnClick: func(*ui.Event) {
			clicks++
		}}
		held := heard(t, button, input.MouseButtonLeft)

		assert.Equal(t, clicks, 1)
		assert.Equal(t, held, []string{"press", "release"})
	})
	t.Run("leaves a click of another button to the handlers holding it", func(t *testing.T) {
		clicks := 0
		button := &ui.Button{Text: "Go", OnClick: func(*ui.Event) {
			clicks++
		}}
		held := heard(t, button, input.MouseButtonRight)

		assert.Equal(t, clicks, 0)
		assert.Equal(t, held, []string{"press", "release", "click"})
	})
	t.Run("leaves its clicks to the handlers holding it while disabled", func(t *testing.T) {
		clicks := 0
		button := &ui.Button{Text: "Go", Disabled: true, OnClick: func(*ui.Event) {
			clicks++
		}}
		held := heard(t, button, input.MouseButtonLeft)

		assert.Equal(t, clicks, 0)
		assert.Equal(t, held, []string{"press", "release", "click"})
	})
	t.Run("calls OnClick on Enter or Space pressed while it has the focus", func(t *testing.T) {
		clicks := 0
		button := &ui.Button{Text: "Go", OnClick: func(*ui.Event) {
			clicks++
		}}
		g, root := start(t, centered(button))

		root.Focus(button)
		g.Step(1)
		g.Press(input.KeyEnter)
		g.Press(input.KeySpace)
		g.Press(input.KeyA)
		assert.Equal(t, clicks, 2)
	})
	t.Run("stops a click with no OnClick", func(t *testing.T) {
		held := heard(t, &ui.Button{Text: "Go"}, input.MouseButtonLeft)

		assert.Equal(t, held, []string{"press", "release"})
	})
}

func TestButton_IsFocusable(t *testing.T) {
	t.Run("true while not disabled", func(t *testing.T) {
		assert.True(t, (&ui.Button{}).IsFocusable())
	})
	t.Run("false while disabled", func(t *testing.T) {
		assert.False(t, (&ui.Button{Disabled: true}).IsFocusable())
	})
}

// heard returns the kinds of the events a listener around the button hears of a click of the mouse
// button over it.
func heard(t *testing.T, button *ui.Button, mouse input.MouseButton) []string {
	t.Helper()
	var held []string
	listener := &ui.Listener{Child: button, OnEvent: func(event *ui.Event) {
		held = append(held, event.Kind.String())
	}}
	g, root := start(t, centered(listener))
	g.Click(mouse, boundsOf(t, g, root, button).Center())

	return held
}
