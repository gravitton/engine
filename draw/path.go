package draw

import (
	"iter"
	"math"
	"slices"

	geom "github.com/gravitton/geometry"
)

// Path is the contours a fill or a stroke draws, built from values of geom, each added by the
// method named for its kind. A closed kind is a contour of its own. A point and an open kind go on
// along the open contour, joined to its end by a straight line where they start elsewhere, and
// start one where none is open. Close closes the open contour and Break ends it open, so the next
// piece starts another. A curve is kept and flattened only when a contour is read.
//
// Unlike the other values of the package, a path changes in place: a game keeps one and rebuilds
// it after Reset, which keeps its memory, so a path rebuilt every frame allocates nothing once it
// has grown. The zero value is empty.
type Path struct {
	contours []contourSpan
	pieces   []piece
	points   []geom.Point[float64]
	arcs     []geom.Arc[float64]
	beziers  []geom.CubicBezier[float64]
	ellipses []geom.Ellipse[float64]
	open     bool
}

// Contours returns an iterator over the contours, in the order they were added, the open one
// last.
func (p *Path) Contours() iter.Seq[Contour] {
	return func(yield func(Contour) bool) {
		for _, c := range p.contours {
			if !yield(Contour{path: p, span: c}) {
				return
			}
		}
	}
}

