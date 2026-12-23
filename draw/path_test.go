package draw_test

import (
	"math"
	"slices"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// tolerance is how far the tests flatten a curve from it.
const tolerance = 0.1

func TestPath_Contours(t *testing.T) {
	t.Run("yields the contours in the order added, the open one last", func(t *testing.T) {
		var path draw.Path
		path.Box(geom.BoxFromSize(geom.Sz(2.0, 2.0)))
		path.PointXY(5, 5)
		path.PointXY(6, 5)

		assert.Equal(t, contours(&path), []shape{
			{points: []geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(2.0, 0.0), geom.Pt(2.0, 2.0), geom.Pt(0.0, 2.0)}, closed: true},
			{points: []geom.Point[float64]{geom.Pt(5.0, 5.0), geom.Pt(6.0, 5.0)}},
		})
	})
	t.Run("stops where the loop does", func(t *testing.T) {
		var path draw.Path
		path.Box(geom.BoxFromSize(geom.Sz(2.0, 2.0)))
		path.Box(geom.BoxFromSize(geom.Sz(3.0, 3.0)))

		count := 0
		for range path.Contours() {
			count++
			break
		}
		assert.Equal(t, count, 1)
	})
	t.Run("yields none of the zero path", func(t *testing.T) {
		assert.Empty(t, contours(&draw.Path{}))
	})
}

func TestPath_Point(t *testing.T) {
	t.Run("starts a contour where none is open", func(t *testing.T) {
		var path draw.Path
		path.Point(geom.Pt(1.0, 2.0))

		assert.Equal(t, contours(&path), []shape{{points: []geom.Point[float64]{geom.Pt(1.0, 2.0)}}})
	})
	t.Run("goes on along the open contour", func(t *testing.T) {
		var path draw.Path
		path.Point(geom.Pt(1.0, 2.0))
		path.Point(geom.Pt(3.0, 4.0))

		assert.Equal(t, contours(&path), []shape{{points: []geom.Point[float64]{geom.Pt(1.0, 2.0), geom.Pt(3.0, 4.0)}}})
	})
	t.Run("adds nothing for a point equal to the end", func(t *testing.T) {
		var path draw.Path
		path.Point(geom.Pt(1.0, 2.0))
		path.Point(geom.Pt(1.0, 2.0))

		assert.Equal(t, contours(&path), []shape{{points: []geom.Point[float64]{geom.Pt(1.0, 2.0)}}})
	})
}

func TestPath_PointXY(t *testing.T) {
	var path, expected draw.Path
	path.PointXY(1, 2)
	expected.Point(geom.Pt(1.0, 2.0))

	assert.Equal(t, path, expected)
}

func TestPath_Segment(t *testing.T) {
	t.Run("adds its start and its end", func(t *testing.T) {
		var path draw.Path
		path.Segment(geom.Seg(geom.Pt(0.0, 0.0), geom.Pt(4.0, 0.0)))

		assert.Equal(t, contours(&path), []shape{{points: []geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(4.0, 0.0)}}})
	})
	t.Run("joins one starting elsewhere by a line, one starting at the end by none", func(t *testing.T) {
		var path draw.Path
		path.Segment(geom.Seg(geom.Pt(0.0, 0.0), geom.Pt(4.0, 0.0)))
		path.Segment(geom.Seg(geom.Pt(4.0, 0.0), geom.Pt(4.0, 4.0)))
		path.Segment(geom.Seg(geom.Pt(0.0, 4.0), geom.Pt(0.0, 8.0)))

		assert.Equal(t, contours(&path), []shape{{points: []geom.Point[float64]{
			geom.Pt(0.0, 0.0), geom.Pt(4.0, 0.0), geom.Pt(4.0, 4.0), geom.Pt(0.0, 4.0), geom.Pt(0.0, 8.0),
		}}})
	})
}

