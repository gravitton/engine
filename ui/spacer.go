package ui

import geom "github.com/gravitton/geometry"

// Spacer is empty space given a share of the length its siblings leave in the Column or the Row
// holding it, by its weight against those of the other spacers and expanded widgets there: what
// pushes the widgets after it to the end. Elsewhere it is nothing.
type Spacer struct {
	// Weight is the share the spacer takes; zero counts as one.
	Weight float64
}

// Measure returns nothing: a spacer asks for no size of its own.
//
//engine:simulation
func (s *Spacer) Measure(*Layout, geom.Size[float64]) geom.Size[float64] {
	return geom.Size[float64]{}
}

// Draw records nothing.
func (s *Spacer) Draw(*Painter, geom.Box[float64], State) {
}

// weight returns the weight of the spacer, one for zero.
//
//engine:simulation
func (s *Spacer) weight() float64 {
	if s.Weight == 0 {
		return 1
	}

	return s.Weight
}
