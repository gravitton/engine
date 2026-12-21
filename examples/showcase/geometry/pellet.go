package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/clock"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

const (
	// pelletSpeed is how far the pellet flies a tick, farther than the segment is thick many times
	// over.
	pelletSpeed = 60
	// pelletRadius is the radius of the pellet.
	pelletRadius = 5
)

// pellet is the shot Space fires from the source toward the cursor: swept along its flight every
// tick, it stops at the first shape of the field it would touch, and is gone once it leaves the
// field. at is where the tick moves it, shown where it is drawn from.
type pellet struct {
	shown    clock.Interpolated[geom.Point[float64]]
	at       geom.Point[float64]
	velocity geom.Vector[float64]
	flying   bool
	fired    bool
}

// fire starts the pellet at the source, flying toward the point.
func (p *pellet) fire(toward geom.Point[float64]) {
	p.at, p.velocity = source, toward.Subtract(source).Resize(pelletSpeed)
	p.flying, p.fired = true, true
	p.shown.Reset(source)
}

// advance moves a flying pellet by its velocity, stopping it where the sweep of its flight first
// touches a shape of the field, and takes it away where it leaves the field.
func (p *pellet) advance(shapes field) {
	if !p.flying {
		p.shown.Set(p.at)

		return
	}

	if hit, ok := p.sweep(shapes); ok {
		p.at, p.flying = p.at.Add(p.velocity.Multiply(hit.Fraction)), false
		p.shown.Set(p.at)

		return
	}

	p.at = p.at.Add(p.velocity)
	if !bounds.Contains(p.at) {
		p.flying, p.fired = false, false
	}
	p.shown.Set(p.at)
}

// sweep returns where the pellet first touches a shape of the field in its flight this tick, and
// false where it touches none.
func (p *pellet) sweep(shapes field) (geom.Hit[float64], bool) {
	circle := geom.Circ(p.at, pelletRadius)
	var nearest geom.Hit[float64]
	found := false
	for _, shape := range shapes {
		if hit, ok := geom.Sweep[float64](circle, p.velocity, shape); ok && (!found || hit.Fraction < nearest.Fraction) {
			nearest, found = hit, true
		}
	}

	return nearest, found
}

// drawPellet draws a fired pellet where it is at the alpha, tinted once it has stopped.
func (s *scene) drawPellet(world *engine.View, alpha float64) {
	if !s.pellet.fired {
		return
	}

	tint := rayStroke
	if !s.pellet.flying {
		tint = touched
	}
	s.path.Reset()
	s.path.Circle(geom.Circ(s.pellet.shown.At(alpha, geom.Point[float64].Lerp), pelletRadius))
	world.Fill(&s.path, geom.IdentityMatrix[float64](), draw.Style{Order: orderMoving, Tint: tint})
}
