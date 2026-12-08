package main

import (
	"math"
	"testing"

	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/examples/internal/demo"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	cruiseDistance = 420.0
	aimAngle       = 0.06
)

func TestDemo(t *testing.T) {
	demo.Skip(t)
	g, p := playing(t)
	screencast := demo.NewScreencast(g)

	g.Scroll(-3, g.Input.Cursor)
	pilot(g, p, 540, input.Set[input.Key]{})
	pilot(g, p, 90, input.SetOf(input.KeyTab))
	demo.Write(t, "screencast.gif", screencast)
}

// pilot flies the ship for the given number of frames, the keys held beside its own: toward the
// nearest crystal where one is left, turned to the nearest rock otherwise and closing on it, firing
// whenever a rock is ahead.
func pilot(g *enginetest.Game, p *play, frames int, held input.Set[input.Key]) {
	for range frames {
		keys := held
		target, distance := nearestRock(p)
		crystal, found := nearestCrystal(p)
		if found {
			target, distance = crystal, p.ship.position.DistanceTo(crystal)
		}

		angle := angleTo(p.ship.heading, target.Subtract(p.ship.position))
		switch {
		case angle > aimAngle:
			keys = keys.Add(input.KeyArrowRight)
		case angle < -aimAngle:
			keys = keys.Add(input.KeyArrowLeft)
		case !found:
			keys = keys.Add(input.KeySpace)
		}
		if math.Abs(angle) < math.Pi/4 && (found || distance > cruiseDistance) {
			keys = keys.Add(input.KeyArrowUp)
		}

		g.Input.Keys = keys
		g.Step(1)
	}
	g.Input.Keys = input.Set[input.Key]{}
}

// nearestRock returns the copy of the rock nearest the ship and its distance, far away where no
// rock is left.
func nearestRock(p *play) (geom.Point[float64], float64) {
	nearest, distance := p.ship.position, math.Inf(1)
	for _, r := range p.rocks[:p.rockCount] {
		position := world.nearest(r.position, p.ship.position)
		if d := p.ship.position.DistanceTo(position); !r.isGone() && d < distance {
			nearest, distance = position, d
		}
	}

	return nearest, distance
}

// nearestCrystal returns the copy of the crystal nearest the ship, and false where none is left.
func nearestCrystal(p *play) (geom.Point[float64], bool) {
	nearest, distance := geom.Point[float64]{}, math.Inf(1)
	for _, c := range p.crystals[:p.crystalCount] {
		position := world.nearest(c.position, p.ship.position)
		if d := p.ship.position.DistanceTo(position); d < distance {
			nearest, distance = position, d
		}
	}

	return nearest, distance < math.Inf(1)
}

// angleTo returns the angle the heading turns by to face along the vector, positive the way the
// right arrow turns it.
func angleTo(heading, vector geom.Vector[float64]) float64 {
	return math.Atan2(heading.Cross(vector), heading.Dot(vector))
}
