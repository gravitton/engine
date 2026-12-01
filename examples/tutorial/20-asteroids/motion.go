package main

import (
	"github.com/gravitton/engine"
	geom "github.com/gravitton/geometry"
)

// motion is how a body moves across the world: position is where the tick moves it, shown where
// it is drawn from, and velocity how far it moves in a tick.
type motion struct {
	shown    engine.Interpolated[geom.Point[float64]]
	position geom.Point[float64]
	velocity geom.Vector[float64]
}

// newMotion returns the motion from the point at the velocity, shown where it starts.
//
//engine:simulation
func newMotion(position geom.Point[float64], velocity geom.Vector[float64]) motion {
	m := motion{position: position, velocity: velocity}
	m.shown.Reset(position)

	return m
}

// move moves the body by its velocity, across an edge of the world too.
//
//engine:simulation
func (m *motion) move() {
	m.position = world.wrap(m.position.Add(m.velocity))
}

// settle shows the body where the tick left it.
//
//engine:simulation
func (m *motion) settle() {
	m.shown.Set(m.position)
}

// positionAt returns the point the body is drawn at at the alpha.
func (m *motion) positionAt(alpha float64) geom.Point[float64] {
	return m.shown.At(alpha, world.lerp)
}
