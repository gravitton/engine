package driver

import (
	"image/color"

	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// Frame is what one display frame presents. The screen starts every frame transparent black, and a
// target, a texture drawn into, starts transparent black as it is created and keeps its pixels
// from frame to frame. A driver applies the Creates, then the Uploads, then the Clears in order,
// then the Draws in order, each into its target, and captures the screen; it lets go of the Frees
// once the draws are done, before it applies the next frame.
type Frame struct {
	// Creates are the textures to create.
	Creates []Create
	// Uploads are the pixels to write into textures.
	Uploads []Upload
	// Clears are the fills of the screen or of targets with one color.
	Clears []Clear
	// Vertices are the corners the Draws span.
	Vertices []Vertex
	// Indices are the triangles the Draws span, three indices each.
	Indices []uint16
	// Draws are the runs of triangles to draw.
	Draws []Draw
	// Frees are the textures and targets to let go of, which a draw of a later frame no longer
	// draws from or into; a free of the zero texture or of one never created is skipped.
	Frees []draw.TextureID
	// Capture asks for the pixels of the screen once the draws are done, which a driver with
	// Features.Capture hands back in the Input.Screenshot of the next frame.
	Capture bool
	// Fullscreen asks for the window to fill its display, or to be a window again where false,
	// which a driver with Features.Fullscreen does once it differs from what the window is.
	Fullscreen bool
	// CursorHidden asks for the cursor to be hidden over the window, or shown again where false,
	// which a driver with Features.CursorHidden does; Input.Cursor follows it all the same.
	CursorHidden bool
}

// Reset truncates every slice of the frame to zero length, keeping its capacity, lets go of the
// pixels of its uploads, and asks for no screenshot, no full screen and a cursor shown.
func (f *Frame) Reset() {
	f.Creates = f.Creates[:0]
	clear(f.Uploads)
	f.Uploads = f.Uploads[:0]
	f.Clears = f.Clears[:0]
	f.Vertices = f.Vertices[:0]
	f.Indices = f.Indices[:0]
	f.Draws = f.Draws[:0]
	f.Frees = f.Frees[:0]
	f.Capture = false
	f.Fullscreen = false
	f.CursorHidden = false
}

// Create is the request for a texture, transparent black until uploaded or drawn into.
type Create struct {
	// Texture is the name the draws and uploads give the texture.
	Texture draw.TextureID
	// Size is the size of the texture in texels.
	Size geom.Size[int]
	// Target is whether draws may draw into the texture.
	Target bool
}

// Upload is the pixels of a whole texture, which replace what it held.
type Upload struct {
	// Texture is the texture written.
	Texture draw.TextureID
	// Pixels are premultiplied RGBA, four bytes per texel, rows tightly packed, so their length is
	// four times the area of the texture.
	Pixels []byte
}

// Clear is the fill of the whole of a target with one color, unblended.
type Clear struct {
	// Target is the texture filled, the screen for the zero ID; a clear of a texture never created
	// as a target is skipped.
	Target draw.TextureID
	// Color is the premultiplied color of every pixel.
	Color color.RGBA
}

// Vertex is a corner of a triangle.
type Vertex struct {
	// Position is where the corner lands, in pixels from the top-left of the target.
	Position geom.Point[float32]
	// Texel is the point of the texture of the draw at the corner, in texels from its top-left,
	// read for every texture but the zero one.
	Texel geom.Point[float32]
	// Color is the premultiplied color of the corner, blended across the triangle by how near a
	// point is to each corner.
	Color color.RGBA
}

// Draw is a run of triangles of one texture drawn into a target, on premultiplied colors: each
// texel sampled by the filter, multiplied by the color of its corner, changed by the effect, and
// blended with the target within the clip. A draw sampling its own target is undefined.
type Draw struct {
	// Target is the texture drawn into, the screen for the zero ID; a draw into a texture never
	// created as a target is skipped.
	Target draw.TextureID
	// Texture is the texture the triangles sample.
	Texture draw.TextureID
	// Filter is how the texture is sampled between the centers of its texels, one of the filters.
	Filter draw.Filter
	// Effect is the change made to every color drawn before it is blended, each field within its
	// range.
	Effect draw.Effect
	// Blend is how the colors drawn combine with the pixels of the target, one of the blends.
	Blend draw.Blend
	// Clip is the box of pixels of the target the draw is limited to, Min inclusive and Max
	// exclusive, of some area and within the target.
	Clip geom.Box[int]
	// Vertices is the run of Frame.Vertices the triangles index, at most 65 536 of them.
	Vertices Span
	// Indices is the run of Frame.Indices of the triangles, three per triangle, each relative to
	// Vertices.First.
	Indices Span
}

// Span is a run of Count elements of a slice from index First.
type Span struct {
	// First is the index of the first element.
	First uint32
	// Count is the number of elements.
	Count uint32
}
