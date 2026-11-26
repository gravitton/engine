package draw_test

import (
	"slices"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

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

		assert.Equal(t, contours(&path), []shape{{points: append(slices.Clone(zigzag), zigzag[0])}})
	})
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

func TestPath_Box(t *testing.T) {
	box := geom.BoxFromMinMax(geom.Pt(1.0, 2.0), geom.Pt(5.0, 4.0))
	var path draw.Path
	path.Box(box)

	assert.Equal(t, contours(&path), []shape{{points: slices.Collect(box.Vertices()), closed: true}})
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
			path.Polygon(geom.Pol(zigzag))
			path.Box(geom.BoxFromSize(geom.Sz(2.0, 2.0)))
			path.PointXY(9, 9)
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
		path.Polygon(geom.Pol(zigzag))
		path.Box(geom.BoxFromSize(geom.Sz(2.0, 2.0)))
		path.Polyline(geom.PolLn(zigzag))

		for contour := range path.Contours() {
			assert.Equal(t, geom.PolLn(contour.AppendPolyline(nil, 0.25)).IsClosed(), contour.IsClosed())
		}
	})
	t.Run("a polygon is the polyline less its repeated end", func(t *testing.T) {
		var path draw.Path
		path.Polygon(geom.Pol(zigzag))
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

// contours returns the contours of the path as plain data.
func contours(path *draw.Path) []shape {
	var shapes []shape
	for contour := range path.Contours() {
		shapes = append(shapes, shape{points: contour.AppendPolygon(nil, 0), closed: contour.IsClosed()})
	}

	return shapes
}

var zigzag = []geom.Point[float64]{geom.Pt(0.0, 0.0), geom.Pt(4.0, 2.0), geom.Pt(8.0, 0.0), geom.Pt(8.0, 6.0)}
