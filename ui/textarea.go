package ui

import (
	"math"
	"unicode/utf8"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/snapshot"
	geom "github.com/gravitton/geometry"
)

// TextArea is lines of text the keys edit while it has the focus, which a press gives it with the
// caret at the rune nearest the pointer, in the style of a text field. The lines wrap at the width
// of the area; the text typed goes in at the caret, Enter breaks the line there, Backspace and
// Delete take away the rune before and after it, the left and right arrows move it a rune, Home and
// End to the ends of its line, and the up and down arrows a line, past the first and the last of
// which they move the focus. The wheel over the area scrolls its lines, by the step of the scroll
// style of the theme a notch, leaving the wheel at either end to the handlers holding it, and they
// scroll as the caret moves so its line is in view.
type TextArea struct {
	// Text is the text edited, its lines broken by newlines.
	Text string
	// Size is the size of the area within its padding, in points.
	Size geom.Size[float64]
	// Disabled is whether the area ignores the pointer and the keys.
	Disabled bool
	// OnChange is called with the event that changed the text.
	OnChange func(event *Event)
	// Style replaces the text field style of the theme.
	Style *TextFieldStyle

	caret  int
	offset float64
}

// Measure returns the size with the padding around it.
//
//engine:simulation
func (t *TextArea) Measure(layout *Layout, _ geom.Size[float64]) geom.Size[float64] {
	return t.Size.GrowXY(t.style(layout.Theme()).Padding.XY())
}

// Draw records the background over the bounds, the lines from the top of them within the padding,
// scrolled up, and the caret while the area has the focus, as they look in the state or disabled.
func (t *TextArea) Draw(painter *Painter, bounds geom.Box[float64], state State) {
	if t.Disabled {
		state |= StateDisabled
	}

	style := t.style(painter.Theme())
	inner := bounds.Inset(style.Padding)
	height := style.Font.LineHeight()
	row, column := t.place(style, inner.Width())
	top := inner.Min.Y - t.clamp(style, inner, t.offset)
	clipped := painter.StyleWithin(style.Text.In(state), inner)

	painter.NineSlice(style.Background.In(state), bounds, painter.Style(draw.Color{}))

	index := 0
	for _, line := range style.Font.Lines(t.Text, inner.Width()) {
		y := top + float64(float64(index)*height)
		style.Font.Draw(painter.Target(), line, geom.TopLeft, geom.TranslationMatrix(geom.Pt(inner.Min.X, y).Round().XY()), clipped)
		index++
	}

	if state.IsFocused() {
		y := top + float64(float64(row)*height)
		box := geom.BoxFromMin(geom.Pt(inner.Min.X+column, y).Round(), geom.Sz(caretWidth, height))
		clipped.Tint = style.Caret
		painter.Target().Draw(draw.UnitSprite(), box.Matrix(), clipped)
	}
}

// Handle puts the caret at the rune nearest a press of the left button, puts the text typed in at
// the caret, acts on the keys that edit the text or move the caret, stopping them, and scrolls the
// lines by the wheel, stopping it where they moved, while the area is not disabled; it calls
// OnChange where the text changed.
//
//engine:simulation
func (t *TextArea) Handle(event *Event) {
	if t.Disabled {
		return
	}

	switch event.Kind {
	case EventPress:
		t.press(event)
		t.reveal(event)
	case EventText:
		t.insert(event, event.Text.String())
		t.reveal(event)
	case EventKey:
		t.pressKey(event)
		t.reveal(event)
	case EventScroll:
		t.scroll(event)
	}
}

// IsFocusable reports whether the area takes the focus: while it is not disabled.
//
//engine:simulation
func (t *TextArea) IsFocusable() bool {
	return !t.Disabled
}

// IsPressFocusable reports whether a press gives the area the focus: always, to be typed into.
//
//engine:simulation
func (t *TextArea) IsPressFocusable() bool {
	return true
}

// Snapshot passes the stream the text, the caret and how far the lines are scrolled.
//
//engine:simulation
func (t *TextArea) Snapshot(stream *snapshot.Stream) {
	stream.Text(&t.Text)
	stream.Value(&t.caret)
	stream.Value(&t.offset)
}

// style returns the style of the area, its own or the text field style of the theme.
//
//engine:simulation
func (t *TextArea) style(theme *Theme) *TextFieldStyle {
	if t.Style != nil {
		return t.Style
	}

	return &theme.TextField
}

// press puts the caret at the rune nearest where a press of the left button went down.
//
//engine:simulation
func (t *TextArea) press(event *Event) {
	if event.Button != input.MouseButtonLeft {
		return
	}

	style := t.style(event.Theme())
	inner := event.Bounds.Inset(style.Padding)
	scrolled := t.clamp(style, inner, t.offset)
	target := int(math.Floor((event.Cursor.Y - inner.Min.Y + scrolled) / style.Font.LineHeight()))
	t.caret = t.at(style, inner.Width(), max(target, 0), event.Cursor.X-inner.Min.X)
}

// insert puts the text in at the caret, after which it moves the caret.
//
//engine:simulation
func (t *TextArea) insert(event *Event, typed string) {
	at := t.caretIn()
	t.Text = t.Text[:at] + typed + t.Text[at:]
	t.caret = at + len(typed)
	t.change(event)
}

