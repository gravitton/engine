package render

import (
	"math"

	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// defaultMiterLimit is the miter limit of a stroke that sets none, in widths, as SVG's.
const defaultMiterLimit = 4

// stroker turns a line into the triangles of its stroke: a quad along every edge, a wedge on the
// outer side of every corner and a quad or a fan past each end of an open line its cap reaches. The
// pieces overlap on the inner side of a corner, and the scratch is kept for the next line.
type stroker struct {
	points    []geom.Point[float64]
	triangles []int
	half      float64
	tolerance float64
	join      draw.Join
	cap       draw.Cap
	mitered   float64
}

// stroke replaces the points and triangles with the stroke of the line, of points with no two
// equal in a row, a closed one ending at its first point again; a line of fewer than two points
// gives none. A round join or cap lies within the tolerance of its arc.
func (s *stroker) stroke(line []geom.Point[float64], closed bool, stroke draw.Stroke, tolerance float64) {
	s.points, s.triangles = s.points[:0], s.triangles[:0]
	s.half, s.tolerance, s.join, s.cap = stroke.Width/2, tolerance, stroke.Join, stroke.Cap
	s.mitered = s.miterThreshold(stroke.MiterLimit)

	n := len(line)
	if closed && n > 1 {
		n--
		line = line[:n]
	}
	if n < 2 {
		return
	}

	edges, first, last := n-1, 1, n-1
	if closed {
		edges, first, last = n, 0, n
	}
	for i := range edges {
		s.edge(line[i], line[(i+1)%n])
	}
	for i := first; i < last; i++ {
		s.corner(line[i], s.normal(line, (i+n-1)%n), s.normal(line, i))
	}
	if !closed {
		s.ends(line)
	}
}

// miterThreshold returns the least sum of one and the cosine of a turn between two edges that is
// mitered under the limit: a miter reaches the inverse of the square root of half that sum, in
// widths.
func (s *stroker) miterThreshold(limit float64) float64 {
	if limit == 0 {
		limit = defaultMiterLimit
	}
	limit = max(limit, 1)

	return 2 / float64(limit*limit)
}

// normal returns the unit normal of the edge from the point at the index to the next, the first
// point following the last.
func (s *stroker) normal(line []geom.Point[float64], index int) geom.Vector[float64] {
	return line[(index+1)%len(line)].Subtract(line[index]).Normalize().Normal()
}

// edge adds the quad of the band along the edge from a to b.
func (s *stroker) edge(a, b geom.Point[float64]) {
	offset := b.Subtract(a).Normalize().Normal().Multiply(s.half)
	s.quad(a.Add(offset), b.Add(offset), b.Add(offset.Negate()), a.Add(offset.Negate()))
}

// corner adds the wedge that joins the bands of the edges before and after the point, of the unit
// normals, on the outer side of the turn: a fan of the arc between the sides where it is round, a
// bevel, or a miter where the turn is gentle enough for the limit. A corner going straight on adds
// nothing, and one turning straight back adds only the half circle of a round join, ahead of it.
func (s *stroker) corner(point geom.Point[float64], before, after geom.Vector[float64]) {
	turn, dot := before.Cross(after), before.Dot(after)
	if turn == 0 && dot > 0 {
		return
	}

	side := s.half
	if turn > 0 {
		side = -side
	}

	if s.join == draw.JoinRound {
		sweep := math.Atan2(turn, dot)
		if turn == 0 {
			sweep = -math.Pi
		}
		s.fan(geom.Ac(point, s.half, before.Multiply(side).Angle(), sweep))

		return
	}
	if turn == 0 {
		return
	}

	a, b := point.Add(before.Multiply(side)), point.Add(after.Multiply(side))
	sum := 1 + dot
	if s.join == draw.JoinMiter && sum >= s.mitered {
		s.quad(point, a, point.Add(before.Add(after).Multiply(side/sum)), b)

		return
	}

	s.triangle(point, a, b)
}

// ends adds the caps of the open line at its first and its last point.
func (s *stroker) ends(line []geom.Point[float64]) {
	switch s.cap {
	case draw.CapButt:
	case draw.CapSquare:
		s.square(line[0], line[1])
		s.square(line[len(line)-1], line[len(line)-2])
	case draw.CapRound:
		s.round(line[0], line[1])
		s.round(line[len(line)-1], line[len(line)-2])
	}
}

// square adds the quad that reaches half the width past the end, away from the point next to it.
func (s *stroker) square(end, next geom.Point[float64]) {
	along := end.Subtract(next).Normalize().Multiply(s.half)
	offset := along.Normal()
	s.quad(end.Add(offset), end.Add(offset).Add(along), end.Add(offset.Negate()).Add(along), end.Add(offset.Negate()))
}

// round adds the fan of the half circle of half the width about the end, away from the point next
// to it.
func (s *stroker) round(end, next geom.Point[float64]) {
	s.fan(geom.Ac(end, s.half, end.Subtract(next).Normal().Angle(), -math.Pi))
}

// fan adds the triangles from the center of the arc to each chord of it within the tolerance.
func (s *stroker) fan(arc geom.Arc[float64]) {
	center := len(s.points)
	s.points = arc.AppendPolyline(append(s.points, arc.Center), s.tolerance)
	for i := center + 2; i < len(s.points); i++ {
		s.triangles = append(s.triangles, center, i-1, i)
	}
}

// quad adds the quad of the corners in order, as two triangles.
func (s *stroker) quad(a, b, c, d geom.Point[float64]) {
	base := len(s.points)
	s.points = append(s.points, a, b, c, d)
	s.triangles = append(s.triangles, base, base+1, base+2, base, base+2, base+3)
}

// triangle adds the triangle of the corners.
func (s *stroker) triangle(a, b, c geom.Point[float64]) {
	base := len(s.points)
	s.points = append(s.points, a, b, c)
	s.triangles = append(s.triangles, base, base+1, base+2)
}
