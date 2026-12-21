package ui

import geom "github.com/gravitton/geometry"

// Row is children one beside another from the left of its bounds, in the order given.
type Row struct {
	// Children are the widgets of the row, from the left.
	Children []Widget
	// Spacing is the space between two children.
	Spacing float64
	// Align is where each child sits down the row.
	Align Align
}

// Measure returns the width of the children and the spacing between them, and the tallest of them.
//
//engine:simulation
func (r *Row) Measure(layout *Layout, available geom.Size[float64]) geom.Size[float64] {
	return r.flex().measure(layout, available)
}

// Arrange places each child at its width from the left of the bounds, and down them by the
// alignment.
//
//engine:simulation
func (r *Row) Arrange(layout *Layout, bounds geom.Box[float64]) {
	r.flex().arrange(layout, bounds)
}

// VisitChildren passes visit every child, in order, those that are nil left out.
//
//engine:simulation
func (r *Row) VisitChildren(visit func(widget Widget)) {
	for _, child := range r.Children {
		if child != nil {
			visit(child)
		}
	}
}

// Draw records nothing: a row is only where its children are.
func (r *Row) Draw(*Painter, geom.Box[float64], State) {
}

// flex returns the children of the row along the horizontal axis.
//
//engine:simulation
func (r *Row) flex() flex {
	return flex{children: r.Children, spacing: r.Spacing, align: r.Align, axis: geom.AxisHorizontal}
}
