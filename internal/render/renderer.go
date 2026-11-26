// Package render turns the draws a display frame recorded into the triangles of a driver's frame:
// it keeps copies of their paths for the frame and sorts and batches them.
package render

import (
	"cmp"
	"image/color"
	"slices"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// maxVertices is the most vertices one draw spans, the most its 16-bit indices reach.
const maxVertices = 1 << 16

// tolerance is how far, in pixels on the screen, the points of a path may lie from its curves.
const tolerance = 0.25

// Renderer moves the clears and draws of a display frame into the frame of a driver. The zero
// value is ready to use.
type Renderer struct {
	keys      []sortKey
	points    []geom.Point[float64]
	triangles []int
	vertices  []driver.Vertex
	slots     []int32
	used      []int
	stroker   stroker
}

// Flush appends the clears, premultiplied, and the triangles of the commands to the frame, keeping
// what it holds.
//
// The clears keep the order given. The commands follow their layer, then their order, then the
// order given, and run in as few draws as they fit: a draw ends where the texture changes or its
// vertices are full. A command of a path fills or strokes it, with the zero texture, and any other
// draws its sprite. A fill triangulates every contour on its own, so contours that overlap blend
// twice and one that crosses itself is filled in part, and a stroke overlaps itself on the inner
// side of a corner. A contour too large for one draw goes on into the next, each copying the
// vertices its triangles use.
func (r *Renderer) Flush(clears []draw.Color, commands []draw.Command, frame *driver.Frame) {
	for _, c := range clears {
		frame.Clears = append(frame.Clears, driver.Clear{Color: r.premultiplied(c)})
	}

	r.keys = slices.Grow(r.keys[:0], len(commands))[:len(commands)]
	for i := range r.keys {
		r.keys[i] = r.key(&commands[i], i)
	}
	slices.SortFunc(r.keys, sortKey.compare)
	for _, k := range r.keys {
		r.batch(&commands[k.index()], frame)
	}
}

// key returns where the command lands in the frame, from the index it was given at.
func (r *Renderer) key(command *draw.Command, index int) sortKey {
	return sortKey{
		high: uint64(command.Layer)<<32 | uint64(uint32(command.Style.Order)^(1<<31)),
		low:  uint64(index),
	}
}

// batch appends the triangles of the command to the frame.
func (r *Renderer) batch(command *draw.Command, frame *driver.Frame) {
	if !command.Path.IsEmpty() {
		if command.Stroke.Width > 0 {
			r.batchStroke(command, frame)

			return
		}

		r.batchFill(command, frame)

		return
	}

	r.batchSprite(command, frame)
}

// batchFill appends the triangles that fill every contour of the path of the command.
func (r *Renderer) batchFill(command *draw.Command, frame *driver.Frame) {
	flatness := r.flatness(command)
	for contour := range command.Path.Contours() {
		r.points = contour.AppendPolygon(r.points[:0], flatness)
		r.triangulate()
		r.batchTriangles(r.points, r.triangles, command, frame)
	}
}

// triangulate replaces the triangles with those that fill the polygon of the points: a fan from
// its first vertex where it is convex, and none where it encloses no area.
func (r *Renderer) triangulate() {
	r.triangles = r.triangles[:0]
	polygon := geom.Pol(r.points)
	if polygon.Area() == 0 {
		return
	}

	if !polygon.IsConvex() {
		r.triangles = polygon.AppendTriangulate(r.triangles)

		return
	}

	for i := 2; i < len(r.points); i++ {
		r.triangles = append(r.triangles, 0, i-1, i)
	}
}

// batchStroke appends the triangles that stroke every contour of the path of the command.
func (r *Renderer) batchStroke(command *draw.Command, frame *driver.Frame) {
	flatness := r.flatness(command)
	for contour := range command.Path.Contours() {
		r.points = contour.AppendPolyline(r.points[:0], flatness)
		r.stroker.stroke(r.points, contour.IsClosed(), command.Stroke, flatness)
		r.batchTriangles(r.stroker.points, r.stroker.triangles, command, frame)
	}
}

// flatness returns the tolerance in the space of the path of the command: the tolerance on the
// screen divided by the most its transform stretches a length, so a curve stays as smooth however
// it is zoomed. A transform that collapses the path gives an infinite one, the fewest points.
func (r *Renderer) flatness(command *draw.Command) float64 {
	return tolerance / command.Transform.MaxScale()
}

// batchTriangles appends the triangles, of indices into the points, mapped by the transform of the
// command and colored with its tint, to the last draw of the frame where they fit, or to new draws
// of the zero texture.
func (r *Renderer) batchTriangles(points []geom.Point[float64], triangles []int, command *draw.Command, frame *driver.Frame) {
	if len(triangles) == 0 {
		return
	}

	tint := r.premultiplied(command.Style.Tint)
	r.vertices = r.vertices[:0]
	for _, point := range points {
		r.vertices = append(r.vertices, driver.Vertex{Position: point.Cast[float32]().Transform(command.Transform), Color: tint})
	}

	if len(r.vertices) > maxVertices {
		r.batchSplit(triangles, frame)

		return
	}

	run := r.run(frame, 0, len(r.vertices))
	base := uint16(run.Vertices.Count)
	frame.Vertices = append(frame.Vertices, r.vertices...)
	for _, index := range triangles {
		frame.Indices = append(frame.Indices, base+uint16(index))
	}
	run.Vertices.Count += uint32(len(r.vertices))
	run.Indices.Count += uint32(len(triangles))
}

// batchSplit appends the triangles, of indices into the vertices, to as many draws as they fill,
// each copying the vertices its triangles use. The slots hold where a vertex is in the current
// draw, -1 where it is not yet, and used the vertices that are.
func (r *Renderer) batchSplit(triangles []int, frame *driver.Frame) {
	r.slots = slices.Grow(r.slots[:0], len(r.vertices))[:len(r.vertices)]
	for i := range r.slots {
		r.slots[i] = -1
	}

	r.used = r.used[:0]
	run := r.run(frame, 0, 3)
	for i := 0; i < len(triangles); i += 3 {
		triangle := triangles[i : i+3]
		if int(run.Vertices.Count)+r.missing(triangle) > maxVertices {
			for _, vertex := range r.used {
				r.slots[vertex] = -1
			}
			r.used = r.used[:0]
			run = r.run(frame, 0, maxVertices)
		}

		for _, vertex := range triangle {
			if r.slots[vertex] < 0 {
				r.slots[vertex] = int32(run.Vertices.Count)
				r.used = append(r.used, vertex)
				frame.Vertices = append(frame.Vertices, r.vertices[vertex])
				run.Vertices.Count++
			}
			frame.Indices = append(frame.Indices, uint16(r.slots[vertex]))
		}
		run.Indices.Count += 3
	}
}

// missing returns how many vertices of the triangle the current draw has no slot for yet.
func (r *Renderer) missing(triangle []int) int {
	count := 0
	for _, vertex := range triangle {
		if r.slots[vertex] < 0 {
			count++
		}
	}

	return count
}

// batchSprite appends the quad of the sprite of the command to the last draw of the frame, or to a
// new one where the last is of another texture or full.
func (r *Renderer) batchSprite(command *draw.Command, frame *driver.Frame) {
	run := r.run(frame, command.Sprite.Texture.ID, 4)
	base := uint16(run.Vertices.Count)
	frame.Vertices = r.appendQuad(frame.Vertices, command)
	frame.Indices = append(frame.Indices, base, base+1, base+2, base, base+2, base+3)
	run.Vertices.Count += 4
	run.Indices.Count += 6
}

// run returns the last draw of the frame, or a new one where the last is of another texture or has
// no room for the count of vertices.
func (r *Renderer) run(frame *driver.Frame, texture driver.TextureID, count int) *driver.Draw {
	last := len(frame.Draws) - 1
	if last < 0 || frame.Draws[last].Texture != texture || int(frame.Draws[last].Vertices.Count)+count > maxVertices {
		frame.Draws = append(frame.Draws, driver.Draw{
			Texture:  texture,
			Vertices: driver.Span{First: uint32(len(frame.Vertices))},
			Indices:  driver.Span{First: uint32(len(frame.Indices))},
		})
		last++
	}

	return &frame.Draws[last]
}

// appendQuad appends the corners of the sprite of the command, centered on the origin of its
// transform and clockwise from its top-left, each with the texel of its region at that corner, to
// vertices and returns the extended slice.
func (r *Renderer) appendQuad(vertices []driver.Vertex, command *draw.Command) []driver.Vertex {
	region := command.Sprite.Region.Cast[float32]()
	w, h := region.Size().Scale(0.5).XY()
	transform := command.Transform
	tint := r.premultiplied(command.Style.Tint)

	return append(vertices,
		driver.Vertex{Position: geom.Pt(-w, -h).Transform(transform), Texel: region.Min, Color: tint},
		driver.Vertex{Position: geom.Pt(w, -h).Transform(transform), Texel: geom.Pt(region.Max.X, region.Min.Y), Color: tint},
		driver.Vertex{Position: geom.Pt(w, h).Transform(transform), Texel: region.Max, Color: tint},
		driver.Vertex{Position: geom.Pt(-w, h).Transform(transform), Texel: geom.Pt(region.Min.X, region.Max.Y), Color: tint},
	)
}

// premultiplied returns the color with every channel multiplied by its alpha, as the standard
// library does, the low bits dropped.
func (r *Renderer) premultiplied(c draw.Color) color.RGBA {
	red, green, blue, alpha := c.NRGBA().RGBA()

	return color.RGBA{R: uint8(red >> 8), G: uint8(green >> 8), B: uint8(blue >> 8), A: uint8(alpha >> 8)}
}

// sortKey is where a command lands in the frame, packed so that two comparisons order it: high
// holds its layer in the upper half and its order in the lower, biased so the unsigned half sorts
// as the signed order does; low holds the index it was given at.
type sortKey struct {
	high uint64
	low  uint64
}

// index returns the index the command of the key was given at.
func (k sortKey) index() int {
	return int(k.low)
}

// compare orders the keys by high, then by low.
func (k sortKey) compare(other sortKey) int {
	if k.high != other.high {
		return cmp.Compare(k.high, other.high)
	}

	return cmp.Compare(k.low, other.low)
}
