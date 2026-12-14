package ui

import geom "github.com/gravitton/geometry"

// Stack is children one over another, of which it shows the one at Index alone, given the bounds of
// the stack: pages a game switches between. An Index out of range shows none.
type Stack struct {
	// Children are the widgets of the stack; a nil child is shown as nothing.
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

// Arrange gives the child shown the bounds of the stack, and the others nothing, so they are
// neither drawn nor hit.
//
//engine:simulation
func (s *Stack) Arrange(layout *Layout, bounds geom.Box[float64]) {
	shown := s.shown()
	if shown == nil {
		return
	}

	layout.Arrange(shown, bounds)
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
