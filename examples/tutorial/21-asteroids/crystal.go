//engine:simulation

package main

import (
	geom "github.com/gravitton/geometry"
)

const (
	crystalRadius  = 9
	crystalTicks   = 720
	crystalFading  = 150
	crystalPoints  = 250
	crystalChance  = 3
	crystalSlowing = 0.4
	crystalWidth   = 0.7
)

// crystal is a crystal a rock left where it was shot apart, drifting until the ship collects it
// or its ticks run out.
type crystal struct {
	motion
	ticks int
}

// newCrystal returns a crystal at the point, drifting slower than the velocity of the rock that
// left it.
func newCrystal(position geom.Point[float64], velocity geom.Vector[float64]) crystal {
	return crystal{motion: newMotion(position, velocity.Multiply(crystalSlowing)), ticks: crystalTicks}
}

// circle returns the circle the ship collects the crystal within.
func (c *crystal) circle() geom.Circle[float64] {
	return geom.Circ(c.position, crystalRadius)
}

// advance moves the crystal across the world and counts down its ticks.
func (c *crystal) advance() {
	c.move()
	c.ticks--
}

// isGone reports whether the ship collected the crystal or its ticks ran out.
func (c *crystal) isGone() bool {
	return c.ticks <= 0
}
