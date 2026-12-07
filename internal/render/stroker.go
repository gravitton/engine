package render

import (
	"math"

	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// defaultMiterLimit is the miter limit of a stroke that sets none, in widths, as SVG's.
const defaultMiterLimit = 4

// stroker turns a line into the pieces of its stroke in a mesh: a quad along every edge, a wedge on
// the outer side of every corner and a quad or a fan past each end of an open line its cap reaches,
// each faded along the edges that lie on the outside of the stroke. The pieces overlap on the inner
// side of a corner, and the scratch is kept for the next line.
type stroker struct {
	mesh      *mesh
	corners   []geom.Point[float64]
	outer     []bool
	half      float64
	tolerance float64
	fringe    float64
	join      draw.Join
	cap       draw.Cap
	closed    bool
	mitered   float64
}

// stroke adds the stroke of the line, of points with no two equal in a row, a closed one ending at
// its first point again, to the mesh; a line of fewer than two points adds none. A round join or
// cap lies within the tolerance of its arc, and the outside of the stroke fades over the pixel.
func (s *stroker) stroke(mesh *mesh, line []geom.Point[float64], closed bool, stroke draw.Stroke, pixel float64) {
	s.mesh, s.closed = mesh, closed
	s.half, s.tolerance, s.fringe, s.join, s.cap = stroke.Width/2, tolerance*pixel, pixel, stroke.Join, stroke.Cap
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
		s.edge(line[i], line[(i+1)%n], s.isOuterEnd(i == 0), s.isOuterEnd(i == edges-1))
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

// isOuterEnd reports whether the end of an edge lies on the outside of the stroke: where it is an
// end of the line, the line is open and its caps are butt.
func (s *stroker) isOuterEnd(end bool) bool {
	return end && !s.closed && s.cap == draw.CapButt
}

// edge adds the quad of the band along the edge from a to b, its sides outer and each of its ends
// outer where it ends the stroke.
func (s *stroker) edge(a, b geom.Point[float64], start, end bool) {
	offset := b.Subtract(a).Normalize().Normal().Multiply(s.half)
	s.quad([4]geom.Point[float64]{a.Add(offset), b.Add(offset), b.Add(offset.Negate()), a.Add(offset.Negate())}, [4]bool{true, end, true, start})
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
		sweep := geom.Vec(dot, turn).Angle()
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
		s.quad([4]geom.Point[float64]{point, a, point.Add(before.Add(after).Multiply(side / sum)), b}, [4]bool{false, true, true, false})

		return
	}

	s.triangle([3]geom.Point[float64]{point, a, b}, [3]bool{false, true, false})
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
	s.quad([4]geom.Point[float64]{end.Add(offset), end.Add(offset).Add(along), end.Add(offset.Negate()).Add(along), end.Add(offset.Negate())}, [4]bool{true, true, true, false})
}

// round adds the fan of the half circle of half the width about the end, away from the point next
// to it.
func (s *stroker) round(end, next geom.Point[float64]) {
	s.fan(geom.Ac(end, s.half, end.Subtract(next).Normal().Angle(), -math.Pi))
}

// fan adds the fan from the center of the arc to each chord of it within the tolerance, the chords
// outer.
func (s *stroker) fan(arc geom.Arc[float64]) {
	s.corners = arc.AppendPolyline(append(s.corners[:0], arc.Center), s.tolerance)
	s.outer = append(s.outer[:0], false)
	for range len(s.corners) - 2 {
		s.outer = append(s.outer, true)
	}
	s.outer = append(s.outer, false)
	s.mesh.convex(s.corners, s.outer, s.fringe)
}

// quad adds the quad of the corners in order, its edges outer where outer says so, the edge at an
// index running from the corner at it to the next.
func (s *stroker) quad(corners [4]geom.Point[float64], outer [4]bool) {
	s.mesh.convex(corners[:], outer[:], s.fringe)
}

// triangle adds the triangle of the corners, its edges outer as a quad's are.
func (s *stroker) triangle(corners [3]geom.Point[float64], outer [3]bool) {
	s.mesh.convex(corners[:], outer[:], s.fringe)
}