func TestPath_Polyline(t *testing.T) {
	t.Run("adds its points in order", func(t *testing.T) {
		var path draw.Path
		path.Polyline(geom.PolLn(zigzag))

		assert.Equal(t, contours(&path), []shape{{points: zigzag}})
	})
	t.Run("stays open with its ends meeting", func(t *testing.T) {
		var path draw.Path
		path.Polyline(geom.PolLn(append(slices.Clone(zigzag), zigzag[0])))

		for contour := range path.Contours() {
			assert.False(t, contour.IsClosed())
			assert.Equal(t, contour.AppendPolyline(nil, 0), append(slices.Clone(zigzag), zigzag[0]))
		}
	})
}

func TestPath_Arc(t *testing.T) {
	t.Run("goes on along the open contour, from its start to its end", func(t *testing.T) {
		var path draw.Path
		path.PointXY(0, 0)
		path.Arc(quarter)
		path.PointXY(0, 9)

		points := slices.Concat([]geom.Point[float64]{geom.Pt(0.0, 0.0)}, quarter.AppendPolyline(nil, tolerance), []geom.Point[float64]{geom.Pt(0.0, 9.0)})
		assert.Equal(t, contours(&path), []shape{{points: points}})
	})
	t.Run("starts a contour where none is open", func(t *testing.T) {
		var path draw.Path
		path.Arc(quarter)

		assert.Equal(t, contours(&path), []shape{{points: quarter.AppendPolyline(nil, tolerance)}})
	})
	t.Run("adds no point equal to the end", func(t *testing.T) {
		var path draw.Path
		path.Point(quarter.Start())
		path.Arc(quarter)
		path.Point(quarter.End())

		assert.Equal(t, contours(&path), []shape{{points: quarter.AppendPolyline(nil, tolerance)}})
	})
}

func TestPath_QuadraticBezier(t *testing.T) {
	curve := geom.QuadraticBezier[float64]{Start: geom.Pt(0.0, 0.0), Control: geom.Pt(4.0, 8.0), End: geom.Pt(8.0, 0.0)}
	var path draw.Path
	path.PointXY(0, 0)
	path.QuadraticBezier(curve)

	assert.Equal(t, contours(&path), []shape{{points: curve.AppendPolyline(nil, tolerance)}})
}

func TestPath_CubicBezier(t *testing.T) {
	curve := geom.CubicBezier[float64]{Start: geom.Pt(0.0, 0.0), Control1: geom.Pt(0.0, 8.0), Control2: geom.Pt(8.0, -8.0), End: geom.Pt(8.0, 0.0)}
	var path draw.Path
	path.CubicBezier(curve)
	path.PointXY(9, 0)

	assert.Equal(t, contours(&path), []shape{{points: append(curve.AppendPolyline(nil, tolerance), geom.Pt(9.0, 0.0))}})
}

func TestPath_Circle(t *testing.T) {
	t.Run("is a closed contour of its own", func(t *testing.T) {
		circle := geom.Circ(geom.Pt(3.0, 3.0), 2.0)
		var path draw.Path
		path.PointXY(9, 9)
		path.Circle(circle)
		path.PointXY(9, 9)

		assert.Equal(t, contours(&path), []shape{
			{points: []geom.Point[float64]{geom.Pt(9.0, 9.0)}},
			{points: circle.AppendPolygon(nil, tolerance), closed: true},
			{points: []geom.Point[float64]{geom.Pt(9.0, 9.0)}},
		})
	})
	t.Run("of no radius is its center", func(t *testing.T) {
		var path draw.Path
		path.Circle(geom.Circ(geom.Pt(3.0, 3.0), 0.0))

		assert.Equal(t, contours(&path), []shape{{points: []geom.Point[float64]{geom.Pt(3.0, 3.0)}, closed: true}})
	})
}

func TestPath_Capsule(t *testing.T) {
	capsule := geom.Cap(geom.Pt(1.0, 1.0), geom.Pt(6.0, 3.0), 1.5)
	var path draw.Path
	path.Capsule(capsule)

	assert.Equal(t, contours(&path), []shape{{points: capsule.AppendPolygon(nil, tolerance), closed: true}})
}

