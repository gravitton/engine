package ui

import geom "github.com/gravitton/geometry"

// Stack is children one over another, of which it shows the one at Index alone, given the bounds of
// the stack: pages a game switches between. An Index out of range shows none.
type Stack struct {
	// Children are the widgets of the stack.
	Children []Widget
	// Index is the index of the child shown.
	Index int
}

// Measure returns the largest size any child asks for, so the stack keeps its size whichever child
// it shows.
//
//engine:simulation
func (s *Stack) Measure(layout *Layout, available geom.Size[float64]) geom.Size[float64] {
	var size geom.Size[float64]
	for _, child := range s.Children {
		if child == nil {
			continue
		}

		size = size.AtLeast(layout.Measure(child, available))
	}

	return size
}

// Arrange places the child shown over the bounds of the stack, and none of the others, so they
// are neither drawn nor hit.
//
//engine:simulation
func (s *Stack) Arrange(layout *Layout, bounds geom.Box[float64]) {
	shown := s.shown()
	if shown == nil {
		return
	}

	layout.Arrange(shown, bounds)
}

// VisitChildren passes visit every child, in order, those that are nil left out.
//
//engine:simulation
func (s *Stack) VisitChildren(visit func(widget Widget)) {
	for _, child := range s.Children {
		if child != nil {
			visit(child)
		}
	}
}

// Draw records nothing: a stack is only where its children are.
func (s *Stack) Draw(*Painter, geom.Box[float64], State) {
}

// shown returns the child at the index, or nil where the index is out of range.
//
//engine:simulation
func (s *Stack) shown() Widget {
	if s.Index < 0 || s.Index >= len(s.Children) {
		return nil
	}

	return s.Children[s.Index]
}
