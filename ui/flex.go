//engine:simulation

package ui

import geom "github.com/gravitton/geometry"

// flex is children one after another along an axis from the start of its bounds, in the order
// given, each placed across the axis by an alignment, its corner on whole points; a nil child is
// left out.
type flex struct {
	children []Widget
	spacing  float64
	align    Align
	axis     geom.Axis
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

// arrange gives each child its length along the axis from the start of the bounds, placed across
// them by the alignment.
func (f flex) arrange(layout *Layout, bounds geom.Box[float64]) {
	var offset float64
	for _, child := range f.children {
		if child == nil {
			continue
		}

		size := layout.Measure(child, bounds.Size())
		along := f.axis.Along(size)
		start, across := f.align.place(0, f.axis.Across(bounds.Size()), f.axis.Across(size))
		corner := bounds.Min.Add(f.axis.Vector(offset, start)).Round()
		layout.Arrange(child, geom.BoxFromMin(corner, f.axis.Size(along, across)))
		offset += along + f.spacing
	}
}
