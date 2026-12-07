package main

import (
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

const (
	shipRadius   = 12
	thrust       = 0.14
	drag         = 0.99
	topSpeed     = 8
	fireTicks    = 7
	downTicks    = 90
	shieldTicks  = 150
	burstRadius  = 60
	shieldRadius = 22
)

// A turn of the ship is a rotation whose cosine and sine are exact fractions, the a² - b² and 2ab
// over a² + b² of a = 24 and b = 1, about 4.8°: a tick turns the ship by products alone, which
// every machine rounds alike, where a sine or a cosine may differ in its last bit.
const (
	turnCosine = 575.0 / 577
	turnSine   = 48.0 / 577
)

// upward is the heading of a ship that starts or flies again.
var upward = geom.Vec(0.0, -1.0)

// ship is the player's ship, turning, thrusting and firing on the actions. Heading is the unit
// vector it points along, turned where it is drawn from. Down is the ticks left until it flies
// again after a rock hit it, shielded those left in which no rock can, and cooldown those left
// until it fires again.
type ship struct {
	motion
	turned    engine.Interpolated[geom.Vector[float64]]
	heading   geom.Vector[float64]
	thrusting bool
	cooldown  int
	down      int
	shielded  int
}

// newShip returns a ship at rest at the point, pointing up, shielded.
//
//engine:simulation
func newShip(position geom.Point[float64]) ship {
	s := ship{motion: newMotion(position, geom.Vector[float64]{}), heading: upward, shielded: shieldTicks}
	s.turned.Reset(s.heading)

	return s
}

// isFlying reports whether the ship is in play, not down after a hit.
//
//engine:simulation
func (s *ship) isFlying() bool {
	return s.down == 0
}

// circle returns the circle a rock hits the ship within.
//
//engine:simulation
func (s *ship) circle() geom.Circle[float64] {
	return geom.Circ(s.position, shipRadius)
}

// nose returns the point of the ship a shot leaves from.
//
//engine:simulation
func (s *ship) nose() geom.Point[float64] {
	return s.position.Add(s.heading.Multiply(shipRadius))
}

// turn turns the ship by a step clockwise for a positive sign and counterclockwise for a negative
// one, and keeps its heading a unit vector.
//
//engine:simulation
func (s *ship) turn(sign float64) {
	sine, h := sign*turnSine, s.heading
	h = geom.Vec(float64(turnCosine*h.X)-float64(sine*h.Y), float64(sine*h.X)+float64(turnCosine*h.Y))
	length := math.Sqrt(float64(h.X*h.X) + float64(h.Y*h.Y))

	s.heading = geom.Vec(h.X/length, h.Y/length)
}

// advance thrusts the ship where the player does, slows it by the drag up to the top speed, and
// moves it across the world.
//
//engine:simulation
func (s *ship) advance(thrusting bool) {
	s.thrusting = thrusting && s.isFlying()
	if s.thrusting {
		s.velocity = s.velocity.Add(s.heading.Multiply(thrust))
	}

	s.velocity = s.velocity.Multiply(drag)
	if speed := s.velocity.LengthSquared(); speed > topSpeed*topSpeed {
		s.velocity = s.velocity.Multiply(topSpeed / math.Sqrt(speed))
	}

	s.move()
	s.cooldown = max(0, s.cooldown-1)
	s.shielded = max(0, s.shielded-1)
}

// hit takes the ship out of play where it was, at rest.
//
//engine:simulation
func (s *ship) hit() {
	s.down, s.velocity, s.thrusting = downTicks, geom.Vector[float64]{}, false
}

// recover counts down the ticks the ship is down, and reports whether it flies again in this
// one, shielded.
//
//engine:simulation
func (s *ship) recover() bool {
	if s.down == 0 {
		return false
	}

	s.down--
	if s.down > 0 {
		return false
	}

	s.shielded = shieldTicks
	s.heading = upward
	s.turned.Reset(s.heading)

	return true
}

// settle shows the ship where the tick left it, turned as it left it.
//
//engine:simulation
func (s *ship) settle() {
	s.motion.settle()
	s.turned.Set(s.heading)
}

// angleAt returns the angle the ship is drawn turned by at the alpha.
func (s *ship) angleAt(alpha float64) float64 {
	return s.turned.At(alpha, geom.Vector[float64].Lerp).Angle()
}

// outline adds the hull of the ship to the path, pointing along X from the origin.
func (s *ship) outline(path *draw.Path) {
	path.PointXY(16, 0)
	path.PointXY(-11, -10)
	path.PointXY(-6, 0)
	path.PointXY(-11, 10)
	path.Close()
}

// flame adds the flame of the ship to the path where it thrusts, beside its outline, flickering
// with the ticks played.
func (s *ship) flame(path *draw.Path, ticks int) {
	if !s.thrusting || ticks%4 == 3 {
		return
	}

	path.PointXY(-8, -5)
	path.PointXY(-20-float64(ticks%3*3), 0)
	path.PointXY(-8, 5)
	path.Close()
}