func TestPath_Sector(t *testing.T) {
	t.Run("is its center and its arc", func(t *testing.T) {
		sector := quarter.Sector()
		var path draw.Path
		path.Sector(sector)

		assert.Equal(t, contours(&path), []shape{{points: sector.AppendPolygon(nil, tolerance), closed: true}})
	})
	t.Run("of the whole disc leaves out its center", func(t *testing.T) {
		var path draw.Path
		path.Sector(geom.Sector[float64]{Center: geom.Pt(3.0, 3.0), Radius: 2, Sweep: 2 * geom.Pi})

		assert.Equal(t, contours(&path), []shape{{points: geom.Circ(geom.Pt(3.0, 3.0), 2.0).AppendPolygon(nil, tolerance), closed: true}})
	})
}

func TestPath_Ellipse(t *testing.T) {
	ellipse := geom.Ell(geom.Pt(4.0, 3.0), geom.Sz(3.0, 1.5), 0.4)
	var path draw.Path
	path.Ellipse(ellipse)

	assert.Equal(t, contours(&path), []shape{{points: ellipse.AppendPolygon(nil, tolerance), closed: true}})
}

func TestPath_Polygon(t *testing.T) {
	t.Run("is a closed contour of its own", func(t *testing.T) {
		var path draw.Path
		path.PointXY(9, 9)
		path.Polygon(geom.Pol(zigzag))
		path.PointXY(9, 9)

		assert.Equal(t, contours(&path), []shape{
			{points: []geom.Point[float64]{geom.Pt(9.0, 9.0)}},
			{points: zigzag, closed: true},
			{points: []geom.Point[float64]{geom.Pt(9.0, 9.0)}},
		})
	})
	t.Run("drops a last vertex equal to the first", func(t *testing.T) {
		var path draw.Path
		path.Polygon(geom.Pol(append(slices.Clone(zigzag), zigzag[0])))

		assert.Equal(t, contours(&path), []shape{{points: zigzag, closed: true}})
	})
	t.Run("adds nothing for no vertices", func(t *testing.T) {
		var path draw.Path
		path.Polygon(geom.Polygon[float64]{})

		assert.True(t, path.IsEmpty())
	})
}

func TestPath_Rectangle(t *testing.T) {
	rectangle := geom.Rect(geom.Pt(3.0, 3.0), geom.Sz(4.0, 2.0), 0.5)
	var path draw.Path
	path.Rectangle(rectangle)

	assert.Equal(t, contours(&path), []shape{{points: slices.Collect(rectangle.Vertices()), closed: true}})
}

func TestPath_RegularPolygon(t *testing.T) {
	hexagon := geom.RegPol(geom.Pt(3.0, 3.0), geom.Sz(2.0, 2.0), 6, 0, 0)
	var path draw.Path
	path.RegularPolygon(hexagon)

	assert.Equal(t, contours(&path), []shape{{points: slices.Collect(hexagon.Vertices()), closed: true}})
}

func TestPath_Box(t *testing.T) {
	box := geom.BoxFromMinMax(geom.Pt(1.0, 2.0), geom.Pt(5.0, 4.0))
	var path draw.Path
	path.Box(box)

	assert.Equal(t, contours(&path), []shape{{points: slices.Collect(box.Vertices()), closed: true}})
}

func TestPath_ChamferedBox(t *testing.T) {
	box := geom.BoxFromMinMax(geom.Pt(0.0, 0.0), geom.Pt(6.0, 4.0))
	t.Run("cuts each corner by the length along its sides, from the top of the left side", func(t *testing.T) {
		var path draw.Path
		path.ChamferedBox(box, 1)

		assert.Equal(t, contours(&path), []shape{{points: []geom.Point[float64]{
			geom.Pt(0.0, 1.0), geom.Pt(1.0, 0.0), geom.Pt(5.0, 0.0), geom.Pt(6.0, 1.0),
			geom.Pt(6.0, 3.0), geom.Pt(5.0, 4.0), geom.Pt(1.0, 4.0), geom.Pt(0.0, 3.0),
		}, closed: true}})
	})
	t.Run("holds the cut to half the shorter side", func(t *testing.T) {
		var held, half draw.Path
		held.ChamferedBox(box, 9)
		half.ChamferedBox(box, 2)

		assert.Equal(t, contours(&held), contours(&half))
	})
	t.Run("is the box for a box turned inside out", func(t *testing.T) {
		inverted := geom.Box[float64]{Min: box.Max, Max: box.Min}
		var path, plain draw.Path
		path.ChamferedBox(inverted, 9)
		plain.Box(inverted)

		assert.Equal(t, contours(&path), contours(&plain))
	})
	t.Run("is the box for a cut of none or less", func(t *testing.T) {
		for _, cut := range []float64{0, -1, math.NaN()} {
			var path, plain draw.Path
			path.ChamferedBox(box, cut)
			plain.Box(box)

			assert.Equal(t, contours(&path), contours(&plain))
		}
	})
}

