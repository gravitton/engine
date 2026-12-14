package ui

import (
	"math"
	"unicode/utf8"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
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
	// Disabled is whether the field takes no focus and ignores the keys, drawn in a state of its
	// own.
	Disabled bool
	// OnChange is called with the event that changed the text; nil calls nothing.
	OnChange func(event *Event)
	// Style replaces the text field style of the theme where it is not nil.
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
	caret := style.Font.Measure(t.Text[:t.byteAt(t.caretIn())]).Width
	left := inner.Min.X - max(caret-inner.Width(), 0)
	top := inner.Center().Y - style.Font.LineHeight()/2
	clipped := painter.Style(style.Text.In(state))
	clipped.Clip = t.clipOf(clipped.Clip, inner.Int())

	painter.NineSlice(style.Background.In(state), bounds, painter.Style(draw.Color{}))
	style.Font.Draw(painter.Target(), t.Text, geom.TranslationMatrix(geom.Pt(left, top).Round().XY()), clipped)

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
func (t *TextField) IsFocusable() bool {
	return !t.Disabled
}

// FocusesOnPress reports that a press gives the field the focus, to be typed into.
func (t *TextField) FocusesOnPress() bool {
	return true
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
	caret := style.Font.Measure(t.Text[:t.byteAt(t.caretIn())]).Width
	t.caret = t.nearest(style.Font, event.Cursor.X-inner.Min.X+max(caret-inner.Width(), 0))
}

// insert puts the text in at the caret, after which it moves the caret.
//
//engine:simulation
func (t *TextField) insert(event *Event, typed string) {
	at := t.byteAt(t.caretIn())
	t.Text = t.Text[:at] + typed + t.Text[at:]
	t.caret = t.caretIn() + utf8.RuneCountInString(typed)
	t.change(event)
}

// pressKey acts on the key of the event where it edits the text or moves the caret, and stops it.
//
//engine:simulation
func (t *TextField) pressKey(event *Event) {
	caret, count := t.caretIn(), utf8.RuneCountInString(t.Text)

	switch event.Key {
	case input.KeyBackspace:
		if caret > 0 {
			t.Text = t.Text[:t.byteAt(caret-1)] + t.Text[t.byteAt(caret):]
			t.caret = caret - 1
			t.change(event)
		}
	case input.KeyDelete:
		if caret < count {
			t.Text = t.Text[:t.byteAt(caret)] + t.Text[t.byteAt(caret+1):]
			t.change(event)
		}
	case input.KeyArrowLeft:
		t.caret = max(caret-1, 0)
	case input.KeyArrowRight:
		t.caret = min(caret+1, count)
	case input.KeyHome:
		t.caret = 0
	case input.KeyEnd:
		t.caret = count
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

// caretIn returns the caret kept within the runes of the text, which the game may have changed.
//
//engine:simulation
func (t *TextField) caretIn() int {
	return min(max(t.caret, 0), utf8.RuneCountInString(t.Text))
}

// byteAt returns the index of the byte the rune at the index starts at, the length of the text past
// its last rune.
//
//engine:simulation
func (t *TextField) byteAt(index int) int {
	for at := range t.Text {
		if index == 0 {
			return at
		}
		index--
	}

	return len(t.Text)
}

// clipOf returns the inside of the field within the clip the field is drawn in, an empty box away
// from the origin where they share nothing, and the inside alone for no clip.
func (t *TextField) clipOf(clip, inside geom.Box[int]) geom.Box[int] {
	if clip.IsZero() {
		return inside
	}

	common, ok := clip.ClipBox(inside)
	if !ok {
		return geom.BoxFromMin(inside.Min.AddXY(1, 1), geom.Size[int]{})
	}

	return common
}

// nearest returns the index of the rune whose start lies nearest the offset from the start of the
// text in the font, the count of the runes for the end of the text.
//
//engine:simulation
func (t *TextField) nearest(font text.Font, offset float64) int {
	best, distance := 0, math.Abs(offset)

	index := 0
	for at := range t.Text {
		if gap := math.Abs(offset - font.Measure(t.Text[:at]).Width); gap < distance {
			best, distance = index, gap
		}
		index++
	}

	if math.Abs(offset-font.Measure(t.Text).Width) < distance {
		best = index
	}

	return best
}