// Point adds the point to the open contour, joined to its end by a straight line, or starts a
// contour at it where none is open. A point equal to the end adds nothing.
func (p *Path) Point(point geom.Point[float64]) {
	if p.open {
		if last := &p.pieces[len(p.pieces)-1]; last.kind == piecePoints {
			p.points = append(p.points, point)
			last.count++

			return
		}
	}

	p.add(piece{kind: piecePoints, index: len(p.points), count: 1})
	p.points = append(p.points, point)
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

// Arc adds the arc to the open contour, from its start to its end.
func (p *Path) Arc(arc geom.Arc[float64]) {
	p.add(p.arcPiece(pieceArc, arc))
}

// QuadraticBezier adds the curve to the open contour, from its start to its end.
func (p *Path) QuadraticBezier(curve geom.QuadraticBezier[float64]) {
	p.CubicBezier(curve.CubicBezier())
}

// CubicBezier adds the curve to the open contour, from its start to its end.
func (p *Path) CubicBezier(curve geom.CubicBezier[float64]) {
	p.add(piece{kind: pieceBezier, index: len(p.beziers)})
	p.beziers = append(p.beziers, curve)
}

// Circle adds the circle as a closed contour of its own, from the point at angle zero by
// increasing angle.
func (p *Path) Circle(circle geom.Circle[float64]) {
	p.shape(p.arcPiece(pieceCircle, circle.Arc(0, 2*math.Pi)))
}

// Capsule adds the capsule as a closed contour of its own, its half circles joined by its sides,
// from the half circle about the end of its segment by increasing angle.
func (p *Path) Capsule(capsule geom.Capsule[float64]) {
	angle := capsule.Segment.Angle()
	p.Break()
	p.Arc(geom.Ac(capsule.Segment.End, capsule.Radius, angle-math.Pi/2, math.Pi))
	p.Arc(geom.Ac(capsule.Segment.Start, capsule.Radius, angle+math.Pi/2, math.Pi))
	p.Close()
}

// Sector adds the sector as a closed contour of its own: its center, then its arc, the whole disc
// leaving out the center.
func (p *Path) Sector(sector geom.Sector[float64]) {
	p.shape(p.arcPiece(pieceSector, sector.Arc()))
}

// Ellipse adds the ellipse as a closed contour of its own, from the end of its width semi-axis by
// increasing angle.
func (p *Path) Ellipse(ellipse geom.Ellipse[float64]) {
	p.shape(piece{kind: pieceEllipse, index: len(p.ellipses)})
	p.ellipses = append(p.ellipses, ellipse)
}

// Polygon adds the polygon as a closed contour of its own, its vertices in order.
func (p *Path) Polygon(polygon geom.Polygon[float64]) {
	p.Break()
	for _, point := range polygon.Points {
		p.Point(point)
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

// Box adds the box as a closed contour of its own, its corners in the order of Box.Vertices.
func (p *Path) Box(box geom.Box[float64]) {
	p.Break()
	for corner := range box.Vertices() {
		p.Point(corner)
	}
	p.Close()
}

// ChamferedBox adds the box with its corners cut by the length along each side as a closed contour
// of its own, from the top of its left side, clockwise as drawn on a screen with Y pointing down: a
// cut held to half the shorter side, and the box itself for a cut of none or less.
func (p *Path) ChamferedBox(box geom.Box[float64], cut float64) {
	p.ChamferedCorners(box, cut, Corners{})
}

// ChamferedCorners adds the box with the corners of the set cut and the others kept square, as
// ChamferedBox cuts them all.
func (p *Path) ChamferedCorners(box geom.Box[float64], cut float64, corners Corners) {
	cut = p.cornerOf(box, cut)
	if cut == 0 {
		p.Box(box)
		return
	}

	p.Break()
	for _, corner := range [...]struct {
		direction  geom.Direction
		at         geom.Point[float64]
		start, end geom.Vector[float64]
	}{
		{geom.DirectionUpLeft, box.Min, geom.Vec(0, cut), geom.Vec(cut, 0)},
		{geom.DirectionUpRight, geom.Pt(box.Max.X, box.Min.Y), geom.Vec(-cut, 0), geom.Vec(0, cut)},
		{geom.DirectionDownRight, box.Max, geom.Vec(0, -cut), geom.Vec(-cut, 0)},
		{geom.DirectionDownLeft, geom.Pt(box.Min.X, box.Max.Y), geom.Vec(cut, 0), geom.Vec(0, -cut)},
	} {
		if !corners.Has(corner.direction) {
			p.Point(corner.at)
			continue
		}

		p.Point(corner.at.Add(corner.start))
		p.Point(corner.at.Add(corner.end))
	}
	p.Close()
}

// RoundedBox adds the box with its corners rounded to quarter circles of the radius as a closed
// contour of its own, from the top of its left side, clockwise as drawn on a screen with Y pointing
// down: a radius held to half the shorter side, and the box itself for a radius of none or less.
func (p *Path) RoundedBox(box geom.Box[float64], radius float64) {
	radius = p.cornerOf(box, radius)
	if radius == 0 {
		p.Box(box)
		return
	}

	p.Break()
	p.Arc(geom.Ac(geom.Pt(box.Min.X+radius, box.Min.Y+radius), radius, math.Pi, math.Pi/2))
	p.Arc(geom.Ac(geom.Pt(box.Max.X-radius, box.Min.Y+radius), radius, 3*math.Pi/2, math.Pi/2))
	p.Arc(geom.Ac(geom.Pt(box.Max.X-radius, box.Max.Y-radius), radius, 0, math.Pi/2))
	p.Arc(geom.Ac(geom.Pt(box.Min.X+radius, box.Max.Y-radius), radius, math.Pi/2, math.Pi/2))
	p.Close()
}

// Path adds the contours of the given path as they are, after the contours of this one, its open
// contour left open.
func (p *Path) Path(path *Path) {
	open := path.open
	p.Break()

	offsets, first := p.lengths(), len(p.pieces)
	p.points = append(p.points, path.points...)
	p.arcs = append(p.arcs, path.arcs...)
	p.beziers = append(p.beziers, path.beziers...)
	p.ellipses = append(p.ellipses, path.ellipses...)
	for _, piece := range path.pieces {
		piece.index += offsets[piece.kind]
		p.pieces = append(p.pieces, piece)
	}
	for _, c := range path.contours {
		c.first += first
		p.contours = append(p.contours, c)
	}
	p.open = open
}

// Close closes the open contour, its end joined to its start, so the next piece starts another. An
// end equal to the start is drawn once. With no open contour it does nothing.
func (p *Path) Close() {
	if !p.open {
		return
	}

	p.contours[len(p.contours)-1].closed = true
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
	p.pieces = p.pieces[:0]
	p.points = p.points[:0]
	p.arcs = p.arcs[:0]
	p.beziers = p.beziers[:0]
	p.ellipses = p.ellipses[:0]
	p.open = false
}

// IsEmpty reports whether the path has no contour.
func (p *Path) IsEmpty() bool {
	return len(p.contours) == 0
}

// cornerOf returns how far a corner of the box reaches along each side for the length: no farther
// than half the shorter side, and nothing for a length of none or less or a box turned inside out.
func (p *Path) cornerOf(box geom.Box[float64], length float64) float64 {
	if length <= 0 || math.IsNaN(length) {
		return 0
	}

	return max(min(length, box.Width()/2, box.Height()/2), 0)
}

// add adds the piece to the open contour, starting one where none is open.
func (p *Path) add(piece piece) {
	if !p.open {
		p.contours = append(p.contours, contourSpan{first: len(p.pieces)})
		p.open = true
	}

	p.contours[len(p.contours)-1].count++
	p.pieces = append(p.pieces, piece)
}

// arcPiece stores the arc and returns the piece of the kind that reads it.
func (p *Path) arcPiece(kind pieceKind, arc geom.Arc[float64]) piece {
	p.arcs = append(p.arcs, arc)

	return piece{kind: kind, index: len(p.arcs) - 1}
}

// shape adds the piece as a closed contour of its own.
func (p *Path) shape(piece piece) {
	p.Break()
	p.add(piece)
	p.Close()
}

// lengths returns how many values each kind of piece indexes, so the pieces of another path
// appended after them are moved past them.
func (p *Path) lengths() [pieceKinds]int {
	return [pieceKinds]int{
		piecePoints:  len(p.points),
		pieceArc:     len(p.arcs),
		pieceCircle:  len(p.arcs),
		pieceSector:  len(p.arcs),
		pieceBezier:  len(p.beziers),
		pieceEllipse: len(p.ellipses),
	}
}

// appendPiece appends the points of the piece, its curve flattened within the tolerance, to dst
// and returns the extended slice.
func (p *Path) appendPiece(dst []geom.Point[float64], piece piece, tolerance float64) []geom.Point[float64] {
	switch piece.kind {
	case piecePoints:
		dst = append(dst, p.points[piece.index:piece.index+piece.count]...)
	case pieceArc:
		dst = p.arcs[piece.index].AppendPolyline(dst, tolerance)
	case pieceCircle:
		dst = p.arcs[piece.index].Circle().AppendPolygon(dst, tolerance)
	case pieceSector:
		dst = p.arcs[piece.index].Sector().AppendPolygon(dst, tolerance)
	case pieceBezier:
		dst = p.beziers[piece.index].AppendPolyline(dst, tolerance)
	case pieceEllipse:
		dst = p.ellipses[piece.index].AppendPolygon(dst, tolerance)
	}

	return dst
}

// contourSpan is where a contour lies in the pieces of its path, the first of them and how many,
// and whether its last point joins its first.
type contourSpan struct {
	first  int
	count  int
	closed bool
}

// piece is one value a contour is built from: a run of points, the count of them from the index,
// or the value of its kind at the index.
type piece struct {
	kind  pieceKind
	index int
	count int
}

// pieceKind is the kind of value a piece is, and so the values of the path it indexes: an arc, a
// circle and a sector are all kept as arcs.
type pieceKind uint8

const (
	piecePoints pieceKind = iota
	pieceArc
	pieceCircle
	pieceSector
	pieceBezier
	pieceEllipse

	pieceKinds
)

// Contour is one contour of a path: its pieces joined by straight lines, closed or open. It reads
// the path, borrowed until the path changes.
type Contour struct {
	path *Path
	span contourSpan
}

// IsClosed reports whether the end of the contour joins its start.
func (c Contour) IsClosed() bool {
	return c.span.closed
}

// AppendPolygon appends the points of the contour, as the vertices of a polygon whose last vertex
// joins its first, to dst and returns the extended slice; an open contour is taken as closed. Its
// curves are flattened to lie within the tolerance of them, and no point equals the one before it
// or, last, the first.
func (c Contour) AppendPolygon(dst []geom.Point[float64], tolerance float64) []geom.Point[float64] {
	from := len(dst)
	dst = c.appendPoints(dst, tolerance)

	return c.trimmed(dst, from)
}

// AppendPolyline appends the points of the contour, as a polyline, to dst and returns the extended
// slice; a closed contour ends at its first point again, so the polyline is closed by
// Polyline.IsClosed. Its curves are flattened to lie within the tolerance of them, and no point
// equals the one before it.
func (c Contour) AppendPolyline(dst []geom.Point[float64], tolerance float64) []geom.Point[float64] {
	from := len(dst)
	dst = c.appendPoints(dst, tolerance)
	if !c.span.closed {
		return dst
	}

	dst = c.trimmed(dst, from)
	if len(dst)-from > 1 {
		dst = append(dst, dst[from])
	}

	return dst
}

// appendPoints appends the points of every piece of the contour, in order, to dst, leaving out a
// point equal to the one before it, and returns the extended slice.
func (c Contour) appendPoints(dst []geom.Point[float64], tolerance float64) []geom.Point[float64] {
	from := len(dst)
	for _, piece := range c.path.pieces[c.span.first : c.span.first+c.span.count] {
		start := max(len(dst)-1, from)
		dst = c.path.appendPiece(dst, piece, tolerance)
		dst = dst[:start+len(slices.Compact(dst[start:]))]
	}

	return dst
}

// trimmed returns the points from the index on without a last point equal to the first.
func (c Contour) trimmed(dst []geom.Point[float64], from int) []geom.Point[float64] {
	if last := len(dst) - 1; last > from && dst[last] == dst[from] {
		return dst[:last]
	}

	return dst
}
