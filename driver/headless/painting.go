package headless

import (
	"slices"

	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// paintingBound is the most vertices a painting keeps before its target is painted into a painting
// of its own.
const paintingBound = 1 << 16

// painting is what a target was painted with since it was last made whole, by its creation, a
// clear or an upload: the pixels or the color it starts from, and the passes drawn onto them in
// order, each with the vertices and indices it spans, copied from its frame, and the texture it
// reads, a copy of the pixels of a target as they were at the draw. Its pixels are those of its
// first passes drawn, painted when a capture or a draw from the target reads them.
type painting struct {
	size     geom.Size[int]
	base     []byte
	color    [4]float64
	passes   []kept
	vertices []driver.Vertex
	indices  []uint16
	copies   [][]byte
	pixels   []byte
	applied  int
}

// add keeps the run read from the texture, its vertices and indices copied and its spans moved
// onto the copies.
func (p *painting) add(from texture, run driver.Draw, vertices []driver.Vertex, indices []uint16) {
	run.Vertices = driver.Span{First: uint32(len(p.vertices)), Count: uint32(len(vertices))}
	run.Indices = driver.Span{First: uint32(len(p.indices)), Count: uint32(len(indices))}
	p.vertices = append(p.vertices, vertices...)
	p.indices = append(p.indices, indices...)
	p.passes = append(p.passes, kept{from: from, run: run})
}

// copyPixels returns a copy of the pixels the painting keeps until it is reset, in the room of a
// copy it kept before where it has one.
func (p *painting) copyPixels(pixels []byte) []byte {
	count := len(p.copies)
	p.copies = slices.Grow(p.copies, 1)[:count+1]
	p.copies[count] = append(p.copies[count][:0], pixels...)

	return p.copies[count]
}

// start fills the pixels with what the painting starts from.
func (p *painting) start(pixels []byte) {
	if p.base != nil {
		copy(pixels, p.base)
		return
	}

	surface{size: p.size, pixels: pixels}.fill(p.color)
}

// reset empties the painting for reuse, keeping the room of its slices and of its copies.
func (p *painting) reset() {
	clear(p.passes)
	*p = painting{passes: p.passes[:0], vertices: p.vertices[:0], indices: p.indices[:0], copies: p.copies[:0], pixels: p.pixels[:0]}
}

// kept is a draw a painting keeps: the texture it reads, and the run, its spans in the vertices and
// indices of the painting.
type kept struct {
	from texture
	run  driver.Draw
}
