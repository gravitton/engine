package ui

import geom "github.com/gravitton/geometry"

// Expanded is one child given a share of the length the siblings of the expanded leave in the
// Column or the Row holding it, by its weight against those of the other expanded widgets and
// spacers there, and across it what its child asks for. Elsewhere it is its child alone.
type Expanded struct {
	// Child is the widget expanded.
	Child Widget
	// Weight is the share the expanded takes; zero counts as one.
	Weight float64
}

// Measure returns the size the child asks for, or nothing without a child.
//
//engine:simulation
func (e *Expanded) Measure(layout *Layout, available geom.Size[float64]) geom.Size[float64] {
	if e.Child == nil {
		return geom.Size[float64]{}
	}

	return layout.Measure(e.Child, available)
}

// Arrange places the child over the bounds of the expanded.
//
//engine:simulation
func (e *Expanded) Arrange(layout *Layout, bounds geom.Box[float64]) {
	if e.Child == nil {
		return
	}

	layout.Arrange(e.Child, bounds)
}

// VisitChildren passes visit the child, where there is one.
//
//engine:simulation
func (e *Expanded) VisitChildren(visit func(widget Widget)) {
	if e.Child != nil {
		visit(e.Child)
	}
}

// Draw records nothing: an expanded is only where its child is.
func (e *Expanded) Draw(*Painter, geom.Box[float64], State) {
}

// weight returns the weight of the expanded, one for zero.
//
//engine:simulation
func (e *Expanded) weight() float64 {
	if e.Weight == 0 {
		return 1
	}

	return e.Weight
}
