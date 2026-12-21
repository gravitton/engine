// Package render turns the draws a display frame recorded into the triangles of a driver's frame:
// it keeps copies of their paths for the frame and sorts and batches them.
package render

import (
	"cmp"
	"image/color"
	"math"
	"slices"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// maxVertices is the most vertices one draw spans, the most its 16-bit indices reach.
const maxVertices = 1 << 16

// tolerance is how far, in pixels of its target, the points of a path may lie from its curves.
const tolerance = 0.25

// Renderer moves the clears and draws of a display frame into the frame of a driver. The zero
// value is ready to use.
type Renderer struct {
	keys      []sortKey
	passes    []draw.TextureID
	points    []geom.Point[float64]
	triangles []int
	mesh      mesh
	vertices  []driver.Vertex
	split     split
	stroker   stroker
	scale     float64
	pixels    geom.Matrix[float32]
	shapes    []draw.Shape
	targets   []draw.Texture
}

// Flush appends the clears, premultiplied, and the triangles of the commands to the frame, keeping
// what it holds. The commands map onto their targets: the screen of points, each scale pixels of
// the frame wide, or a target in its texels, each of the size the targets give, the screen in its
// pixels for the zero ID. The clip of a command is mapped alike, onto the pixels of the screen
// whose centers lie in it, and cut to its target, the whole target for the zero clip, so every draw
// is clipped to a box of pixels within its target; a command whose clip holds no pixel, or whose
// target the targets do not give, draws nothing. Its desaturation is clamped to one and below to
// zero, NaN read as zero.
//
// The clears keep the order given. The commands into targets come first, those of a target
// together, the targets in the order their first command was given, and the screen's last; within a
// target the commands follow their layer, then their order, then the order given, and run in as few
// draws as they fit: a draw ends where the target, the texture or anything of the style but the
// order and the tint changes, or its vertices are full. A fill or a stroke reads its path and its
// stroke from the shapes, at the place it holds, and draws with the zero texture. A fill
// triangulates every contour on its own, so contours that overlap blend twice and one that crosses
// itself is filled in part, and a stroke overlaps itself on the inner side of a corner. The edges
// of a fill and the outside of a stroke fade out over a pixel of the target, half inside them and
// half outside, measured by the most the transform stretches a length, and a contour or a stroke
// thinner than a pixel is spread over a pixel, as faint as it is thinner. A transform that
// collapses the path draws nothing of it. A contour too large for one draw goes on into the next,
// each copying the vertices its triangles use.
func (r *Renderer) Flush(clears []draw.Clear, commands []draw.Command, shapes []draw.Shape, targets []draw.Texture, scale float64, frame *driver.Frame) {
	r.scale, r.pixels = scale, geom.ScaleMatrix(float32(scale), float32(scale))
	r.shapes, r.targets = shapes, targets
	for _, c := range clears {
		frame.Clears = append(frame.Clears, driver.Clear{Target: c.Target, Color: r.premultiplied(c.Color)})
	}

	r.passes = r.passes[:0]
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
		high: uint64(r.pass(command.Target))<<32 | uint64(command.Layer),
		low:  uint64(uint32(command.Style.Order)^(1<<31))<<32 | uint64(uint32(index)),
	}
}

// pass returns the place of the target among the passes of the frame: the targets in the order
// they are first asked for, and the screen after every one of them.
func (r *Renderer) pass(target draw.TextureID) uint32 {
	if target == 0 {
		return math.MaxUint32
	}

	for i, pass := range r.passes {
		if pass == target {
			return uint32(i)
		}
	}
	r.passes = append(r.passes, target)

	return uint32(len(r.passes) - 1)
}

// batch appends the triangles of the command to the frame, and none where its clip holds no pixel.
func (r *Renderer) batch(command *draw.Command, frame *driver.Frame) {
	run, drawn := r.runFor(command)
	if !drawn {
		return
	}

	switch command.Kind {
	case draw.KindSprite:
		r.batchSprite(command, run, frame)
	case draw.KindFill, draw.KindStroke:
		r.batchPath(command, &r.shapes[command.Shape], run, frame)
	}
}

