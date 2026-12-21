package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

const (
	// bounces is the most times the ray is reflected.
	bounces = 6
	// rayWidth is the width of the ray, in units of the world.
	rayWidth = 2
	// sourceRadius is the radius of the mark of the source.
	sourceRadius = 6
	// normalLength is how long a normal is drawn.
	normalLength = 18
	// normalWidth is the width of a normal.
	normalWidth = 1.5
)

// source is where the ray starts and the pellet is fired from, on the left edge of the field.
var source = geom.Pt(-460.0, -35.0)

// drawRay casts the ray from the source toward the cursor, reflects it where it first reaches a
// shape or a ball, the balls where they are drawn at the alpha, up to bounces times, ends it where
// it reaches one after the last or else at the edge of the field, and draws it with the normal at
// every reflection.
func (s *scene) drawRay(world *engine.View, alpha float64) {
	ray := geom.RayThrough(source, s.cursor)
	s.line = append(s.line[:0], source)
	s.hits = s.hits[:0]
	for {
		hit, ok := s.cast(ray, alpha)
		if !ok {
			if out, ok := ray.ClipBox(bounds); ok {
				s.line = append(s.line, out.End)
			}

			break
		}

		s.line = append(s.line, hit.Point)
		if len(s.hits) == bounces {
			break
		}

		s.hits = append(s.hits, hit)
		ray = geom.Ry(hit.Point, ray.Vector.Reflect(hit.Normal))
	}

	identity := geom.IdentityMatrix[float64]()
	s.path.Reset()
	s.path.Polyline(geom.PolLn(s.line))
	world.Stroke(&s.path, draw.Stroke{Width: rayWidth, Join: draw.JoinRound, Cap: draw.CapRound}, identity, draw.Style{Order: orderRay, Tint: rayStroke})
	for _, hit := range s.hits {
		s.drawNormal(world, hit.Point, hit.Normal)
	}

	s.path.Reset()
	s.path.Circle(geom.Circ(source, sourceRadius))
	world.Fill(&s.path, identity, draw.Style{Order: orderRay, Tint: rayStroke})
}

// cast returns where the ray first reaches a shape of the field or a ball, the balls where they are
// drawn at the alpha, and false where it reaches none.
func (s *scene) cast(ray geom.Ray[float64], alpha float64) (geom.Hit[float64], bool) {
	var nearest geom.Hit[float64]
	found := false
	for _, shape := range s.field {
		if hit, ok := geom.Raycast(ray, shape); ok && (!found || hit.Fraction < nearest.Fraction) {
			nearest, found = hit, true
		}
	}
	for i := range s.balls {
		if hit, ok := ray.HitCircle(s.balls[i].circleAt(alpha)); ok && (!found || hit.Fraction < nearest.Fraction) {
			nearest, found = hit, true
		}
	}

	return nearest, found
}
