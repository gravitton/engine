package main

import (
	geom "github.com/gravitton/geometry"
)

const (
	shotRadius = 3
	shotSpeed  = 12
	shotTicks  = 64
)

// shot is a shot flying from the ship until it hits a rock or its ticks run out. Spent is
// whether it hit a rock in this tick.
type shot struct {
	motion
	ticks int
	spent bool
}

// newShot returns a shot from the point at the velocity.
//
//engine:simulation
func newShot(position geom.Point[float64], velocity geom.Vector[float64]) shot {
	return shot{motion: newMotion(position, velocity), ticks: shotTicks}
}

// circle returns the circle the shot hits a rock within.
//
//engine:simulation
func (s *shot) circle() geom.Circle[float64] {
	return geom.Circ(s.position, shotRadius)
}

// isGone reports whether the shot hit a rock or ran out of ticks.
//
//engine:simulation
func (s *shot) isGone() bool {
	return s.spent || s.ticks == 0
}

// advance moves the shot across the world and counts down its ticks.
//
//engine:simulation
func (s *shot) advance() {
	s.move()
	s.ticks--
}
