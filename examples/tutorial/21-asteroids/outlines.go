package main

import (
	"math"

	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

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

// isShown reports whether the crystal is drawn in the frames of this tick: always, but blinking
// over its last ticks.
func (c *crystal) isShown() bool {
	return c.ticks > crystalFading || c.ticks%blinkTicks < blinkTicks/2
}

// outline adds the crystal at the point to the path, a diamond standing on its point.
func (c *crystal) outline(path *draw.Path, at geom.Point[float64]) {
	path.Point(at.Add(geom.Vec(0.0, -crystalRadius)))
	path.Point(at.Add(geom.Vec(crystalWidth*crystalRadius, 0)))
	path.Point(at.Add(geom.Vec(0.0, crystalRadius)))
	path.Point(at.Add(geom.Vec(-crystalWidth*crystalRadius, 0)))
	path.Close()
}