func TestPath_ChamferedCorners(t *testing.T) {
	box := geom.BoxFromMinMax(geom.Pt(0.0, 0.0), geom.Pt(6.0, 4.0))
	t.Run("cuts the corners of the set alone", func(t *testing.T) {
		var path draw.Path
		path.ChamferedCorners(box, 1, draw.Corners{TopLeft: true, BottomRight: true})

		assert.Equal(t, contours(&path), []shape{{points: []geom.Point[float64]{
			geom.Pt(0.0, 1.0), geom.Pt(1.0, 0.0), geom.Pt(6.0, 0.0),
			geom.Pt(6.0, 3.0), geom.Pt(5.0, 4.0), geom.Pt(0.0, 4.0),
		}, closed: true}})
	})
	t.Run("cuts every corner for the zero set", func(t *testing.T) {
		var path, every draw.Path
		path.ChamferedCorners(box, 1, draw.Corners{})
		every.ChamferedBox(box, 1)

		assert.Equal(t, contours(&path), contours(&every))
	})
}

func TestPath_RoundedBox(t *testing.T) {
	box := geom.BoxFromMinMax(geom.Pt(0.0, 0.0), geom.Pt(6.0, 4.0))
	t.Run("rounds each corner to a quarter circle, the contour within the box and touching every side", func(t *testing.T) {
		var path draw.Path
		path.RoundedBox(box, 1)

		points := contours(&path)[0].points
		assert.EqualDelta(t, points[0].X, 0, 1e-12)
		assert.EqualDelta(t, points[0].Y, 1, 1e-12)
		bounds := geom.Polygon[float64]{Points: points}.Bounds()
		assert.EqualDelta(t, bounds.Min.X, box.Min.X, 1e-9)
		assert.EqualDelta(t, bounds.Min.Y, box.Min.Y, 1e-9)
		assert.EqualDelta(t, bounds.Max.X, box.Max.X, 1e-9)
		assert.EqualDelta(t, bounds.Max.Y, box.Max.Y, 1e-9)
	})
	t.Run("keeps a corner the radius away from both its sides", func(t *testing.T) {
		var path draw.Path
		path.RoundedBox(box, 1)

		for _, point := range contours(&path)[0].points {
			if point.X < 1 && point.Y < 1 {
				assert.EqualDelta(t, point.DistanceTo(geom.Pt(1.0, 1.0)), 1, 1e-9)
			}
		}
	})
	t.Run("runs clockwise from the top of the left side, the top-left corner first", func(t *testing.T) {
		var path draw.Path
		path.RoundedBox(box, 1)

		corners := []func(p geom.Point[float64]) bool{
			func(p geom.Point[float64]) bool {
				return p.X < 1 && p.Y < 1
			},
			func(p geom.Point[float64]) bool {
				return p.X > 5 && p.Y < 1
			},
			func(p geom.Point[float64]) bool {
				return p.X > 5 && p.Y > 3
			},
			func(p geom.Point[float64]) bool {
				return p.X < 1 && p.Y > 3
			},
		}
		points, last := contours(&path)[0].points, -1
		for _, corner := range corners {
			at := slices.IndexFunc(points, corner)
			assert.Greater(t, at, last)
			last = at
		}
	})
	t.Run("holds the radius to half the shorter side", func(t *testing.T) {
		var held, half draw.Path
		held.RoundedBox(box, 9)
		half.RoundedBox(box, 2)

		assert.Equal(t, contours(&held), contours(&half))
	})
	t.Run("is the box for a radius of none or less, or a box turned inside out", func(t *testing.T) {
		for _, row := range []struct {
			box    geom.Box[float64]
			radius float64
		}{{box, 0}, {box, -1}, {box, math.NaN()}, {geom.Box[float64]{Min: box.Max, Max: box.Min}, 1}} {
			var path, plain draw.Path
			path.RoundedBox(row.box, row.radius)
			plain.Box(row.box)

			assert.Equal(t, contours(&path), contours(&plain))
		}
	})
}