// runFor returns the run the command is drawn in, of no vertices yet: its target and its style, of
// the zero texture a fill or a stroke samples. It returns false where its clip holds no pixel.
func (r *Renderer) runFor(command *draw.Command) (driver.Draw, bool) {
	clip, drawn := r.clip(command)
	run := driver.Draw{
		Target: command.Target,
		Filter: command.Style.Filter,
		Effect: draw.Effect{Desaturation: r.unit(command.Style.Effect.Desaturation)},
		Blend:  command.Style.Blend,
		Clip:   clip,
	}

	return run, drawn
}

// clip returns the clip of the command in the pixels of its target, cut to the target: as it is
// in the texels of a target, and the pixels whose centers lie in it on the screen, the whole target
// for the zero clip, and false where it holds none.
func (r *Renderer) clip(command *draw.Command) (geom.Box[int], bool) {
	target := geom.BoxFromSize(r.size(command.Target))
	clip, bounded := command.Style.Clip.Box()
	if !bounded {
		return target, target.Size().IsPositive()
	}

	if command.Target == 0 {
		clip = geom.Box[int]{Min: r.pixel(clip.Min), Max: r.pixel(clip.Max)}
	}
	within, shared := clip.ClipBox(target)

	return within, shared && within.Size().IsPositive()
}

// size returns the size of the target the targets give, none for one they do not.
func (r *Renderer) size(target draw.TextureID) geom.Size[int] {
	for _, texture := range r.targets {
		if texture.ID == target {
			return texture.Size
		}
	}

	return geom.Size[int]{}
}

// pixel returns the first pixel of the screen, on each axis, whose center lies at or past the
// point of the screen.
func (r *Renderer) pixel(point geom.Point[int]) geom.Point[int] {
	return geom.Pt(int(math.Ceil(float64(float64(point.X)*r.scale)-0.5)), int(math.Ceil(float64(float64(point.Y)*r.scale)-0.5)))
}

// unit returns the value clamped to zero and one, NaN as zero.
func (r *Renderer) unit(value float64) float64 {
	if value <= 0 || math.IsNaN(value) {
		return 0
	}

	return min(value, 1)
}

// batchPath appends the triangles that fill or stroke the path of the shape, measured by a pixel
// of the screen in the space of the path: one over the most its transform stretches a length, so a
// curve stays as smooth and an edge fades as far however it is zoomed. A transform that collapses
// the path draws nothing of it.
func (r *Renderer) batchPath(command *draw.Command, shape *draw.Shape, run driver.Draw, frame *driver.Frame) {
	pixel := 1 / r.transform(command).MaxScale()
	if math.IsInf(pixel, 1) {
		return
	}

	switch command.Kind {
	case draw.KindFill:
		r.batchFill(command, shape, run, pixel, frame)
	case draw.KindStroke:
		r.batchStroke(command, shape, run, pixel, frame)
	}
}

// batchFill appends the triangles that fill every contour of the path of the shape, their edges
// faded over the pixel, a contour thinner than a pixel as faint as it is thinner.
func (r *Renderer) batchFill(command *draw.Command, shape *draw.Shape, run driver.Draw, pixel float64, frame *driver.Frame) {
	tint := r.premultiplied(command.Style.Tint)
	for contour := range shape.Path.Contours() {
		r.points = contour.AppendPolygon(r.points[:0], tolerance*pixel)
		r.triangles = geom.Pol(r.points).AppendTriangulate(r.triangles[:0])
		r.mesh.reset()
		strength := r.mesh.polygon(r.points, r.triangles, pixel)
		r.batchMesh(r.faded(tint, strength), command, run, frame)
	}
}

// batchStroke appends the triangles that stroke every contour of the path of the shape, its
// outside faded; a stroke thinner than a pixel is a pixel wide and as faint as it is thinner.
func (r *Renderer) batchStroke(command *draw.Command, shape *draw.Shape, run driver.Draw, pixel float64, frame *driver.Frame) {
	stroke, tint := shape.Stroke, r.premultiplied(command.Style.Tint)
	if stroke.Width < pixel {
		tint = r.faded(tint, stroke.Width/pixel)
		stroke.Width = pixel
	}

	for contour := range shape.Path.Contours() {
		r.points = contour.AppendPolyline(r.points[:0], tolerance*pixel)
		r.mesh.reset()
		r.stroker.stroke(&r.mesh, r.points, contour.IsClosed(), stroke, pixel)
		r.batchMesh(tint, command, run, frame)
	}
}

