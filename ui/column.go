package ui

import geom "github.com/gravitton/geometry"

// Column is children one under another from the top of its bounds, in the order given.
type Column struct {
	// Children are the widgets of the column, from the top.
	Children []Widget
	// Spacing is the space between two children.
	Spacing float64
	// Align is where each child sits across the column.
	Align Align
}

// Measure returns the height of the children and the spacing between them, and the widest of them.
//
//engine:simulation
func (c *Column) Measure(layout *Layout, available geom.Size[float64]) geom.Size[float64] {
	return c.flex().measure(layout, available)
}

// Arrange places each child at its height from the top of the bounds, and across them by the
// alignment.
//
//engine:simulation
func (c *Column) Arrange(layout *Layout, bounds geom.Box[float64]) {
	c.flex().arrange(layout, bounds)
}

// VisitChildren passes visit every child, in order, those that are nil left out.
//
//engine:simulation
func (c *Column) VisitChildren(visit func(widget Widget)) {
	for _, child := range c.Children {
		if child != nil {
			visit(child)
		}
	}
}

// Draw records nothing: a column is only where its children are.
func (c *Column) Draw(*Painter, geom.Box[float64], State) {
}

// flex returns the children of the column along the vertical axis.
//
//engine:simulation
func (c *Column) flex() flex {
	return flex{children: c.Children, spacing: c.Spacing, align: c.Align, axis: geom.AxisVertical}
}
