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

// Renderer moves the clears and sprites of a display frame into the frame of a driver. The zero
// value is ready to use.
type Renderer struct {
	keys []sortKey
}

// Flush appends the clears, premultiplied, and the sprites of the commands to the frame, keeping
// what it holds.
//
// The clears keep the order given. The sprites follow their layer, then their order, then the
// order given, and run in as few draws as their vertices fit.
func (r *Renderer) Flush(clears []color.NRGBA, commands []Command, frame *driver.Frame) {
	for _, c := range clears {
		frame.Clears = append(frame.Clears, driver.Clear{Color: premultiplied(c)})
	}

	r.keys = slices.Grow(r.keys[:0], len(commands))[:len(commands)]
	for i := range r.keys {
		r.keys[i] = commands[i].sortKey(i)
	}
	slices.SortFunc(r.keys, sortKey.compare)
	for _, k := range r.keys {
		commands[k.index()].batch(frame)
	}
}

// Command is one sprite of a display frame, as it was asked.
type Command struct {
	// Sprite is what is drawn.
	Sprite draw.Sprite
	// Transform maps the sprite, centred on its origin, onto the screen.
	Transform geom.Matrix[float32]
	// Style is how the sprite draws.
	Style draw.Style
	// Layer sorts the command before its order: a higher layer draws above every lower one.
	Layer uint32
}

// sortKey returns where the command lands in the frame, from the index it was given at.
func (c *Command) sortKey(index int) sortKey {
	return sortKey{high: uint64(c.Layer)<<32 | uint64(uint32(c.Style.Order)^1<<31), low: uint64(index)}
}

// batch appends the quad of the command to the last draw of the frame, or to a new one where the
// last is full.
func (c *Command) batch(frame *driver.Frame) {
	last := len(frame.Draws) - 1
	if last < 0 || frame.Draws[last].Vertices.Count+4 > maxVertices {
		frame.Draws = append(frame.Draws, driver.Draw{
			Vertices: driver.Span{First: uint32(len(frame.Vertices))},
			Indices:  driver.Span{First: uint32(len(frame.Indices))},
		})
		last++
	}

	run := &frame.Draws[last]
	base := uint16(run.Vertices.Count)
	frame.Vertices = c.appendQuad(frame.Vertices)
	frame.Indices = append(frame.Indices, base, base+1, base+2, base, base+2, base+3)
	run.Vertices.Count += 4
	run.Indices.Count += 6
}

// appendQuad appends the corners of the sprite of the command, centred on the origin of its
// transform and clockwise from its top-left, to vertices and returns the extended slice.
func (c *Command) appendQuad(vertices []driver.Vertex) []driver.Vertex {
	w, h := c.Sprite.Region.Size().Cast[float32]().Scale(0.5).XY()
	tint := premultiplied(c.Style.Tint.NRGBA())

	return append(vertices,
		driver.Vertex{Position: geom.Pt(-w, -h).Transform(c.Transform), Color: tint},
		driver.Vertex{Position: geom.Pt(w, -h).Transform(c.Transform), Color: tint},
		driver.Vertex{Position: geom.Pt(w, h).Transform(c.Transform), Color: tint},
		driver.Vertex{Position: geom.Pt(-w, h).Transform(c.Transform), Color: tint},
	)
}

// maxVertices is the most vertices one draw spans, the most its 16-bit indices reach.
const maxVertices = 1 << 16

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

// premultiplied returns the color with every channel multiplied by its alpha, as the standard
// library does, the low bits dropped.
func premultiplied(c color.NRGBA) color.RGBA {
	r, g, b, a := c.RGBA()

	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}
