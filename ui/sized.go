package ui

import geom "github.com/gravitton/geometry"

// Sized is one child given the bounds of the sized, which is exactly its size on each axis where
// that is positive, offering the child no more, and what the child asks for on an axis of zero: a
// fixed space without a child, a strut that sets the width of a column or the height of a row it
// sits in, or the width a wrapped label breaks its lines at.
type Sized struct {
	// Child is the widget sized.
	Child Widget
	// Size is the size of the sized on each axis where it is positive.
	Size geom.Size[float64]
}

// Gap returns an empty sized of the size on both axes: a gap of that length along the row or the
// column it sits in, which also makes the column that wide or the row that tall where its siblings
// ask for less.
func Gap(size float64) *Sized {
	return &Sized{Size: geom.SzU(size)}
}

// Measure returns the size on each axis where it is positive, and the size the child asks for
// within it on the others, nothing there without a child.
//
//engine:simulation
func (s *Sized) Measure(layout *Layout, available geom.Size[float64]) geom.Size[float64] {
	offered := geom.Sz(s.fixed(s.Size.Width, available.Width), s.fixed(s.Size.Height, available.Height))

	var size geom.Size[float64]
	if s.Child != nil {
		size = layout.Measure(s.Child, offered)
	}

	return geom.Sz(s.fixed(s.Size.Width, size.Width), s.fixed(s.Size.Height, size.Height))
}

// Arrange places the child over the bounds of the sized.
//
//engine:simulation
func (s *Sized) Arrange(layout *Layout, bounds geom.Box[float64]) {
	if s.Child == nil {
		return
	}

	layout.Arrange(s.Child, bounds)
}

// VisitChildren passes visit the child, where there is one.
//
//engine:simulation
func (s *Sized) VisitChildren(visit func(widget Widget)) {
	if s.Child != nil {
		visit(s.Child)
	}
}

// Draw records nothing: a sized is only where its child is.
func (s *Sized) Draw(*Painter, geom.Box[float64], State) {
}

// fixed returns the length of the size on an axis where it is positive, and the other length
// otherwise.
//
//engine:simulation
func (s *Sized) fixed(length, other float64) float64 {
	if length > 0 {
		return length
	}

	return other
}
