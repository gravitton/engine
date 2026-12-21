package ui

import geom "github.com/gravitton/geometry"

// Overlay is children one over another, each given the bounds of the overlay and drawn after the
// one before it, so the last is on top and hit first: badges anchored over a picture.
type Overlay struct {
	// Children are the widgets of the overlay, from the bottom.
	Children []Widget
}

// Measure returns the largest size any child asks for.
//
//engine:simulation
func (o *Overlay) Measure(layout *Layout, available geom.Size[float64]) geom.Size[float64] {
	var size geom.Size[float64]
	for _, child := range o.Children {
		if child == nil {
			continue
		}

		size = size.AtLeast(layout.Measure(child, available))
	}

	return size
}

// Arrange places every child over the bounds of the overlay.
//
//engine:simulation
func (o *Overlay) Arrange(layout *Layout, bounds geom.Box[float64]) {
	for _, child := range o.Children {
		if child == nil {
			continue
		}

		layout.Arrange(child, bounds)
	}
}

// VisitChildren passes visit every child, in order, those that are nil left out.
//
//engine:simulation
func (o *Overlay) VisitChildren(visit func(widget Widget)) {
	for _, child := range o.Children {
		if child != nil {
			visit(child)
		}
	}
}

// Draw records nothing: an overlay is only where its children are.
func (o *Overlay) Draw(*Painter, geom.Box[float64], State) {
}
