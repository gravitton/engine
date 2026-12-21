package ui

import geom "github.com/gravitton/geometry"

// Grid is children in rows of its columns, row by row from the top left, each column as wide as its
// widest child and each row as tall as its tallest, the spacing between them, and each child placed
// in its cell by the alignment on both axes, its corner on whole points.
type Grid struct {
	// Children are the widgets of the grid, row by row.
	Children []Widget
	// Columns is how many cells a row has; less than one counts as one.
	Columns int
	// Spacing is the space between two columns and between two rows.
	Spacing float64
	// Align is where each child sits in its cell on both axes.
	Align Align
}

// Measure returns the widths of the columns and the heights of the rows, with the spacing between
// them.
//
//engine:simulation
func (g *Grid) Measure(layout *Layout, available geom.Size[float64]) geom.Size[float64] {
	columns, rows := g.shape()
	base := g.reserveLengths(layout, available)
	defer layout.release(base)

	size := geom.Sz(g.spacing(columns), g.spacing(rows))
	for column := range columns {
		size.Width += layout.lengths[base+column]
	}

	for row := range rows {
		size.Height += layout.lengths[base+columns+row]
	}

	return size
}

// Arrange places each child at its size in its cell by the alignment.
//
//engine:simulation
func (g *Grid) Arrange(layout *Layout, bounds geom.Box[float64]) {
	columns, _ := g.shape()
	base := g.reserveLengths(layout, bounds.Size())
	defer layout.release(base)

	var top float64
	for i, child := range g.Children {
		column, row := i%columns, i/columns
		if column == 0 && row > 0 {
			top += layout.lengths[base+columns+row-1] + g.Spacing
		}

		if child == nil {
			continue
		}

		left := float64(float64(column) * g.Spacing)
		for before := range column {
			left += layout.lengths[base+before]
		}

		width, height := layout.lengths[base+column], layout.lengths[base+columns+row]
		size := layout.Measure(child, bounds.Size())
		x, w := g.Align.place(left, width, size.Width)
		y, h := g.Align.place(top, height, size.Height)

		layout.Arrange(child, geom.BoxFromMin(bounds.Min.AddXY(x, y).Round(), geom.Sz(w, h)))
	}
}

// VisitChildren passes visit every child, in order, those that are nil left out.
//
//engine:simulation
func (g *Grid) VisitChildren(visit func(widget Widget)) {
	for _, child := range g.Children {
		if child != nil {
			visit(child)
		}
	}
}

// Draw records nothing: a grid is only where its children are.
func (g *Grid) Draw(*Painter, geom.Box[float64], State) {
}

// shape returns how many columns and rows the children fill.
//
//engine:simulation
func (g *Grid) shape() (int, int) {
	columns := min(max(g.Columns, 1), max(len(g.Children), 1))

	return columns, (len(g.Children) + columns - 1) / columns
}

// spacing returns the spacing between the given number of columns or rows.
//
//engine:simulation
func (g *Grid) spacing(count int) float64 {
	if count < 2 {
		return 0
	}

	return float64(count-1) * g.Spacing
}

// reserveLengths reserves the widths of the columns, then the heights of the rows, in the scratch
// of the layout, and returns the index of the first; the caller releases it.
//
//engine:simulation
func (g *Grid) reserveLengths(layout *Layout, available geom.Size[float64]) int {
	columns, rows := g.shape()
	base := layout.reserve(columns + rows)

	for i, child := range g.Children {
		if child == nil {
			continue
		}

		size := layout.Measure(child, available)
		column, row := base+i%columns, base+columns+i/columns
		layout.lengths[column] = max(layout.lengths[column], size.Width)
		layout.lengths[row] = max(layout.lengths[row], size.Height)
	}

	return base
}
