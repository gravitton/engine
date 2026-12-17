package headless

import (
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// paintingBound is the most vertices a painting keeps before its target is painted into a painting
// of its own.
const paintingBound = 1 << 16

// painting is what a target was painted with since it was last made whole, by its creation, a
// clear or an upload: the pixels or the color it starts from, and the passes drawn onto them in
// order, each with the vertices and indices it spans, copied from its frame. Its pixels are those
// of its first passes drawn, painted when a capture reads them. A painting another kept painting
// drew from is kept as long as that one is, its readers counting them, so it gives the pixels it
// had then; one neither drawn into nor read is reused.
type painting struct {
	size     geom.Size[int]
	base     []byte
	color    [4]float64
	passes   []kept
	vertices []driver.Vertex
	indices  []uint16
	pixels   []byte
	applied  int
	readers  int
	live     bool
	busy     bool
}

// add keeps the run read from the source, its vertices and indices copied and its spans moved
// onto the copies.
func (p *painting) add(s source, run driver.Draw, vertices []driver.Vertex, indices []uint16) {
	run.Vertices = driver.Span{First: uint32(len(p.vertices)), Count: uint32(len(vertices))}
	run.Indices = driver.Span{First: uint32(len(p.indices)), Count: uint32(len(indices))}
	p.vertices = append(p.vertices, vertices...)
	p.indices = append(p.indices, indices...)
	p.passes = append(p.passes, kept{source: s, run: run})
}

// start fills the pixels with what the painting starts from.
func (p *painting) start(pixels []byte) {
	if p.base != nil {
		copy(pixels, p.base)
		return
	}

	surface{size: p.size, pixels: pixels}.fill(p.color)
}

// reset empties the painting for reuse, keeping the room of its slices.
func (p *painting) reset() {
	clear(p.passes)
	*p = painting{passes: p.passes[:0], vertices: p.vertices[:0], indices: p.indices[:0], pixels: p.pixels[:0]}
}

// kept is a draw a painting keeps: what it draws from, and the run, its spans in the vertices and
// indices of the painting.
type kept struct {
	source
	run driver.Draw
}

// source is what a draw reads: a texture, or the painting of a target at the first of its passes.
type source struct {
	from     texture
	painting *painting
	passes   int
}