// pressKey acts on the key of the event where it edits the text or moves the caret, and stops it.
//
//engine:simulation
func (t *TextArea) pressKey(event *Event) {
	style := t.style(event.Theme())
	width := event.Bounds.Inset(style.Padding).Width()
	caret := t.caretIn()
	row, column := t.place(style, width)

	switch event.Key {
	case input.KeyEnter, input.KeyNumpadEnter:
		t.insert(event, "\n")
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
		t.caret = t.at(style, width, row, 0)
	case input.KeyEnd:
		t.caret = t.at(style, width, row, math.Inf(1))
	case input.KeyArrowUp:
		if row == 0 {
			return
		}
		t.caret = t.at(style, width, row-1, column)
	case input.KeyArrowDown:
		if row == t.lines(style, width)-1 {
			return
		}
		t.caret = t.at(style, width, row+1, column)
	default:
		return
	}

	event.Stop()
}

// scroll scrolls the lines by the wheel of the event, a step of the scroll style of the theme a
// notch, and stops it where they moved.
//
//engine:simulation
func (t *TextArea) scroll(event *Event) {
	style := t.style(event.Theme())
	step := event.Theme().Scroll.Step
	offset := t.clamp(style, event.Bounds.Inset(style.Padding), t.offset-float64(event.Wheel.Y*step))
	if offset == t.offset {
		return
	}

	event.Stop()
	t.offset = offset
}

// reveal scrolls the lines the least that brings the line of the caret into view, its top where
// the line is taller than the area.
//
//engine:simulation
func (t *TextArea) reveal(event *Event) {
	style := t.style(event.Theme())
	inner := event.Bounds.Inset(style.Padding)
	height := style.Font.LineHeight()
	row, _ := t.place(style, inner.Width())
	top := float64(float64(row) * height)

	t.offset = t.clamp(style, inner, min(max(t.offset, top+height-inner.Height()), top))
}

// clamp returns the offset kept between nothing and how far the lines pass the inside of the area,
// in the style.
//
//engine:simulation
func (t *TextArea) clamp(style *TextFieldStyle, inner geom.Box[float64], offset float64) float64 {
	extent := float64(float64(t.lines(style, inner.Width())) * style.Font.LineHeight())

	return min(max(offset, 0), max(extent-inner.Height(), 0))
}

// change calls OnChange with the event, where it is set.
//
//engine:simulation
func (t *TextArea) change(event *Event) {
	if t.OnChange != nil {
		t.OnChange(event)
	}
}

// caretIn returns the caret kept within the text, which the game may have changed, at the start of
// the rune it lies in.
//
//engine:simulation
func (t *TextArea) caretIn() int {
	caret := min(max(t.caret, 0), len(t.Text))
	for caret > 0 && caret < len(t.Text) && !utf8.RuneStart(t.Text[caret]) {
		caret--
	}

	return caret
}

// place returns the line the caret lies on, counted from the top, and how far into it, in the
// style for the width; a caret in the spaces dropped where a line breaks lies at its end, and the
// caret after a trailing newline at the start of a line of its own.
//
//engine:simulation
func (t *TextArea) place(style *TextFieldStyle, width float64) (int, float64) {
	caret := t.caretIn()
	row, column, index := 0, 0.0, 0
	for start, line := range style.Font.Lines(t.Text, width) {
		if start > caret {
			break
		}

		row, column = index, style.Font.Measure(line[:min(caret-start, len(line))]).Width
		index++
	}

	if caret == len(t.Text) && caret > 0 && t.Text[caret-1] == '\n' {
		return index, 0
	}

	return row, column
}

// lines returns how many lines the text breaks into in the style for the width, a trailing newline
// starting one of its own to type into.
//
//engine:simulation
func (t *TextArea) lines(style *TextFieldStyle, width float64) int {
	count := 0
	for range style.Font.Lines(t.Text, width) {
		count++
	}
	if count == 0 || t.Text[len(t.Text)-1] == '\n' {
		count++
	}

	return count
}

// at returns the index of the byte of the rune nearest the offset into the line of the row, counted
// from the top, in the style for the width: the end of the text past its last line.
//
//engine:simulation
func (t *TextArea) at(style *TextFieldStyle, width float64, row int, offset float64) int {
	index := 0
	for start, line := range style.Font.Lines(t.Text, width) {
		if index == row {
			return start + t.nearest(style, line, offset)
		}
		index++
	}

	return len(t.Text)
}

// nearest returns the index of the byte of the rune of the line whose start lies nearest the
// offset, the length of the line for its end and for any offset past it.
//
//engine:simulation
func (t *TextArea) nearest(style *TextFieldStyle, line string, offset float64) int {
	width := style.Font.Measure(line).Width
	if offset >= width {
		return len(line)
	}

	best, distance := 0, math.Abs(offset)
	for at := range line {
		if gap := math.Abs(offset - style.Font.Measure(line[:at]).Width); gap < distance {
			best, distance = at, gap
		}
	}

	if width-offset < distance {
		best = len(line)
	}

	return best
}
