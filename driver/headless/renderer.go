package headless

import (
	"math"
	"slices"

	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// renderer keeps the textures of the engine and draws a frame in software: the draws into its
// targets always, since their pixels outlast the frame, and those of the screen only when the frame
// asks for a capture, so a frame that asks for none costs nothing but its uploads and its targets.
type renderer struct {
	textures map[driver.TextureID]texture
}

// apply creates the textures of the frame and copies their uploads, since the pixels of a frame are
// borrowed, an upload of a texture never created into nothing. On its first call it makes the
// zero texture, a single white texel every texel of a draw clamps to.
func (r *renderer) apply(frame *driver.Frame) {
	if r.textures == nil {
		r.textures = map[driver.TextureID]texture{0: {size: geom.Sz(1, 1), pixels: []byte{255, 255, 255, 255}}}
	}
	for _, create := range frame.Creates {
		r.textures[create.Texture] = texture{size: create.Size, pixels: make([]byte, 4*create.Size.Area()), target: create.Target}
	}
	for _, upload := range frame.Uploads {
		copy(r.textures[upload.Texture].pixels, upload.Pixels)
	}
}

// draw draws the clears and the draws of the frame into their targets, and into a transparent
// screen of the given size in the pixels of the capture when the frame asks for one, emptying the
// capture otherwise, since no window would show it. A clear or a draw of a texture never created as
// a target is skipped, as is a draw from a texture never created.
func (r *renderer) draw(frame *driver.Frame, screen geom.Size[int], capture *driver.Capture) {
	surfaces := r.surfaces(frame, screen, capture)
	for _, c := range frame.Clears {
		if into, drawn := surfaces.of(c.Target); drawn {
			into.fill([4]float64{float64(c.Color.R), float64(c.Color.G), float64(c.Color.B), float64(c.Color.A)})
		}
	}
	for _, run := range frame.Draws {
		into, drawn := surfaces.of(run.Target)
		from := r.textures[run.Texture]
		if !drawn || from.isEmpty() {
			continue
		}

		vertices := frame.Vertices[run.Vertices.First : run.Vertices.First+run.Vertices.Count]
		indices := frame.Indices[run.Indices.First : run.Indices.First+run.Indices.Count]
		for i := 0; i+2 < len(indices); i += 3 {
			into.triangle([3]driver.Vertex{vertices[indices[i]], vertices[indices[i+1]], vertices[indices[i+2]]}, from)
		}
	}
}

// surfaces returns what the frame draws into: its targets, and the screen of the given size in the
// pixels of the capture, cleared, when the frame asks for a capture, the capture emptied otherwise.
func (r *renderer) surfaces(frame *driver.Frame, screen geom.Size[int], capture *driver.Capture) surfaces {
	if !frame.Capture {
		*capture = driver.Capture{Pixels: capture.Pixels[:0]}

		return surfaces{textures: r.textures}
	}

	length := 4 * screen.Area()
	pixels := slices.Grow(capture.Pixels[:0], length)[:length]
	clear(pixels)
	*capture = driver.Capture{Size: screen, Pixels: pixels}

	return surfaces{textures: r.textures, screen: surface{size: screen, pixels: pixels}, captured: true}
}

// surfaces is what one frame draws into: the targets among the textures, and the screen when it is
// captured.
type surfaces struct {
	textures map[driver.TextureID]texture
	screen   surface
	captured bool
}

// of returns the surface of the target, the screen for the zero ID, and false for the screen when
// it is not captured and for a texture never created as a target.
func (s surfaces) of(target driver.TextureID) (surface, bool) {
	if target == 0 {
		return s.screen, s.captured
	}

	t := s.textures[target]

	return surface{size: t.size, pixels: t.pixels}, t.target
}

// texture is the size and the premultiplied pixels of a texture, and whether it is a target.
type texture struct {
	size   geom.Size[int]
	pixels []byte
	target bool
}

// isEmpty reports whether the texture holds no texel, as one never created does.
func (t texture) isEmpty() bool {
	return len(t.pixels) == 0
}

// sample returns the texel nearest to the point, clamped to the texture.
func (t texture) sample(texel geom.Point[float64]) [4]float64 {
	x := min(max(int(math.Floor(texel.X)), 0), t.size.Width-1)
	y := min(max(int(math.Floor(texel.Y)), 0), t.size.Height-1)
	i := 4 * (y*t.size.Width + x)

	return [4]float64{float64(t.pixels[i]), float64(t.pixels[i+1]), float64(t.pixels[i+2]), float64(t.pixels[i+3])}
}

// surface is the premultiplied pixels of a screen or a target of the size, drawn into.
type surface struct {
	size   geom.Size[int]
	pixels []byte
}

// fill sets every pixel to the color.
func (s surface) fill(color [4]float64) {
	for i := 0; i < len(s.pixels); i += 4 {
		s.set(i, color)
	}
}

// triangle draws the triangle of the corners, of either winding, over the pixels whose center it
// covers, each the texel of the texture its texel samples multiplied by its color, source over.
// A center on an edge two triangles share is covered by one of them, so a quad blends once.
func (s surface) triangle(corners [3]driver.Vertex, from texture) {
	a, b, c := corners[0].Position.Float(), corners[1].Position.Float(), corners[2].Position.Float()
	area := s.edge(a, b, c)
	if area == 0 {
		return
	}
	if area < 0 {
		corners[1], corners[2] = corners[2], corners[1]
		b, c, area = c, b, -area
	}

	left, top := max(int(math.Floor(min(a.X, b.X, c.X))), 0), max(int(math.Floor(min(a.Y, b.Y, c.Y))), 0)
	right, bottom := min(int(math.Ceil(max(a.X, b.X, c.X))), s.size.Width), min(int(math.Ceil(max(a.Y, b.Y, c.Y))), s.size.Height)
	for y := top; y < bottom; y++ {
		for x := left; x < right; x++ {
			center := geom.Pt(float64(x)+0.5, float64(y)+0.5)
			weights := [3]float64{s.edge(b, c, center), s.edge(c, a, center), s.edge(a, b, center)}
			if !s.covers(weights[0], b, c) || !s.covers(weights[1], c, a) || !s.covers(weights[2], a, b) {
				continue
			}

			for i := range weights {
				weights[i] /= area
			}
			s.blend(4*(y*s.size.Width+x), s.shade(corners, weights, from))
		}
	}
}

// blend draws the premultiplied color source over the pixel at the offset.
func (s surface) blend(offset int, color [4]float64) {
	below := 1 - color[3]/255
	for i := range color {
		color[i] += float64(float64(s.pixels[offset+i]) * below)
	}
	s.set(offset, color)
}

// set writes the color into the pixel at the offset, rounded to bytes.
func (s surface) set(offset int, color [4]float64) {
	for i, channel := range color {
		s.pixels[offset+i] = uint8(min(max(math.Round(channel), 0), 255))
	}
}

// shade returns the color of the point of the triangle at the barycentric weights: the texel its
// texel samples multiplied by its color, both premultiplied.
func (s surface) shade(corners [3]driver.Vertex, weights [3]float64, from texture) [4]float64 {
	texel := geom.Pt(
		s.interpolate(weights, float64(corners[0].Texel.X), float64(corners[1].Texel.X), float64(corners[2].Texel.X)),
		s.interpolate(weights, float64(corners[0].Texel.Y), float64(corners[1].Texel.Y), float64(corners[2].Texel.Y)),
	)
	color := from.sample(texel)
	tint := [4]float64{
		s.interpolate(weights, float64(corners[0].Color.R), float64(corners[1].Color.R), float64(corners[2].Color.R)),
		s.interpolate(weights, float64(corners[0].Color.G), float64(corners[1].Color.G), float64(corners[2].Color.G)),
		s.interpolate(weights, float64(corners[0].Color.B), float64(corners[1].Color.B), float64(corners[2].Color.B)),
		s.interpolate(weights, float64(corners[0].Color.A), float64(corners[1].Color.A), float64(corners[2].Color.A)),
	}
	for i := range color {
		color[i] = float64(color[i]*tint[i]) / 255
	}

	return color
}

// interpolate returns the values of the corners weighted.
func (s surface) interpolate(weights [3]float64, a, b, c float64) float64 {
	return float64(weights[0]*a) + float64(weights[1]*b) + float64(weights[2]*c)
}

// edge returns twice the signed area of the triangle of the points, positive when the third lies
// clockwise on screen of the line from the first to the second.
func (s surface) edge(from, to, point geom.Point[float64]) float64 {
	return to.Subtract(from).Cross(point.Subtract(from))
}

// covers reports whether a center at the weight of the edge from one corner to the other is in the
// triangle: inside it, or on an edge the triangle owns, which of two triangles sharing it is the
// one that runs down it, or leftwards along a level one.
func (s surface) covers(weight float64, from, to geom.Point[float64]) bool {
	direction := to.Subtract(from)

	return weight > 0 || weight == 0 && (direction.Y > 0 || direction.Y == 0 && direction.X < 0)
}
