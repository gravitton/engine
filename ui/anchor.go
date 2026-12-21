package ui

import geom "github.com/gravitton/geometry"

// Anchor places one child within its bounds at the size the child asks for, by an alignment on each
// axis; the zero anchor centers it.
type Anchor struct {
	// Child is the widget placed.
	Child Widget
	// X is where the child sits across the bounds.
	X Align
	// Y is where the child sits down the bounds.
	Y Align
}

// Measure returns the size the child asks for.
//
//engine:simulation
func (a *Anchor) Measure(layout *Layout, available geom.Size[float64]) geom.Size[float64] {
	if a.Child == nil {
		return geom.Size[float64]{}
	}

	return layout.Measure(a.Child, available)
}

// Arrange places the child at its size within the bounds on each axis by its alignment, its
// corner on whole points.
//
//engine:simulation
func (a *Anchor) Arrange(layout *Layout, bounds geom.Box[float64]) {
	if a.Child == nil {
		return
	}

	size := layout.Measure(a.Child, bounds.Size())
	x, width := a.X.place(bounds.Min.X, bounds.Width(), size.Width)
	y, height := a.Y.place(bounds.Min.Y, bounds.Height(), size.Height)

	layout.Arrange(a.Child, geom.BoxFromMin(geom.Pt(x, y).Round(), geom.Sz(width, height)))
}

// VisitChildren passes visit the child, where there is one.
//
//engine:simulation
func (a *Anchor) VisitChildren(visit func(widget Widget)) {
	if a.Child != nil {
		visit(a.Child)
	}
}

// Draw records nothing: an anchor is only where its child is.
func (a *Anchor) Draw(*Painter, geom.Box[float64], State) {
}
