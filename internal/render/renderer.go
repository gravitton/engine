// Package render sorts the sprites of a display frame and batches them into the triangles of a
// driver's frame.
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

// Renderer moves the clears and sprites of a display frame into the frame of a driver. The zero
// value is ready to use.
type Renderer struct {
	keys []sortKey
}

// Flush appends the clears, premultiplied, and the sprites of the commands to the frame, keeping
// what it holds.
//
// The clears keep the order given. The sprites follow their layer, then their order, then the
// order given, and run in as few draws as they fit: a draw ends where the texture changes or its
// vertices are full.
func (r *Renderer) Flush(clears []color.NRGBA, commands []draw.Command, frame *driver.Frame) {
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

// batch appends the quad of the command to the last draw of the frame, or to a new one where the
// last is of another texture or full.
func (r *Renderer) batch(command *draw.Command, frame *driver.Frame) {
	texture := command.Sprite.Texture.ID
	last := len(frame.Draws) - 1
	if last < 0 || frame.Draws[last].Texture != texture || frame.Draws[last].Vertices.Count+4 > maxVertices {
		frame.Draws = append(frame.Draws, driver.Draw{
			Texture:  texture,
			Vertices: driver.Span{First: uint32(len(frame.Vertices))},
			Indices:  driver.Span{First: uint32(len(frame.Indices))},
		})
		last++
	}

	run := &frame.Draws[last]
	base := uint16(run.Vertices.Count)
	frame.Vertices = r.appendQuad(frame.Vertices, command)
	frame.Indices = append(frame.Indices, base, base+1, base+2, base, base+2, base+3)
	run.Vertices.Count += 4
	run.Indices.Count += 6
}

// appendQuad appends the corners of the sprite of the command, centered on the origin of its
// transform and clockwise from its top-left, each with the texel of its region at that corner, to
// vertices and returns the extended slice.
func (r *Renderer) appendQuad(vertices []driver.Vertex, command *draw.Command) []driver.Vertex {
	region := command.Sprite.Region.Cast[float32]()
	w, h := region.Size().Scale(0.5).XY()
	transform := command.Transform
	tint := r.premultiplied(command.Style.Tint.NRGBA())

	return append(vertices,
		driver.Vertex{Position: geom.Pt(-w, -h).Transform(transform), Texel: region.Min, Color: tint},
		driver.Vertex{Position: geom.Pt(w, -h).Transform(transform), Texel: geom.Pt(region.Max.X, region.Min.Y), Color: tint},
		driver.Vertex{Position: geom.Pt(w, h).Transform(transform), Texel: region.Max, Color: tint},
		driver.Vertex{Position: geom.Pt(-w, h).Transform(transform), Texel: geom.Pt(region.Min.X, region.Max.Y), Color: tint},
	)
}

// premultiplied returns the color with every channel multiplied by its alpha, as the standard
// library does, the low bits dropped.
func (r *Renderer) premultiplied(c color.NRGBA) color.RGBA {
	red, green, blue, alpha := c.RGBA()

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
