//engine:simulation

package ui

import geom "github.com/gravitton/geometry"

// flex is children one after another along an axis from the start of its bounds, in the order
// given, each placed across the axis by an alignment, its corner on whole points; a nil child is
// left out, and a grower shares what length the others leave by its weight.
type flex struct {
	children []Widget
	spacing  float64
	align    Align
	axis     geom.Axis
}

// grower is a child of a column or a row that takes a share of the length its siblings leave.
type grower interface {
	// weight returns the share of the leftover length the child takes, against those of the other
	// growers.
	weight() float64
}

// measure returns the length of the children and the spacing between them along the axis, and the
// longest of them across it.
func (f flex) measure(layout *Layout, available geom.Size[float64]) geom.Size[float64] {
	var along, across float64
	var count int
	for _, child := range f.children {
		if child == nil {
			continue
		}

		if count > 0 {
			along += f.spacing
		}

		size := layout.Measure(child, available)
		along += f.axis.Along(size)
		across = max(across, f.axis.Across(size))
		count++
	}

	return f.axis.Size(along, across)
}

// arrange places each child at its length along the axis from the start of the bounds, a grower at
// its share of what the others leave, and across them by the alignment.
func (f flex) arrange(layout *Layout, bounds geom.Box[float64]) {
	leftover, weights := f.leftover(layout, bounds.Size())

	var offset float64
	for _, child := range f.children {
		if child == nil {
			continue
		}

		size := layout.Measure(child, bounds.Size())
		along := f.axis.Along(size)
		if grower, ok := child.(grower); ok {
			along = float64(leftover*grower.weight()) / weights
		}

		start, across := f.align.place(0, f.axis.Across(bounds.Size()), f.axis.Across(size))
		corner := bounds.Min.Add(f.axis.Vector(offset, start)).Round()

		layout.Arrange(child, geom.BoxFromMin(corner, f.axis.Size(along, across)))
		offset += along + f.spacing
	}
}

// leftover returns the length along the axis the children that are no growers and the spacing leave
// of the available size, none where they pass it, and the sum of the weights of the growers.
func (f flex) leftover(layout *Layout, available geom.Size[float64]) (float64, float64) {
	length := f.axis.Along(available)
	var weights float64
	var count int
	for _, child := range f.children {
		if child == nil {
			continue
		}

		if count > 0 {
			length -= f.spacing
		}
		count++

		if grower, ok := child.(grower); ok {
			weights += grower.weight()
			continue
		}

		length -= f.axis.Along(layout.Measure(child, available))
	}

	return max(length, 0), weights
}