func TestPath_Path(t *testing.T) {
	t.Run("adds the contours as they are, after those of this one", func(t *testing.T) {
		var path, other draw.Path
		path.PointXY(9, 9)
		other.Box(geom.BoxFromSize(geom.Sz(2.0, 2.0)))
		other.PointXY(5, 5)
		path.Path(&other)
		path.PointXY(6, 5)

		assert.Equal(t, contours(&path), []shape{
			{points: []geom.Point[float64]{geom.Pt(9.0, 9.0)}},
			{points: []geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(2.0, 0.0), geom.Pt(2.0, 2.0), geom.Pt(0.0, 2.0)}, closed: true},
			{points: []geom.Point[float64]{geom.Pt(5.0, 5.0), geom.Pt(6.0, 5.0)}},
		})
	})
	t.Run("is the given path, added to an empty one", func(t *testing.T) {
		var path, other draw.Path
		other.Polygon(geom.Pol(zigzag))
		other.PointXY(5, 5)
		path.Path(&other)

		assert.Equal(t, path, other)
	})
	t.Run("adds every kind, each with its own values", func(t *testing.T) {
		var path, other draw.Path
		every(&path)
		every(&other)
		path.Path(&other)

		var expected draw.Path
		every(&expected)
		every(&expected)
		assert.Equal(t, contours(&path), contours(&expected))
	})
	t.Run("doubles a path added to itself", func(t *testing.T) {
		var path draw.Path
		path.PointXY(1, 1)
		path.PointXY(2, 1)
		path.Path(&path)

		assert.Equal(t, contours(&path), []shape{
			{points: []geom.Point[float64]{geom.Pt(1.0, 1.0), geom.Pt(2.0, 1.0)}},
			{points: []geom.Point[float64]{geom.Pt(1.0, 1.0), geom.Pt(2.0, 1.0)}},
		})
	})
}

func TestPath_Close(t *testing.T) {
	t.Run("closes the open contour", func(t *testing.T) {
		var path draw.Path
		path.Polyline(geom.PolLn(zigzag))
		path.Close()
		path.PointXY(9, 9)

		assert.Equal(t, contours(&path), []shape{{points: zigzag, closed: true}, {points: []geom.Point[float64]{geom.Pt(9.0, 9.0)}}})
	})
	t.Run("closes a contour of one point", func(t *testing.T) {
		var path draw.Path
		path.PointXY(1, 1)
		path.Close()

		assert.Equal(t, contours(&path), []shape{{points: []geom.Point[float64]{geom.Pt(1.0, 1.0)}, closed: true}})
	})
	t.Run("does nothing with no open contour", func(t *testing.T) {
		var path draw.Path
		path.Close()
		path.Box(geom.BoxFromSize(geom.Sz(2.0, 2.0)))
		expected := path
		path.Close()

		assert.Equal(t, path, expected)
	})
}

func TestPath_Break(t *testing.T) {
	t.Run("ends the open contour, open", func(t *testing.T) {
		var path draw.Path
		path.PointXY(0, 0)
		path.PointXY(4, 0)
		path.Break()
		path.PointXY(0, 5)

		assert.Equal(t, contours(&path), []shape{
			{points: []geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(4.0, 0.0)}},
			{points: []geom.Point[float64]{geom.Pt(0.0, 5.0)}},
		})
	})
	t.Run("does nothing with no open contour", func(t *testing.T) {
		var path draw.Path
		path.Break()

		assert.True(t, path.IsEmpty())
	})
}

