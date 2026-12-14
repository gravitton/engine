package ui

import geom "github.com/gravitton/geometry"

// Sized is one child given the bounds of the sized, which asks for at least its size: a fixed space
// without a child, or room around a child smaller than the size.
type Sized struct {
	// Child is the widget sized; nil leaves the sized empty.
	Child Widget
	// Size is the least size the sized asks for.
	Size geom.Size[float64]
}

// Measure returns the size the child asks for, at least the size of the sized.
//
//engine:simulation
func (s *Sized) Measure(layout *Layout, available geom.Size[float64]) geom.Size[float64] {
	if s.Child == nil {
		return s.Size
	}

	return layout.Measure(s.Child, available).AtLeast(s.Size)
}

// Arrange gives the child the bounds of the sized.
//
//engine:simulation
func (s *Sized) Arrange(layout *Layout, bounds geom.Box[float64]) {
	if s.Child == nil {
		return
	}

	layout.Arrange(s.Child, bounds)
}

// Draw records nothing: a sized is only where its child is.
func (s *Sized) Draw(*Painter, geom.Box[float64], State) {
}
