package driver

import (
	"image/color"

	geom "github.com/gravitton/geometry"
)

// Frame is what one display frame presents. The screen starts every frame transparent black; a
// driver applies the Clears in order, then the Draws in order.
type Frame struct {
	// Clears are the fills of the screen with one color.
	Clears []Clear
	// Vertices are the corners the Draws span.
	Vertices []Vertex
	// Indices are the triangles the Draws span, three indices each.
	Indices []uint16
	// Draws are the runs of triangles to draw.
	Draws []Draw
}

// Reset truncates every slice of the frame to zero length, keeping its capacity.
func (f *Frame) Reset() {
	f.Clears = f.Clears[:0]
	f.Vertices = f.Vertices[:0]
	f.Indices = f.Indices[:0]
	f.Draws = f.Draws[:0]
}

// Clear is the fill of the whole screen with one color, unblended.
type Clear struct {
	// Color is the premultiplied color of every pixel.
	Color color.RGBA
}

// Vertex is a corner of a triangle.
type Vertex struct {
	// Position is where the corner lands, in pixels from the top-left of the screen.
	Position geom.Point[float32]
	// Color is the premultiplied color of the corner, blended across the triangle.
	Color color.RGBA
}

// Draw is a run of triangles drawn source over the screen, on premultiplied colors.
//
// Vertices spans Frame.Vertices, at most 65 536 of them, and Indices spans Frame.Indices, three
// per triangle, each relative to Vertices.First.
type Draw struct {
	// Vertices is the run of Frame.Vertices the triangles index.
	Vertices Span
	// Indices is the run of Frame.Indices of the triangles.
	Indices Span
}

// Span is a run of Count elements of a slice from index First.
type Span struct {
	// First is the index of the first element.
	First uint32
	// Count is the number of elements.
	Count uint32
}
