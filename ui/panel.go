package ui

import geom "github.com/gravitton/geometry"

// Panel is a background around one child, kept apart from its edges by the padding, which takes the
// pointer over it from what lies under the interface.
type Panel struct {
	// Child is the widget within the panel.
	Child Widget
	// Style replaces the panel style of the theme.
	Style *PanelStyle
}

// Measure returns the size of the child with the padding around it.
//
//engine:simulation
func (p *Panel) Measure(layout *Layout, available geom.Size[float64]) geom.Size[float64] {
	padding := p.style(layout.Theme()).Padding

	if p.Child == nil {
		return padding.Size()
	}

	inside := available.ShrinkXY(padding.XY()).AtLeastZero()

	return layout.Measure(p.Child, inside).GrowXY(padding.XY())
}

// Arrange places the child over the bounds of the panel within the padding.
//
//engine:simulation
func (p *Panel) Arrange(layout *Layout, bounds geom.Box[float64]) {
	if p.Child == nil {
		return
	}

	layout.Arrange(p.Child, bounds.Inset(p.style(layout.Theme()).Padding))
}

// VisitChildren passes visit the child, where there is one.
//
//engine:simulation
func (p *Panel) VisitChildren(visit func(widget Widget)) {
	if p.Child != nil {
		visit(p.Child)
	}
}

// Draw records the background over the bounds.
func (p *Panel) Draw(painter *Painter, bounds geom.Box[float64], _ State) {
	style := p.style(painter.Theme())

	painter.NineSlice(style.Background, bounds, painter.Style(style.Tint))
}

// Handle leaves every event to the handlers holding the panel: a panel is only a handler so the
// pointer over it is over the interface.
//
//engine:simulation
func (p *Panel) Handle(*Event) {
}

// style returns the style of the panel, its own or the theme's.
//
//engine:simulation
func (p *Panel) style(theme *Theme) *PanelStyle {
	if p.Style != nil {
		return p.Style
	}

	return &theme.Panel
}
