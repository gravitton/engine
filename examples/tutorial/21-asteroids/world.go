package main

import (
	geom "github.com/gravitton/geometry"
)

// world is where the game is played, larger than the screen: its opposite edges meet, so what
// leaves it across one comes back across the other.
var world = torus{geom.BoxFromSize(geom.Sz(2400.0, 1600.0))}

// torus is a box whose opposite edges meet. A point is kept within the box, and seen from another
// point at its copy nearest that one, the box of the same size about it.
type torus struct {
	bounds geom.Box[float64]
}

// wrap returns the point moved by whole extents of the world into it.
//
//engine:simulation
func (w torus) wrap(point geom.Point[float64]) geom.Point[float64] {
	return w.bounds.Wrap(point)
}

// nearest returns the copy of the point nearest the given one, across the edges where they are
// nearer that way.
//
//engine:simulation
func (w torus) nearest(point, to geom.Point[float64]) geom.Point[float64] {
	return w.bounds.MoveTo(to).Wrap(point)
}

// collide returns how the circles meet across the edges of the world, the given one taken at its
// copy nearest this one, and false where they do not.
//
//engine:simulation
func (w torus) collide(a, b geom.Circle[float64]) (geom.Contact[float64], bool) {
	b.Center = w.nearest(b.Center, a.Center)

	return a.CollideCircle(b)
}

// lerp returns the point the fraction t of the way from a to the copy of b nearest it, so a body
// that crossed an edge in its last tick is drawn crossing it, not across the world.
func (w torus) lerp(a, b geom.Point[float64], t float64) geom.Point[float64] {
	return a.Lerp(w.nearest(b, a), t)
}

// appendCopies appends to dst the copies of a body at the point, of the reach about it, that the
// view shows, and returns the extended slice: the copy nearest the view, and those across an edge
// a view wider than what is left of the world sees too.
func (w torus) appendCopies(dst []geom.Point[float64], point geom.Point[float64], reach float64, view geom.Box[float64]) []geom.Point[float64] {
	nearest := w.nearest(point, view.Center())
	seen := view.Grow(2 * reach)
	for x := -1.0; x <= 1; x++ {
		for y := -1.0; y <= 1; y++ {
			if copied := nearest.Add(geom.Vec(x*w.bounds.Width(), y*w.bounds.Height())); seen.Contains(copied) {
				dst = append(dst, copied)
			}
		}
	}

	return dst
}