func TestPath_Reset(t *testing.T) {
	t.Run("empties the path for another", func(t *testing.T) {
		var path, expected draw.Path
		path.Polygon(geom.Pol(zigzag))
		path.PointXY(9, 9)
		path.Reset()
		path.PointXY(1, 1)
		expected.PointXY(1, 1)

		assert.Equal(t, contours(&path), contours(&expected))
	})
	t.Run("allocates nothing rebuilt once grown", func(t *testing.T) {
		var path draw.Path
		build := func() {
			path.Reset()
			every(&path)
		}
		build()

		assert.Allocates(t, build, 0)
	})
}

func BenchmarkPath_Reset(b *testing.B) {
	var path draw.Path
	hexagon := geom.RegPol(geom.Pt(3.0, 3.0), geom.Sz(2.0, 2.0), 6, 0, 0)
	for b.Loop() {
		path.Reset()
		for range 100 {
			path.RegularPolygon(hexagon)
		}
	}
}

func TestPath_IsEmpty(t *testing.T) {
	t.Run("the zero path", func(t *testing.T) {
		assert.True(t, (&draw.Path{}).IsEmpty())
	})
	t.Run("a path of a point", func(t *testing.T) {
		var path draw.Path
		path.PointXY(1, 2)

		assert.False(t, path.IsEmpty())
	})
	t.Run("a path reset", func(t *testing.T) {
		var path draw.Path
		path.PointXY(1, 2)
		path.Reset()

		assert.True(t, path.IsEmpty())
	})
}

func TestContour_IsClosed(t *testing.T) {
	var path draw.Path
	path.Polygon(geom.Pol(zigzag))
	path.Polyline(geom.PolLn(zigzag))

	assert.True(t, contours(&path)[0].closed)
	assert.False(t, contours(&path)[1].closed)
}

func TestContour_AppendPolygon(t *testing.T) {
	t.Run("appends the points once, open or closed", func(t *testing.T) {
		var path draw.Path
		path.Polygon(geom.Pol(zigzag))
		path.Polyline(geom.PolLn(zigzag))

		for contour := range path.Contours() {
			assert.Equal(t, contour.AppendPolygon(nil, 0.25), zigzag)
		}
	})
	t.Run("drops a last point equal to the first", func(t *testing.T) {
		var path draw.Path
		path.Arc(geom.Ac(geom.Pt(0.0, 0.0), 5.0, 0, 2*geom.Pi))

		for contour := range path.Contours() {
			points := contour.AppendPolygon(nil, tolerance)
			assert.NotEqual(t, points[len(points)-1], points[0])
		}
	})
	t.Run("flattens the curves into more points at a lesser tolerance", func(t *testing.T) {
		var path draw.Path
		every(&path)

		for contour := range path.Contours() {
			assert.Greater(t, len(contour.AppendPolygon(nil, tolerance/100)), len(contour.AppendPolygon(nil, tolerance)))
		}
	})
	t.Run("allocates nothing into a slice with room", func(t *testing.T) {
		var path draw.Path
		every(&path)
		dst := make([]geom.Point[float64], 0, 4096)

		assert.Allocates(t, func() {
			for contour := range path.Contours() {
				dst = contour.AppendPolygon(dst[:0], tolerance)
			}
		}, 0)
	})
	t.Run("keeps what dst holds", func(t *testing.T) {
		var path draw.Path
		path.PointXY(1, 1)

		for contour := range path.Contours() {
			assert.Equal(t, contour.AppendPolygon([]geom.Point[float64]{geom.Pt(0.0, 0.0)}, 0.25), []geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(1.0, 1.0)})
		}
	})
}