// faded returns the premultiplied color with every channel scaled by the factor.
func (r *Renderer) faded(c color.RGBA, factor float64) color.RGBA {
	return color.RGBA{
		R: uint8(math.Round(float64(c.R) * factor)),
		G: uint8(math.Round(float64(c.G) * factor)),
		B: uint8(math.Round(float64(c.B) * factor)),
		A: uint8(math.Round(float64(c.A) * factor)),
	}
}

// batchMesh appends the triangles of the mesh, mapped by the transform of the command, a covered
// point colored with the tint and any other transparent, to the last draw of the frame where they
// fit, or to new draws of the run.
func (r *Renderer) batchMesh(tint color.RGBA, command *draw.Command, run driver.Draw, frame *driver.Frame) {
	if len(r.mesh.triangles) == 0 {
		return
	}

	transform := r.transform(command)
	r.vertices = r.vertices[:0]
	for i, point := range r.mesh.points {
		vertex := driver.Vertex{Position: point.Cast[float32]().Transform(transform)}
		if r.mesh.covered[i] {
			vertex.Color = tint
		}
		r.vertices = append(r.vertices, vertex)
	}

	if len(r.vertices) > maxVertices {
		r.batchSplit(run, r.mesh.triangles, frame)

		return
	}

	current := r.current(frame, run, len(r.vertices))
	base := uint16(current.Vertices.Count)
	frame.Vertices = append(frame.Vertices, r.vertices...)
	for _, index := range r.mesh.triangles {
		frame.Indices = append(frame.Indices, base+uint16(index))
	}
	current.Vertices.Count += uint32(len(r.vertices))
	current.Indices.Count += uint32(len(r.mesh.triangles))
}

// batchSplit appends the triangles, of indices into the vertices, to as many draws of the run as
// they fill, each copying the vertices its triangles use.
func (r *Renderer) batchSplit(run driver.Draw, triangles []int, frame *driver.Frame) {
	r.split.reset(len(r.vertices))
	current := r.current(frame, run, 3)
	for i := 0; i < len(triangles); i += 3 {
		triangle := triangles[i : i+3]
		if int(current.Vertices.Count)+r.split.missing(triangle) > maxVertices {
			r.split.next()
			current = r.current(frame, run, maxVertices)
		}

		for _, vertex := range triangle {
			slot, placed := r.split.place(vertex, current.Vertices.Count)
			if placed {
				frame.Vertices = append(frame.Vertices, r.vertices[vertex])
				current.Vertices.Count++
			}
			frame.Indices = append(frame.Indices, slot)
		}
		current.Indices.Count += 3
	}
}

// batchSprite appends the quad of the sprite of the command to the last draw of the frame, or to a
// new one of the run of the sprite's texture where the last is of another or full.
func (r *Renderer) batchSprite(command *draw.Command, run driver.Draw, frame *driver.Frame) {
	run.Texture = command.Sprite.Texture.ID
	current := r.current(frame, run, 4)
	base := uint16(current.Vertices.Count)
	frame.Vertices = r.appendQuad(frame.Vertices, command)
	frame.Indices = append(frame.Indices, base, base+1, base+2, base, base+2, base+3)
	current.Vertices.Count += 4
	current.Indices.Count += 6
}

// current returns the last draw of the frame, or a new one of the run where the last is of another
// run or has no room for the count of vertices.
func (r *Renderer) current(frame *driver.Frame, run driver.Draw, count int) *driver.Draw {
	last := len(frame.Draws) - 1
	if last < 0 || !r.continues(frame.Draws[last], run) || int(frame.Draws[last].Vertices.Count)+count > maxVertices {
		run.Vertices = driver.Span{First: uint32(len(frame.Vertices))}
		run.Indices = driver.Span{First: uint32(len(frame.Indices))}
		frame.Draws = append(frame.Draws, run)
		last++
	}

	return &frame.Draws[last]
}

