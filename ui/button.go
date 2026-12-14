package ui

import (
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// Button is a line of text on a background, which calls OnClick when it is clicked with the left
// button.
type Button struct {
	// Text is the line drawn on the button.
	Text string
	// Checked is whether the button is toggled on, drawn as pressed; the game flips it.
	Checked bool
	// Disabled is whether the button ignores its clicks, leaving them to the handlers holding it,
	// drawn in a state of its own.
	Disabled bool
	// OnClick is called with the click while the button is not disabled; nil calls nothing.
	OnClick func(event *Event)
	// Style replaces the button style of the theme where it is not nil.
	Style *ButtonStyle
}

// Measure returns the size of the text with the padding around it, at least the insets of the
// background.
//
//engine:simulation
func (b *Button) Measure(layout *Layout, _ geom.Size[float64]) geom.Size[float64] {
	style := b.style(layout.Theme())
	size := style.Font.Measure(b.Text).GrowXY(style.Padding.XY())
	insets := style.Background.Normal.Insets

	return size.AtLeast(geom.Sz(insets.Width(), insets.Height()).Float())
}

// Draw records the background over the bounds and the text centered in them, as they look in the
// state, checked or disabled.
func (b *Button) Draw(painter *Painter, bounds geom.Box[float64], state State) {
	if b.Checked {
		state |= StateChecked
	}
	if b.Disabled {
		state |= StateDisabled
	}

	style := b.style(painter.Theme())
	background := style.Background.In(state)
	color := style.Text.In(state)

	painter.NineSlice(background, bounds, painter.Style(draw.Color{}))
	painter.Text(style.Font, b.Text, bounds, painter.Style(color))
}

// Handle stops every click of the left button, and Enter, Numpad Enter or Space pressed while the
// button has the focus, and calls OnClick with it, while the button is not disabled; a disabled
// button leaves its clicks to the handlers holding it.
//
//engine:simulation
func (b *Button) Handle(event *Event) {
	if b.Disabled || !event.isActivation() {
		return
	}

	event.Stop()

	if b.OnClick != nil {
		b.OnClick(event)
	}
}

// IsFocusable reports whether the button takes the focus: while it is not disabled.
func (b *Button) IsFocusable() bool {
	return !b.Disabled
}

// style returns the style of the button, its own or the theme's.
//
//engine:simulation
func (b *Button) style(theme *Theme) *ButtonStyle {
	if b.Style != nil {
		return b.Style
	}

	return &theme.Button
}
