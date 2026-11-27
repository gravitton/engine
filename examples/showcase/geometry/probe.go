package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// probeRadius is the distance from the center of the diamond to its corners.
const probeRadius = 48

// probe is the diamond the left mouse button drags, by its center.
type probe struct {
	center geom.Point[float64]
}

// newProbe returns the diamond at its start, below the polygons.
func newProbe() probe {
	return probe{center: geom.Pt(240.0, -20.0)}
}

// drawProbe fills the part of the diamond in common with each polygon of the field and outlines the
// diamond, tinted where it overlaps any shape.
func (s *scene) drawProbe(world engine.View) {
	polygon := geom.RegPol(s.probe.center, geom.Sz[float64](probeRadius, probeRadius), 4, 0, 0).Polygon()

	s.path.Reset()
	edge := probeEdge
	for _, shape := range s.field {
		if geom.Intersects(geom.Shape[float64](polygon), shape) {
			edge = touched
		}
		if s.clip = s.clipOf(polygon, shape); len(s.clip) > 2 {
			s.path.Polygon(geom.Pol(s.clip))
		}
	}
	identity := geom.IdentityMatrix[float64]()
	world.Fill(&s.path, identity, draw.Style{Order: orderClip, Tint: clipFill})

	s.path.Reset()
	s.path.Polygon(polygon)
	world.Stroke(&s.path, draw.Stroke{Width: outlineWidth, Join: draw.JoinRound}, identity, draw.Style{Order: orderMoving, Tint: edge})
}

// clipOf returns the part of the polygon in common with the shape, where the shape is a polygon of
// a kind it clips, and none of a round shape or the segment.
func (s *scene) clipOf(polygon geom.Polygon[float64], shape geom.Shape[float64]) []geom.Point[float64] {
	switch kind := shape.(type) {
	case geom.Polygon[float64]:
		return polygon.AppendClipPolygon(s.clip[:0], kind)
	case geom.Rectangle[float64]:
		return polygon.AppendClipRectangle(s.clip[:0], kind)
	case geom.RegularPolygon[float64]:
		return polygon.AppendClipRegularPolygon(s.clip[:0], kind)
	case geom.Box[float64]:
		return polygon.AppendClipBox(s.clip[:0], kind)
	case geom.Circle[float64]:
		return s.clip[:0]
	case geom.Capsule[float64]:
		return s.clip[:0]
	case geom.Sector[float64]:
		return s.clip[:0]
	case geom.Segment[float64]:
		return s.clip[:0]
	case geom.Ellipse[float64]:
		return s.clip[:0]
	default:
		return s.clip[:0]
	}
}
