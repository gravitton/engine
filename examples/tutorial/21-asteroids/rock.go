package main

import (
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/random"
	geom "github.com/gravitton/geometry"
)

const (
	rockCorners  = 11
	roughest     = 0.75
	smoothest    = 1.1
	rockBody     = 0.9
	fastestSpin  = 0.03
	splitSlowing = 0.5
)

// tier is the size of a rock: a rock shot apart splits into two of the next tier, and the
// smallest into none.
type tier uint8

const (
	tierLarge tier = iota
	tierMedium
	tierSmall
)

// tiers are the rocks of each tier: their radius, the range of their speed and what shooting one
// scores.
var tiers = [...]struct {
	radius  float64
	slowest float64
	fastest float64
	points  int
}{
	tierLarge:  {56, 0.4, 1.0, 20},
	tierMedium: {30, 0.8, 1.8, 50},
	tierSmall:  {15, 1.4, 2.8, 100},
}

// rock is a rock drifting across the world and turning: its corners are the distance of each corner
// of its outline from its center, a share of its radius. Spent is whether a shot or the ship broke
// it in this tick.
type rock struct {
	motion
	tier    tier
	spin    engine.Interpolated[float64]
	turning float64
	corners [rockCorners]float64
	spent   bool
}

// newRock returns a rock of the tier at the point, drifting with the drift and on a random way at
// a random speed of its tier, its outline and its turning random.
//
//engine:simulation
func newRock(rand *random.Rand, t tier, position geom.Point[float64], drift geom.Vector[float64]) rock {
	direction := geom.Vec(rand.Range(-1, 1), rand.Range(-1, 1)).Normalize()
	speed := rand.Range(tiers[t].slowest, tiers[t].fastest)

	r := rock{motion: newMotion(position, drift.Add(direction.Multiply(speed))), tier: t, turning: rand.Range(-fastestSpin, fastestSpin)}
	for i := range r.corners {
		r.corners[i] = rand.Range(roughest, smoothest)
	}
	r.spin.Reset(rand.Range(0, 2*math.Pi))

	return r
}

// radius returns the radius of the rock's tier, the size its outline is drawn at.
//
//engine:simulation
func (r *rock) radius() float64 {
	return tiers[r.tier].radius
}

// circle returns the circle the rock meets other bodies within, inside the corners of its outline.
//
//engine:simulation
func (r *rock) circle() geom.Circle[float64] {
	return geom.Circ(r.position, rockBody*r.radius())
}

// mass returns the weight of the rock in a bounce, its area.
//
//engine:simulation
func (r *rock) mass() float64 {
	radius := r.radius()

	return radius * radius
}

// isGone reports whether a shot or the ship broke the rock in this tick.
//
//engine:simulation
func (r *rock) isGone() bool {
	return r.spent
}

// advance moves the rock across the world and turns it.
//
//engine:simulation
func (r *rock) advance() {
	r.move()
	r.spin.Set(r.spin.Current() + r.turning)
}

// split returns the two rocks of the next tier the rock splits into, at either side of it and
// slower than it, and false for a rock of the smallest tier, which splits into none.
//
//engine:simulation
func (r *rock) split(rand *random.Rand) ([2]rock, bool) {
	if r.tier == tierSmall {
		return [2]rock{}, false
	}

	child := r.tier + 1
	apart := geom.Vec(rand.Range(-1, 1), rand.Range(-1, 1)).Normalize().Multiply(tiers[child].radius)
	drift := r.velocity.Multiply(splitSlowing)

	return [2]rock{
		newRock(rand, child, world.wrap(r.position.Add(apart)), drift),
		newRock(rand, child, world.wrap(r.position.Add(apart.Negate())), drift),
	}, true
}

// angleAt returns the angle the rock is drawn turned by at the alpha.
func (r *rock) angleAt(alpha float64) float64 {
	return r.spin.At(alpha, geom.Lerp[float64])
}

// outline adds the outline of the rock to the path, about the origin at a radius of one.
func (r *rock) outline(path *draw.Path) {
	for i, corner := range r.corners {
		sin, cos := math.Sincos(float64(i) * 2 * math.Pi / rockCorners)
		path.PointXY(cos*corner, sin*corner)
	}
	path.Close()
}
