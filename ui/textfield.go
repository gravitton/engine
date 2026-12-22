package ui

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// caretWidth is the width of the caret, in points.
const caretWidth = 2

// TextField is a line of text the keys edit while it has the focus, which a press gives it with
// the caret at the rune nearest the pointer: the text typed goes in at the caret, Backspace and
// Delete take away the rune before and after it, and the left and right arrows, Home and End move
// it. A text wider than the field slides so the caret stays in view.
type TextField struct {
	// Text is the line edited.
	Text string
	// Width is the width of the field within its padding, in points.
	Width float64
	// Disabled is whether the field ignores the pointer and the keys.
	Disabled bool
	// OnChange is called with the event that changed the text.
	OnChange func(event *Event)
	// Style replaces the text field style of the theme.
	Style *TextFieldStyle

	caret caret
}

// Measure returns the width and the height of a line of the font, with the padding around them.
//
//engine:simulation
func (t *TextField) Measure(layout *Layout, _ geom.Size[float64]) geom.Size[float64] {
	style := t.style(layout.Theme())

	return geom.Sz(t.Width, style.Font.LineHeight()).GrowXY(style.Padding.XY())
}

// Draw records the background over the bounds, the text from the start of them within the padding,
// slid so the caret stays in view, and the caret while the field has the focus, as they look in the
// state or disabled.
func (t *TextField) Draw(painter *Painter, bounds geom.Box[float64], state State) {
	if t.Disabled {
		state |= StateDisabled
	}

	style := t.style(painter.Theme())
	inner := bounds.Inset(style.Padding)
	caret := style.Font.Measure(t.Text[:t.caret.within(t.Text)]).Width
	left := inner.Min.X - max(caret-inner.Width(), 0)
	top := inner.Center().Y - float64(style.Font.LineHeight()/2)
	clipped := painter.StyleWithin(style.Text.In(state), inner)

	painter.NineSlice(style.Background.In(state), bounds, painter.Style(draw.Color{}))
	style.Font.Draw(painter.Target(), t.Text, geom.TopLeft, geom.TranslationMatrix(geom.Pt(left, top).Round().XY()), clipped)

	if state.IsFocused() {
		box := geom.BoxFromMin(geom.Pt(left+caret, top).Round(), geom.Sz(caretWidth, style.Font.LineHeight()))
		clipped.Tint = style.Caret
		engine.FillBox(painter.Target(), box, clipped)
	}
}

// Handle puts the caret at the rune nearest a press of the left button, puts the text typed in at
// the caret, and acts on Backspace, Delete, the left and right arrows, Home and End, stopping them,
// while the field is not disabled; it calls OnChange where the text changed.
//
//engine:simulation
func (t *TextField) Handle(event *Event) {
	if t.Disabled {
		return
	}

	switch event.Kind {
	case EventPress:
		t.press(event)
	case EventText:
		t.change(event, t.caret.insert(t.Text, event.Text.String()))
	case EventKey:
		t.pressKey(event)
	}
}

// IsFocusable reports whether the field takes the focus: while it is not disabled.
//
//engine:simulation
func (t *TextField) IsFocusable() bool {
	return !t.Disabled
}

// IsPressFocusable reports whether a press gives the field the focus: always, to be typed into.
//
//engine:simulation
func (t *TextField) IsPressFocusable() bool {
	return true
}

// Snapshot passes visit the text and the caret.
//
//engine:simulation
func (t *TextField) Snapshot(visit func(pointer any)) {
	visit(&t.Text)
	visit(&t.caret)
}

// style returns the style of the field, its own or the theme's.
//
//engine:simulation
func (t *TextField) style(theme *Theme) *TextFieldStyle {
	if t.Style != nil {
		return t.Style
	}

	return &theme.TextField
}

// press puts the caret at the rune nearest where a press of the left button went down.
//
//engine:simulation
func (t *TextField) press(event *Event) {
	if event.Button != input.MouseButtonLeft {
		return
	}

	style := t.style(event.Theme())
	inner := event.Bounds.Inset(style.Padding)
	width := style.Font.Measure(t.Text[:t.caret.within(t.Text)]).Width
	t.caret = caret(style.nearest(t.Text, event.Cursor.X-inner.Min.X+max(width-inner.Width(), 0)))
}

// pressKey acts on the key of the event where it edits the text or moves the caret, and stops it.
//
//engine:simulation
func (t *TextField) pressKey(event *Event) {
	switch event.Key {
	case input.KeyHome:
		t.caret = 0
	case input.KeyEnd:
		t.caret = caret(len(t.Text))
	default:
		text, ok := t.caret.pressKey(t.Text, event.Key)
		if !ok {
			return
		}
		t.change(event, text)
	}

	event.Stop()
}

// change sets the text and calls OnChange with the event, where the text is a new one.
//
//engine:simulation
func (t *TextField) change(event *Event, text string) {
	if text == t.Text {
		return
	}

	t.Text = text

	if t.OnChange != nil {
		t.OnChange(event)
	}
}
