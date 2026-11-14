package render

import (
	"cmp"

	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// command is one recorded sprite, as it was asked.
type command struct {
	sprite    Sprite
	transform geom.Matrix[float32]
	style     Style
	layer     uint32
}

// sortKey returns where the command lands in the frame, from the index it was recorded at.
func (c *command) sortKey(index int) sortKey {
	return sortKey{high: uint64(c.layer)<<32 | uint64(uint32(c.style.Order)^1<<31), low: uint64(index)}
}

// batch appends the quad of the command to the last draw of the frame, or to a new one where the
// last is full.
func (c *command) batch(frame *driver.Frame) {
	last := len(frame.Draws) - 1
	if last < 0 || frame.Draws[last].Vertices.Count+4 > maxVertices {
		frame.Draws = append(frame.Draws, driver.Draw{
			Vertices: driver.Span{First: uint32(len(frame.Vertices))},
			Indices:  driver.Span{First: uint32(len(frame.Indices))},
		})
		last++
	}

	draw := &frame.Draws[last]
	base := uint16(draw.Vertices.Count)
	frame.Vertices = c.appendQuad(frame.Vertices)
	frame.Indices = append(frame.Indices, base, base+1, base+2, base, base+2, base+3)
	draw.Vertices.Count += 4
	draw.Indices.Count += 6
}

// appendQuad appends the corners of the sprite of the command, centred on the origin of its
// transform and clockwise from its top-left, to vertices and returns the extended slice.
func (c *command) appendQuad(vertices []driver.Vertex) []driver.Vertex {
	w, h := c.sprite.Region.Size().Cast[float32]().Scale(0.5).XY()
	color := c.style.Tint.color()

	return append(vertices,
		driver.Vertex{Position: geom.Pt(-w, -h).Transform(c.transform), Color: color},
		driver.Vertex{Position: geom.Pt(w, -h).Transform(c.transform), Color: color},
		driver.Vertex{Position: geom.Pt(w, h).Transform(c.transform), Color: color},
		driver.Vertex{Position: geom.Pt(-w, h).Transform(c.transform), Color: color},
	)
}

// maxVertices is the most vertices one draw spans, the most its 16-bit indices reach.
const maxVertices = 1 << 16

// sortKey is where a command lands in the frame, packed so that two comparisons order it: high
// holds its layer in the upper half and its order in the lower, biased so the unsigned half sorts
// as the signed order does; low holds the index it was recorded at.
type sortKey struct {
	high uint64
	low  uint64
}

// index returns the index the command of the key was recorded at.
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
