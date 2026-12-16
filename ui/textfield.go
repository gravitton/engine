package ui

import (
	"math"
	"unicode/utf8"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/snapshot"
	"github.com/gravitton/engine/text"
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

	caret int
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
	caret := style.Font.Measure(t.Text[:t.caretIn()]).Width
	left := inner.Min.X - max(caret-inner.Width(), 0)
	top := inner.Center().Y - float64(style.Font.LineHeight()/2)
	clipped := painter.StyleWithin(style.Text.In(state), inner)

	painter.NineSlice(style.Background.In(state), bounds, painter.Style(draw.Color{}))
	style.Font.Draw(painter.Target(), t.Text, geom.TopLeft, geom.TranslationMatrix(geom.Pt(left, top).Round().XY()), clipped)

	if state.IsFocused() {
		box := geom.BoxFromMin(geom.Pt(left+caret, top).Round(), geom.Sz(caretWidth, style.Font.LineHeight()))
		clipped.Tint = style.Caret
		painter.Target().Draw(draw.UnitSprite(), box.Matrix(), clipped)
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
		t.insert(event, event.Text.String())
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

// Snapshot passes the stream the text and the caret.
//
//engine:simulation
func (t *TextField) Snapshot(stream *snapshot.Stream) {
	stream.Text(&t.Text)
	stream.Value(&t.caret)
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
	caret := style.Font.Measure(t.Text[:t.caretIn()]).Width
	t.caret = t.nearest(style.Font, event.Cursor.X-inner.Min.X+max(caret-inner.Width(), 0))
}

// insert puts the text in at the caret, after which it moves the caret.
//
//engine:simulation
func (t *TextField) insert(event *Event, typed string) {
	at := t.caretIn()
	t.Text = t.Text[:at] + typed + t.Text[at:]
	t.caret = at + len(typed)
	t.change(event)
}

// pressKey acts on the key of the event where it edits the text or moves the caret, and stops it.
//
//engine:simulation
func (t *TextField) pressKey(event *Event) {
	caret := t.caretIn()

	switch event.Key {
	case input.KeyBackspace:
		if caret > 0 {
			_, size := utf8.DecodeLastRuneInString(t.Text[:caret])
			t.Text = t.Text[:caret-size] + t.Text[caret:]
			t.caret = caret - size
			t.change(event)
		}
	case input.KeyDelete:
		if caret < len(t.Text) {
			_, size := utf8.DecodeRuneInString(t.Text[caret:])
			t.Text = t.Text[:caret] + t.Text[caret+size:]
			t.change(event)
		}
	case input.KeyArrowLeft:
		_, size := utf8.DecodeLastRuneInString(t.Text[:caret])
		t.caret = caret - size
	case input.KeyArrowRight:
		_, size := utf8.DecodeRuneInString(t.Text[caret:])
		t.caret = caret + size
	case input.KeyHome:
		t.caret = 0
	case input.KeyEnd:
		t.caret = len(t.Text)
	default:
		return
	}

	event.Stop()
}

// change calls OnChange with the event, where it is set.
//
//engine:simulation
func (t *TextField) change(event *Event) {
	if t.OnChange != nil {
		t.OnChange(event)
	}
}

// caretIn returns the caret kept within the text, which the game may have changed, at the start of
// the rune it lies in.
//
//engine:simulation
func (t *TextField) caretIn() int {
	caret := min(max(t.caret, 0), len(t.Text))
	for caret > 0 && caret < len(t.Text) && !utf8.RuneStart(t.Text[caret]) {
		caret--
	}

	return caret
}

// nearest returns the index of the byte of the rune whose start lies nearest the offset from the
// start of the text in the font, the length of the text for its end.
//
//engine:simulation
func (t *TextField) nearest(font text.Font, offset float64) int {
	best, distance := 0, math.Abs(offset)
	for at := range t.Text {
		if gap := math.Abs(offset - font.Measure(t.Text[:at]).Width); gap < distance {
			best, distance = at, gap
		}
	}

	if math.Abs(offset-font.Measure(t.Text).Width) < distance {
		best = len(t.Text)
	}

	return best
}
