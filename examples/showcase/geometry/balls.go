package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/clock"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// tintTicks is how many ticks a ball stays tinted after it last touched something.
const tintTicks = 12

// ball is a circle moving at a velocity, in units of the world a tick, and drawn between where it
// was and is: at is where the tick moves it, shown where it is drawn from, and tinted the ticks it
// stays tinted for.
type ball struct {
	shown    clock.Interpolated[geom.Point[float64]]
	at       geom.Point[float64]
	radius   float64
	velocity geom.Vector[float64]
	tinted   int
}

// newBalls returns the balls at their start.
func newBalls() []ball {
	return []ball{
		newBall(geom.Pt(-60.0, -20.0), 16, geom.Vec(3.1, 1.7)),
		newBall(geom.Pt(160.0, 20.0), 22, geom.Vec(-2.3, 2.6)),
		newBall(geom.Pt(-380.0, -40.0), 12, geom.Vec(2.0, -3.2)),
	}
}

// newBall returns the ball of the radius at the point, moving at the velocity.
func newBall(at geom.Point[float64], radius float64, velocity geom.Vector[float64]) ball {
	b := ball{at: at, radius: radius, velocity: velocity}
	b.shown.Reset(at)

	return b
}

// circle returns the circle of the ball where the tick moved it.
func (b *ball) circle() geom.Circle[float64] {
	return geom.Circ(b.at, b.radius)
}

// circleAt returns the circle of the ball where it is drawn at the alpha.
func (b *ball) circleAt(alpha float64) geom.Circle[float64] {
	return geom.Circ(b.shown.At(alpha, geom.Point[float64].Lerp), b.radius)
}

// offsetAt returns how far the ball is drawn at the alpha from where the tick moved it.
func (b *ball) offsetAt(alpha float64) geom.Vector[float64] {
	return b.shown.At(alpha, geom.Point[float64].Lerp).Subtract(b.at)
}

// advance moves the ball by its velocity, keeping it in the field by turning it back off an edge it
// passed, and lets its tint fade by a tick.
func (b *ball) advance() {
	b.at = b.at.Add(b.velocity)
	b.tinted = max(b.tinted-1, 0)

	inside := bounds.Shrink(2 * b.radius)
	if b.at.X < inside.Min.X || b.at.X > inside.Max.X {
		b.velocity.X = -b.velocity.X
	}
	if b.at.Y < inside.Min.Y || b.at.Y > inside.Max.Y {
		b.velocity.Y = -b.velocity.Y
	}
	b.at = inside.Nearest(b.at)
}

// touch is a contact of a ball with a shape or another ball, at the index of the ball it moves
// with where it is drawn.
type touch struct {
	contact geom.Contact[float64]
	ball    int
}

// moveBalls moves every ball, then parts it from the shapes of the field and the balls from each
// other, keeping the touches, and stores where each ball ends the tick.
func (s *scene) moveBalls() {
	s.touches = s.touches[:0]
	for i := range s.balls {
		s.balls[i].advance()
	}
	for i := range s.balls {
		for _, shape := range s.field {
			s.collide(i, shape)
		}
	}
	for i := range s.balls {
		for j := i + 1; j < len(s.balls); j++ {
			s.collideBalls(i, j)
		}
	}
	for i := range s.balls {
		s.balls[i].shown.Set(s.balls[i].at)
	}
}

// collide moves the ball at the index out of the shape it overlaps and turns it away from it,
// unless it already moves away.
func (s *scene) collide(index int, shape geom.Shape[float64]) {
	b := &s.balls[index]
	contact, ok := geom.Collide[float64](b.circle(), shape)
	if !ok {
		return
	}

	b.at = b.at.Add(contact.Separation())
	if b.velocity.Dot(contact.Normal) < 0 {
		b.velocity = b.velocity.Reflect(contact.Normal)
	}
	b.tinted = tintTicks
	s.touches = append(s.touches, touch{contact: contact, ball: index})
}

// collideBalls moves the two overlapping balls at the indices apart, each by half, and swaps what
// their velocities close by along the normal, as two balls of one mass bounce.
func (s *scene) collideBalls(first, second int) {
	a, b := &s.balls[first], &s.balls[second]
	contact, ok := a.circle().CollideCircle(b.circle())
	if !ok {
		return
	}

	half := contact.Separation().Multiply(0.5)
	a.at, b.at = a.at.Add(half), b.at.Add(half.Negate())
	if closing := a.velocity.Subtract(b.velocity).Dot(contact.Normal); closing < 0 {
		exchange := contact.Normal.Multiply(closing)
		a.velocity, b.velocity = a.velocity.Subtract(exchange), b.velocity.Add(exchange)
	}
	a.tinted, b.tinted = tintTicks, tintTicks
	s.touches = append(s.touches, touch{contact: contact, ball: first})
}

// drawBalls draws the balls where they are at the alpha, those that touched something lately
// tinted, and the normal at every point of every contact, moved with its ball.
func (s *scene) drawBalls(world *engine.View, alpha float64) {
	for _, b := range s.balls {
		tint := ballFill
		if b.tinted > 0 {
			tint = touched
		}
		s.path.Reset()
		s.path.Circle(b.circleAt(alpha))
		world.Fill(&s.path, geom.IdentityMatrix[float64](), draw.Style{Order: orderMoving, Tint: tint})
	}

	for _, touch := range s.touches {
		offset := s.balls[touch.ball].offsetAt(alpha)
		for point := range touch.contact.Points.All() {
			s.drawNormal(world, point.Add(offset), touch.contact.Normal)
		}
	}
}
