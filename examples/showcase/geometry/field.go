package main

import (
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// bounds is the field, in units of the world: the balls bounce off its edges, the ray ends at them
// and a pellet leaving it is gone.
var bounds = geom.Bx(geom.Pt(-460.0, -250.0), geom.Pt(460.0, 180.0))

// field is the shapes standing still in the field, one of every kind of geometry: what the ray is
// cast against, the balls bounce off, the diamond is clipped by and the pellet is swept against.
type field []geom.Shape[float64]

// newField returns the shapes of the field in place: the polygons in the top row, the round shapes
// in the bottom one and a segment standing on the right.
func newField() field {
	return field{
		geom.Bx(geom.Pt(-330.0, -200.0), geom.Pt(-230.0, -120.0)),
		geom.Rect(geom.Pt(-110.0, -160.0), geom.Sz(110.0, 50.0), 0.4),
		geom.RegPol(geom.Pt(40.0, -165.0), geom.Sz(55.0, 55.0), 6, 0, 0),
		geom.Pol([]geom.Point[float64]{
			geom.Pt(170.0, -210.0), geom.Pt(300.0, -210.0), geom.Pt(300.0, -90.0), geom.Pt(265.0, -90.0),
			geom.Pt(265.0, -170.0), geom.Pt(205.0, -170.0), geom.Pt(205.0, -90.0), geom.Pt(170.0, -90.0),
		}),
		geom.Circ(geom.Pt(-290.0, 85.0), 45.0),
		geom.Cap(geom.Pt(-170.0, 55.0), geom.Pt(-70.0, 115.0), 28.0),
		geom.Sect(geom.Pt(60.0, 90.0), 70.0, math.Pi/6, 5*math.Pi/3),
		geom.Ell(geom.Pt(230.0, 95.0), geom.Sz(70.0, 35.0), -0.4),
		geom.Seg(geom.Pt(380.0, -80.0), geom.Pt(400.0, 140.0)),
	}
}

// drawField fills and outlines every shape of the field, the segment outlined alone, and outlines
// the field.
func (s *scene) drawField(world *engine.View) {
	s.path.Reset()
	for _, shape := range s.field {
		s.addShape(shape)
	}
	s.fillAndOutline(world, shapeFill, shapeEdge, orderField)

	s.path.Reset()
	s.path.Box(bounds)
	world.Stroke(&s.path, draw.Stroke{Width: outlineWidth}, geom.IdentityMatrix[float64](), draw.Style{Order: orderField, Tint: shapeFill})
}

// addShape adds the shape to the path by the method of its kind.
func (s *scene) addShape(shape geom.Shape[float64]) {
	switch kind := shape.(type) {
	case geom.Circle[float64]:
		s.path.Circle(kind)
	case geom.Capsule[float64]:
		s.path.Capsule(kind)
	case geom.Sector[float64]:
		s.path.Sector(kind)
	case geom.Segment[float64]:
		s.path.Break()
		s.path.Segment(kind)
		s.path.Break()
	case geom.Polygon[float64]:
		s.path.Polygon(kind)
	case geom.Rectangle[float64]:
		s.path.Rectangle(kind)
	case geom.RegularPolygon[float64]:
		s.path.RegularPolygon(kind)
	case geom.Box[float64]:
		s.path.Box(kind)
	case geom.Ellipse[float64]:
		s.path.Ellipse(kind)
	default:
	}
}