func TestContour_AppendPolyline(t *testing.T) {
	t.Run("appends an open contour as it is", func(t *testing.T) {
		var path draw.Path
		path.Polyline(geom.PolLn(zigzag))

		for contour := range path.Contours() {
			assert.Equal(t, contour.AppendPolyline(nil, 0.25), zigzag)
		}
	})
	t.Run("ends a closed contour at its first point again", func(t *testing.T) {
		var path draw.Path
		path.Polygon(geom.Pol(zigzag))

		for contour := range path.Contours() {
			assert.Equal(t, contour.AppendPolyline(nil, 0.25), append(slices.Clone(zigzag), zigzag[0]))
		}
	})
	t.Run("ends a closed contour of curves at its first point once again", func(t *testing.T) {
		var path draw.Path
		path.Arc(geom.Ac(geom.Pt(0.0, 0.0), 5.0, 0, 2*geom.Pi))
		path.Close()

		for contour := range path.Contours() {
			polyline := contour.AppendPolyline(nil, tolerance)
			assert.Equal(t, polyline[len(polyline)-1], polyline[0])
			assert.NotEqual(t, polyline[len(polyline)-2], polyline[0])
		}
	})
	t.Run("appends a closed contour of one point once", func(t *testing.T) {
		var path draw.Path
		path.PointXY(1, 1)
		path.Close()

		for contour := range path.Contours() {
			assert.Equal(t, contour.AppendPolyline(nil, 0.25), []geom.Point[float64]{geom.Pt(1.0, 1.0)})
		}
	})
}

func TestContour_Properties(t *testing.T) {
	t.Run("a polyline is closed where its contour is", func(t *testing.T) {
		var path draw.Path
		every(&path)
		path.Box(geom.BoxFromSize(geom.Sz(2.0, 2.0)))
		path.Polyline(geom.PolLn(zigzag))

		for contour := range path.Contours() {
			assert.Equal(t, geom.PolLn(contour.AppendPolyline(nil, 0.25)).IsClosed(), contour.IsClosed())
		}
	})
	t.Run("a polygon is the polyline less its repeated end", func(t *testing.T) {
		var path draw.Path
		every(&path)
		path.Polyline(geom.PolLn(zigzag))

		for contour := range path.Contours() {
			polyline := contour.AppendPolyline(nil, 0.25)
			if contour.IsClosed() {
				polyline = polyline[:len(polyline)-1]
			}
			assert.Equal(t, contour.AppendPolygon(nil, 0.25), polyline)
		}
	})
}

// shape is a contour read back as plain data.
type shape struct {
	points []geom.Point[float64]
	closed bool
}

// contours returns the contours of the path as plain data, flattened within the tolerance.
func contours(path *draw.Path) []shape {
	var shapes []shape
	for contour := range path.Contours() {
		shapes = append(shapes, shape{points: contour.AppendPolygon(nil, tolerance), closed: contour.IsClosed()})
	}

	return shapes
}

// every adds a contour of each closed curve to the path, and one of points and the open curves.
func every(path *draw.Path) {
	path.Circle(geom.Circ(geom.Pt(3.0, 3.0), 2.0))
	path.Capsule(geom.Cap(geom.Pt(1.0, 1.0), geom.Pt(6.0, 3.0), 1.5))
	path.Sector(quarter.Sector())
	path.Ellipse(geom.Ell(geom.Pt(4.0, 3.0), geom.Sz(3.0, 1.5), 0.4))
	path.PointXY(0, 0)
	path.Arc(quarter)
	path.QuadraticBezier(geom.QuadraticBezier[float64]{Start: geom.Pt(0.0, 5.0), Control: geom.Pt(4.0, 8.0), End: geom.Pt(8.0, 0.0)})
	path.CubicBezier(geom.CubicBezier[float64]{Start: geom.Pt(8.0, 0.0), Control1: geom.Pt(0.0, 8.0), Control2: geom.Pt(8.0, -8.0), End: geom.Pt(9.0, 0.0)})
}

var (
	zigzag  = []geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(4.0, 2.0), geom.Pt(8.0, 0.0), geom.Pt(8.0, 6.0)}
	quarter = geom.Ac(geom.Pt(0.0, 0.0), 5.0, 0, geom.Pi/2)
)
