package ui

import (
	"math"

	geom "github.com/gravitton/geometry"
)

// Label is text in lines: the lines of its text and, where it wraps, those it breaks them into at
// spaces to fit the width it is given, each placed across its bounds by its alignment, and all of
// them centered down them.
type Label struct {
	// Text is the text drawn, its lines broken by newlines.
	Text string
	// Align is where each line sits across the bounds.
	Align Align
	// Wrap is whether a line too wide for the width the label is given breaks at its spaces, a
	// word wider than that width alone on its line.
	Wrap bool
	// Style replaces the label style of the theme.
	Style *LabelStyle
}

// Measure returns the size of the lines: the widest of them, and the line height times their
// count, a trailing newline starting none.
//
//engine:simulation
func (l *Label) Measure(layout *Layout, available geom.Size[float64]) geom.Size[float64] {
	font := l.style(layout.Theme()).Font

	var size geom.Size[float64]
	for _, line := range font.Lines(l.Text, l.wrapWidth(available.Width)) {
		size.Width = max(size.Width, font.Measure(line).Width)
		size.Height += font.LineHeight()
	}

	return size
}

// Draw records the lines placed across the bounds by the alignment and centered down them, each on
// whole points.
func (l *Label) Draw(painter *Painter, bounds geom.Box[float64], _ State) {
	style := l.style(painter.Theme())
	font := style.Font
	width := l.wrapWidth(bounds.Width())

	count := 0
	for range font.Lines(l.Text, width) {
		count++
	}
	top := bounds.Center().Y - float64(float64(float64(count)*font.LineHeight())/2)

	for _, line := range font.Lines(l.Text, width) {
		size := geom.Sz(font.Measure(line).Width, font.LineHeight())
		left, _ := l.Align.place(bounds.Min.X, bounds.Width(), size.Width)
		painter.Text(font, line, geom.BoxFromMin(geom.Pt(left, top), size), painter.Style(style.Tint))
		top += size.Height
	}
}

// Snapshot passes visit the text.
//
//engine:simulation
func (l *Label) Snapshot(visit func(pointer any)) {
	visit(&l.Text)
}

// style returns the style of the label, its own or the theme's.
//
//engine:simulation
func (l *Label) style(theme *Theme) *LabelStyle {
	if l.Style != nil {
		return l.Style
	}

	return &theme.Label
}

// wrapWidth returns the width the lines break at: the given one where the label wraps, and an
// infinite one where it does not.
//
//engine:simulation
func (l *Label) wrapWidth(width float64) float64 {
	if l.Wrap {
		return width
	}

	return math.Inf(1)
}
