package ui

import geom "github.com/gravitton/geometry"

// Label is a line of text, centered in its bounds.
type Label struct {
	// Text is the line drawn.
	Text string
	// Style replaces the label style of the theme where it is not nil.
	Style *LabelStyle
}

// Measure returns the size of the text.
//
//engine:simulation
func (l *Label) Measure(layout *Layout, _ geom.Size[float64]) geom.Size[float64] {
	return l.style(layout.Theme()).Font.Measure(l.Text)
}

// Draw records the text centered in the bounds.
func (l *Label) Draw(painter *Painter, bounds geom.Box[float64], _ State) {
	style := l.style(painter.Theme())

	painter.Text(style.Font, l.Text, bounds, painter.Style(style.Tint))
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