// continues reports whether the last draw is of the run, whatever it spans.
func (r *Renderer) continues(last, run driver.Draw) bool {
	last.Vertices, last.Indices = driver.Span{}, driver.Span{}

	return last == run
}

// appendQuad appends the corners of the sprite of the command, its origin on the origin of its
// transform and clockwise from its top-left, each with the texel of its region at that corner, to
// vertices and returns the extended slice.
func (r *Renderer) appendQuad(vertices []driver.Vertex, command *draw.Command) []driver.Vertex {
	region := command.Sprite.Region.Cast[float32]()
	quad := geom.BoxFromCenter(command.Sprite.Origin.Cast[float32]().Vector().Negate().Point(), region.Size())
	transform := r.transform(command)
	tint := r.premultiplied(command.Style.Tint)

	return append(vertices,
		driver.Vertex{Position: quad.Min.Transform(transform), Texel: region.Min, Color: tint},
		driver.Vertex{Position: geom.Pt(quad.Max.X, quad.Min.Y).Transform(transform), Texel: geom.Pt(region.Max.X, region.Min.Y), Color: tint},
		driver.Vertex{Position: quad.Max.Transform(transform), Texel: region.Max, Color: tint},
		driver.Vertex{Position: geom.Pt(quad.Min.X, quad.Max.Y).Transform(transform), Texel: geom.Pt(region.Min.X, region.Max.Y), Color: tint},
	)
}

// transform returns the transform of the command onto the pixels of its target: through the scale
// of the screen, and as it is into a target, whose texels are its pixels.
func (r *Renderer) transform(command *draw.Command) geom.Matrix[float32] {
	if command.Target != 0 {
		return command.Transform
	}

	return r.pixels.Multiply(command.Transform)
}

// premultiplied returns the color with every channel multiplied by its alpha, as the standard
// library does, the low bits dropped.
func (r *Renderer) premultiplied(c draw.Color) color.RGBA {
	red, green, blue, alpha := c.NRGBA().RGBA()

	return color.RGBA{R: uint8(red >> 8), G: uint8(green >> 8), B: uint8(blue >> 8), A: uint8(alpha >> 8)}
}

// sortKey is where a command lands in the frame, packed so that two comparisons order it: high
// holds its pass in the upper half and its layer in the lower; low holds its order in the upper
// half, biased so the unsigned half sorts as the signed order does, and the index it was given at
// in the lower.
type sortKey struct {
	high uint64
	low  uint64
}

// index returns the index the command of the key was given at.
func (k sortKey) index() int {
	return int(uint32(k.low))
}

// compare orders the keys by high, then by low.
func (k sortKey) compare(other sortKey) int {
	if k.high != other.high {
		return cmp.Compare(k.high, other.high)
	}

	return cmp.Compare(k.low, other.low)
}

// split is the scratch of a mesh split across draws: where each vertex is in the current draw, -1
// where it is not yet, and the vertices that are.
type split struct {
	slots []int32
	used  []int
}

// reset sizes the slots for the count of vertices, none of them in a draw yet.
func (s *split) reset(count int) {
	s.slots = slices.Grow(s.slots[:0], count)[:count]
	for i := range s.slots {
		s.slots[i] = -1
	}
	s.used = s.used[:0]
}

// next takes every vertex out of the current draw, for a draw of its own.
func (s *split) next() {
	for _, vertex := range s.used {
		s.slots[vertex] = -1
	}
	s.used = s.used[:0]
}

// missing returns how many vertices of the triangle the current draw has no slot for yet.
func (s *split) missing(triangle []int) int {
	count := 0
	for _, vertex := range triangle {
		if s.slots[vertex] < 0 {
			count++
		}
	}

	return count
}

// place returns the slot of the vertex in the current draw, placing it at the count of vertices the
// draw holds where it has none yet, and whether it placed it.
func (s *split) place(vertex int, count uint32) (uint16, bool) {
	if s.slots[vertex] >= 0 {
		return uint16(s.slots[vertex]), false
	}

	s.slots[vertex] = int32(count)
	s.used = append(s.used, vertex)

	return uint16(count), true
}
