package draw

import (
	"iter"

	geom "github.com/gravitton/geometry"
)

// Path is the contours a fill or a stroke draws, built from values of geom, each added by the
// method named for its kind. A closed kind is a contour of its own. A point and an open kind go on
// along the open contour, joined to its end by a straight line where they start elsewhere, and
// start one where none is open. Close closes the open contour and Break ends it open, so the next
// piece starts another.
//
// Unlike the other values of the package, a path changes in place: a game keeps one and rebuilds
// it after Reset, which keeps its memory, so a path rebuilt every frame allocates nothing once it
// has grown. The zero value is empty.
type Path struct {
	contours []contourSpan
	points   []geom.Point[float64]
	open     bool
}

// Contours returns an iterator over the contours, in the order they were added, the open one
// last.
func (p *Path) Contours() iter.Seq[Contour] {
	return func(yield func(Contour) bool) {
		for _, c := range p.contours {
			end := c.first + c.count
			if !yield(Contour{points: p.points[c.first:end:end], closed: c.closed}) {
				return
			}
		}
	}
}

// Point adds the point to the open contour, joined to its end by a straight line, or starts a
// contour at it where none is open. A point equal to the end adds nothing.
func (p *Path) Point(point geom.Point[float64]) {
	if !p.open {
		p.contours = append(p.contours, contourSpan{first: len(p.points)})
		p.open = true
	}

	last := &p.contours[len(p.contours)-1]
	if last.count > 0 && p.points[last.first+last.count-1] == point {
		return
	}

	p.points = append(p.points, point)
	last.count++
}

// PointXY adds the point of the coordinates, as Point does.
func (p *Path) PointXY(x, y float64) {
	p.Point(geom.Pt(x, y))
}

// Segment adds the segment to the open contour, from its start to its end, as two points.
func (p *Path) Segment(segment geom.Segment[float64]) {
	p.Point(segment.Start)
	p.Point(segment.End)
}

// Polyline adds the points of the polyline to the open contour, in order. A polyline closed by
// IsClosed stays an open contour, its ends meeting; Close closes it.
func (p *Path) Polyline(polyline geom.Polyline[float64]) {
	for _, point := range polyline.Points {
		p.Point(point)
	}
}

// Polygon adds the polygon as a closed contour of its own, its vertices in order.
func (p *Path) Polygon(polygon geom.Polygon[float64]) {
	p.Break()
	for _, point := range polygon.Points {
		p.Point(point)
	}
	p.Close()
}

// Box adds the box as a closed contour of its own, its corners in the order of Box.Vertices.
func (p *Path) Box(box geom.Box[float64]) {
	p.Break()
	for corner := range box.Vertices() {
		p.Point(corner)
	}
	p.Close()
}

// Rectangle adds the rectangle as a closed contour of its own, its corners in the order of
// Rectangle.Vertices.
func (p *Path) Rectangle(rectangle geom.Rectangle[float64]) {
	p.Break()
	for corner := range rectangle.Vertices() {
		p.Point(corner)
	}
	p.Close()
}

// RegularPolygon adds the regular polygon as a closed contour of its own, its vertices in the order
// of RegularPolygon.Vertices.
func (p *Path) RegularPolygon(polygon geom.RegularPolygon[float64]) {
	p.Break()
	for vertex := range polygon.Vertices() {
		p.Point(vertex)
	}
	p.Close()
}

// Path adds the contours of the given path as they are, after the contours of this one, its open
// contour left open.
func (p *Path) Path(path *Path) {
	open := path.open
	p.Break()
	offset := len(p.points)
	p.points = append(p.points, path.points...)
	for _, c := range path.contours {
		p.contours = append(p.contours, contourSpan{first: c.first + offset, count: c.count, closed: c.closed})
	}
	p.open = open
}

// Close closes the open contour, its end joined to its start, so the next piece starts another. An
// end equal to the start is dropped. With no open contour it does nothing.
func (p *Path) Close() {
	if !p.open {
		return
	}

	last := &p.contours[len(p.contours)-1]
	if last.count > 1 && p.points[last.first+last.count-1] == p.points[last.first] {
		p.points = p.points[:len(p.points)-1]
		last.count--
	}
	last.closed = true
	p.open = false
}

// Break ends the open contour where it is, open, so the next piece starts another. With no open
// contour it does nothing.
func (p *Path) Break() {
	p.open = false
}

// Reset empties the path, keeping its memory.
func (p *Path) Reset() {
	p.contours = p.contours[:0]
	p.points = p.points[:0]
	p.open = false
}

// IsEmpty reports whether the path has no contour.
func (p *Path) IsEmpty() bool {
	return len(p.contours) == 0
}

// contourSpan is where a contour lies in the points of its path, the first of them and how many,
// and whether its last point joins its first.
type contourSpan struct {
	first  int
	count  int
	closed bool
}

// Contour is one contour of a path: points joined by straight lines, closed or open. Its points
// are the path's, borrowed until the path changes.
type Contour struct {
	points []geom.Point[float64]
	closed bool
}

// IsClosed reports whether the end of the contour joins its start.
func (c Contour) IsClosed() bool {
	return c.closed
}

// AppendPolygon appends the points of the contour, as the vertices of a polygon whose last vertex
// joins its first, to dst and returns the extended slice; an open contour is taken as closed. The
// tolerance is how far the points may lie from a curve of the contour, and a contour of straight
// lines ignores it.
func (c Contour) AppendPolygon(dst []geom.Point[float64], tolerance float64) []geom.Point[float64] {
	return append(dst, c.points...)
}

// AppendPolyline appends the points of the contour, as a polyline, to dst and returns the extended
// slice; a closed contour ends at its first point again, so the polyline is closed by
// Polyline.IsClosed. The tolerance is how far the points may lie from a curve of the contour, and a
// contour of straight lines ignores it.
func (c Contour) AppendPolyline(dst []geom.Point[float64], tolerance float64) []geom.Point[float64] {
	dst = append(dst, c.points...)
	if c.closed && len(c.points) > 1 {
		dst = append(dst, c.points[0])
	}

	return dst
}
