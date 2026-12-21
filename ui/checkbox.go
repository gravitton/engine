package ui

import (
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// Checkbox is a box and a line of text beside it, checked and unchecked in turn by a click of the
// left button.
type Checkbox struct {
	// Text is the line drawn beside the box.
	Text string
	// Checked is whether the box is checked, flipped by every click while the checkbox is not
	// disabled.
	Checked bool
	// Disabled is whether the checkbox ignores its clicks and the keys.
	Disabled bool
	// OnChange is called with the click once Checked is flipped.
	OnChange func(event *Event)
	// Style replaces the checkbox style of the theme.
	Style *CheckboxStyle
}

// Measure returns the size of the box and the text beside it, the spacing between them.
//
//engine:simulation
func (c *Checkbox) Measure(layout *Layout, _ geom.Size[float64]) geom.Size[float64] {
	style := c.style(layout.Theme())
	text := style.Font.Measure(c.Text)

	if text.Width == 0 {
		return geom.SzU(style.Size)
	}

	return geom.Sz(style.Size+style.Spacing+text.Width, max(style.Size, text.Height))
}

// Draw records the box at the start of the bounds, centered down them, the mark over it while
// checked, and the text after it, as they look in the state or disabled.
func (c *Checkbox) Draw(painter *Painter, bounds geom.Box[float64], state State) {
	if c.Disabled {
		state |= StateDisabled
	}

	style := c.style(painter.Theme())
	box := geom.BoxFromMin(geom.Pt(bounds.Min.X, bounds.Center().Y-float64(style.Size/2)).Round(), geom.SzU(style.Size))
	text := geom.BoxFromMin(geom.Pt(box.Max.X+style.Spacing, bounds.Min.Y), geom.Sz(style.Font.Measure(c.Text).Width, bounds.Height()))

	painter.NineSlice(style.Box.In(state), box, painter.Style(draw.Color{}))

	if c.Checked {
		painter.NineSlice(style.Mark.In(state), box, painter.Style(draw.Color{}))
	}

	painter.Text(style.Font, c.Text, text, painter.Style(style.Text.In(state)))
}

// Handle flips Checked on every click of the left button, and on Enter, Numpad Enter or Space
// pressed while the checkbox has the focus, stops it and calls OnChange with it, while the checkbox
// is not disabled.
//
//engine:simulation
func (c *Checkbox) Handle(event *Event) {
	if c.Disabled || !event.isActivation() {
		return
	}

	event.Stop()

	c.Checked = !c.Checked

	if c.OnChange != nil {
		c.OnChange(event)
	}
}

// IsFocusable reports whether the checkbox takes the focus: while it is not disabled.
//
//engine:simulation
func (c *Checkbox) IsFocusable() bool {
	return !c.Disabled
}

// Snapshot passes visit whether the box is checked.
//
//engine:simulation
func (c *Checkbox) Snapshot(visit func(pointer any)) {
	visit(&c.Checked)
}

// style returns the style of the checkbox, its own or the theme's.
//
//engine:simulation
func (c *Checkbox) style(theme *Theme) *CheckboxStyle {
	if c.Style != nil {
		return c.Style
	}

	return &theme.Checkbox
}
