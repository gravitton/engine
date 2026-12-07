package render

import geom "github.com/gravitton/geometry"

// leastMiter keeps a sharp corner between two outer edges from moving far: the miter it moves along
// is divided by one plus the cosine of its turn, never by less than this, so it moves at most four
// times as far as its edges.
const leastMiter = 1.0 / 8

// leastSine keeps a corner with one outer edge from sliding far along its other edge: where the
// sine between the two is below this, the corner moves along the normal of the outer edge instead,
// so it moves at most four times as far as the edge.
const leastSine = 1.0 / 4

// mesh is the triangles of a fill or a stroke with their edges faded: the points, whether each is
// covered by the tint or transparent, and the triangles of indices into the points. A piece added
// to it is pulled in by half the fringe along its outer edges, and a strip of the fringe fades from
// there to as far out, so its outer edges lie in the middle of the fade.
type mesh struct {
	points    []geom.Point[float64]
	covered   []bool
	triangles []int
}

// reset empties the mesh, keeping its memory.
func (m *mesh) reset() {
	m.points, m.covered, m.triangles = m.points[:0], m.covered[:0], m.triangles[:0]
}

// polygon adds the polygon of the corners, every edge of it outer, filled by the triangles of
// indices into the corners, and returns the strength to draw it at. A polygon thinner than the
// fringe is pulled in no further than its area over its perimeter, so it never turns inside out,
// and pushed out by the rest of the fringe; its strength is its area over the coverage of what was
// added, so it is spread over the fringe and as faint as it is thinner. It adds nothing of a
// polygon enclosing no area.
func (m *mesh) polygon(corners []geom.Point[float64], triangles []int, fringe float64) float64 {
	polygon := geom.Pol(corners)
	area := polygon.Area()
	in := min(fringe/2, area/polygon.Perimeter())
	first, ok := m.ring(corners, nil, in, fringe-in)
	if !ok {
		return 0
	}

	from := len(m.triangles)
	for _, index := range triangles {
		m.triangles = append(m.triangles, first+index)
	}
	m.strips(first, len(corners), nil)

	if in < fringe/2 {
		return min(area/m.coverage(from), 1)
	}

	return 1
}

// convex adds the convex polygon of the corners, filled by a fan from its first corner, its edges
// outer where outer says so, the edge at an index running from the corner at it to the next.
func (m *mesh) convex(corners []geom.Point[float64], outer []bool, fringe float64) {
	first, ok := m.ring(corners, outer, fringe/2, fringe/2)
	if !ok {
		return
	}

	for i := 2; i < len(corners); i++ {
		m.triangles = append(m.triangles, first, first+i-1, first+i)
	}
	m.strips(first, len(corners), outer)
}

// ring appends the corners pulled in along their outer edges by in, covered, then pushed out by
// out, transparent, and returns the index of the first; false, appending nothing, for corners
// enclosing no area. A nil outer marks every edge.
func (m *mesh) ring(corners []geom.Point[float64], outer []bool, in, out float64) (int, bool) {
	sense := 1.0
	switch geom.Pol(corners).Winding() {
	case geom.WindingNone:
		return 0, false
	case geom.WindingClockwise:
	case geom.WindingCounterClockwise:
		sense = -1
	}

	first := len(m.points)
	for i, corner := range corners {
		m.points = append(m.points, corner.Add(m.inset(corners, outer, i, sense).Multiply(in)))
		m.covered = append(m.covered, true)
	}
	for i, corner := range corners {
		m.points = append(m.points, corner.Add(m.inset(corners, outer, i, sense).Multiply(-out)))
		m.covered = append(m.covered, false)
	}

	return first, true
}

// strips appends the strip of every outer edge of the ring of the count of corners from the first,
// between its corners pulled in and pushed out.
func (m *mesh) strips(first, count int, outer []bool) {
	for i := range count {
		if !m.isOuter(outer, i) {
			continue
		}

		inner, outside, next := first+i, first+count+i, (i+1)%count
		m.triangles = append(m.triangles, inner, outside, first+count+next, inner, first+count+next, first+next)
	}
}

// inset returns how the corner at the index moves when its outer edges move in by the distance,
// signed so that the normal of an edge's direction turns into the corners. A corner between two
// outer edges moves to where both moved edges meet. A corner with one outer edge slides along its
// other edge onto the moved one. A corner with none stays.
func (m *mesh) inset(corners []geom.Point[float64], outer []bool, index int, distance float64) geom.Vector[float64] {
	n := len(corners)
	previous := (index + n - 1) % n
	before := corners[index].Subtract(corners[previous]).Normalize()
	after := corners[(index+1)%n].Subtract(corners[index]).Normalize()

	switch into, out := m.isOuter(outer, previous), m.isOuter(outer, index); {
	case into && out:
		return before.Normal().Add(after.Normal()).Multiply(distance / max(1+before.Dot(after), leastMiter))
	case into:
		return m.slide(after, before, distance)
	case out:
		return m.slide(before.Negate(), after, distance)
	default:
		return geom.Vector[float64]{}
	}
}

// slide returns the move along the direction that takes a corner the distance off the outer edge
// of the given direction, or the move along the normal of that edge where the direction runs too
// close to it.
func (m *mesh) slide(along, edge geom.Vector[float64], distance float64) geom.Vector[float64] {
	normal := edge.Normal()
	sine := along.Dot(normal)
	if max(sine, -sine) < leastSine {
		return normal.Multiply(distance)
	}

	return along.Multiply(distance / sine)
}

// isOuter reports whether the edge at the index is outer, every edge where outer is nil.
func (m *mesh) isOuter(outer []bool, index int) bool {
	return outer == nil || outer[index]
}

// coverage returns the area the triangles from the index cover, each weighted by the share of its
// corners that are covered.
func (m *mesh) coverage(from int) float64 {
	sum := 0.0
	for i := from; i < len(m.triangles); i += 3 {
		a, b, c := m.points[m.triangles[i]], m.points[m.triangles[i+1]], m.points[m.triangles[i+2]]
		twice := b.Subtract(a).Cross(c.Subtract(a))
		sum += float64(max(twice, -twice) * m.share(m.triangles[i:i+3]) / 2)
	}

	return sum
}

// share returns the share of the corners of the triangle that are covered.
func (m *mesh) share(triangle []int) float64 {
	covered := 0.0
	for _, index := range triangle {
		if m.covered[index] {
			covered++
		}
	}

	return covered / 3
}
