package headless

import (
	"math"
	"slices"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// renderer keeps the textures of the engine and draws a frame in software: the draws into its
// targets always, since their pixels outlast the frame, and those of the screen only when the frame
// asks for a screenshot, so a frame that asks for none costs nothing but its uploads and its
// targets.
type renderer struct {
	textures map[draw.TextureID]texture
}

// apply creates the textures of the frame and copies their uploads, since the pixels of a frame are
// borrowed, an upload of a texture never created into nothing. On its first call it makes the
// zero texture, a single white texel every texel of a draw clamps to.
func (r *renderer) apply(frame *driver.Frame) {
	if r.textures == nil {
		r.textures = map[draw.TextureID]texture{0: {size: geom.Sz(1, 1), pixels: []byte{255, 255, 255, 255}}}
	}
	for _, create := range frame.Creates {
		r.textures[create.Texture] = texture{size: create.Size, pixels: make([]byte, 4*create.Size.Area()), target: create.Target}
	}
	for _, upload := range frame.Uploads {
		copy(r.textures[upload.Texture].pixels, upload.Pixels)
	}
}

// draw draws the clears and the draws of the frame into their targets, and into a transparent
// screen of the given size in the pixels of the screenshot when the frame asks for one, emptying
// the screenshot otherwise, since no window would show it. A clear or a draw of a texture never
// created as a target is skipped, as is a draw from a texture never created.
func (r *renderer) draw(frame *driver.Frame, screen geom.Size[int], screenshot *driver.Screenshot) {
	surfaces := r.surfaces(frame, screen, screenshot)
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
		pass := pass{into: into, from: from, run: run, within: into.clip(run.Clip)}
		for i := 0; i+2 < len(indices); i += 3 {
			pass.triangle([3]driver.Vertex{vertices[indices[i]], vertices[indices[i+1]], vertices[indices[i+2]]})
		}
	}
}

// release lets go of the textures the frame frees, but for the zero texture.
func (r *renderer) release(frame *driver.Frame) {
	for _, texture := range frame.Frees {
		if texture != 0 {
			delete(r.textures, texture)
		}
	}
}

// surfaces returns the targets the frame draws onto: the textures created to be drawn into, and
// the screen of the given size in the pixels of the screenshot, cleared, when the frame asks for a
// screenshot, the screenshot emptied otherwise.
func (r *renderer) surfaces(frame *driver.Frame, screen geom.Size[int], screenshot *driver.Screenshot) surfaces {
	if !frame.Capture {
		*screenshot = driver.Screenshot{Pixels: screenshot.Pixels[:0]}

		return surfaces{textures: r.textures}
	}

	length := 4 * screen.Area()
	pixels := slices.Grow(screenshot.Pixels[:0], length)[:length]
	clear(pixels)
	*screenshot = driver.Screenshot{Size: screen, Pixels: pixels}

	return surfaces{textures: r.textures, screen: surface{size: screen, pixels: pixels}, captured: true}
}

// surfaces is what one frame draws into: the targets among the textures, and the screen when it is
// captured.
type surfaces struct {
	textures map[draw.TextureID]texture
	screen   surface
	captured bool
}

// of returns the surface of the target, the screen for the zero ID, and false for the screen when
// it is not captured and for a texture never created as a target.
func (s surfaces) of(target draw.TextureID) (surface, bool) {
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

// sample returns the color of the texture at the point by the filter, the texels at its edge
// standing for those past it.
func (t texture) sample(point geom.Point[float64], filter draw.Filter) [4]float64 {
	if filter == draw.FilterLinear {
		return t.interpolate(point)
	}

	return t.texel(int(math.Floor(point.X)), int(math.Floor(point.Y)))
}

// interpolate returns the four texels whose centers surround the point blended by how near each
// is.
func (t texture) interpolate(point geom.Point[float64]) [4]float64 {
	x, y := point.X-0.5, point.Y-0.5
	left, top := math.Floor(x), math.Floor(y)
	across, down := x-left, y-top
	column, row := int(left), int(top)

	above := t.mix(t.texel(column, row), t.texel(column+1, row), across)
	below := t.mix(t.texel(column, row+1), t.texel(column+1, row+1), across)

	return t.mix(above, below, down)
}

// mix returns the colors blended, the second by the weight and the first by the rest.
func (t texture) mix(first, second [4]float64, weight float64) [4]float64 {
	for i := range first {
		first[i] = float64(first[i]*(1-weight)) + float64(second[i]*weight)
	}

	return first
}

// texel returns the texel of the column and row, clamped to the texture.
func (t texture) texel(column, row int) [4]float64 {
	x := min(max(column, 0), t.size.Width-1)
	y := min(max(row, 0), t.size.Height-1)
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

// clip returns the box of the pixels of the surface within the clip, all of them for the zero
// clip, and one of no area for a clip of none or past the surface.
func (s surface) clip(clip geom.Box[int]) geom.Box[int] {
	if clip.IsZero() {
		return geom.BoxFromSize(s.size)
	}

	within, _ := clip.ClipBox(geom.BoxFromSize(s.size))

	return within
}

// set writes the color into the pixel at the offset, rounded to bytes.
func (s surface) set(offset int, color [4]float64) {
	for i, channel := range color {
		s.pixels[offset+i] = uint8(min(max(math.Round(channel), 0), 255))
	}
}

// pass is one draw into a surface: its texture, its sampling, effect and blend, and the box of
// pixels its clip leaves of the surface.
type pass struct {
	into   surface
	from   texture
	run    driver.Draw
	within geom.Box[int]
}

// triangle draws the triangle of the corners, of either winding, over the pixels within the clip
// whose center it covers. A center on an edge two triangles share is covered by one of them, so a
// quad blends once.
func (p pass) triangle(corners [3]driver.Vertex) {
	a, b, c := corners[0].Position.Float(), corners[1].Position.Float(), corners[2].Position.Float()
	area := p.edge(a, b, c)
	if area == 0 {
		return
	}
	if area < 0 {
		corners[1], corners[2] = corners[2], corners[1]
		b, c, area = c, b, -area
	}

	left, top := max(int(math.Floor(min(a.X, b.X, c.X))), p.within.Min.X), max(int(math.Floor(min(a.Y, b.Y, c.Y))), p.within.Min.Y)
	right, bottom := min(int(math.Ceil(max(a.X, b.X, c.X))), p.within.Max.X), min(int(math.Ceil(max(a.Y, b.Y, c.Y))), p.within.Max.Y)
	for y := top; y < bottom; y++ {
		for x := left; x < right; x++ {
			center := geom.Pt(float64(x)+0.5, float64(y)+0.5)
			weights := [3]float64{p.edge(b, c, center), p.edge(c, a, center), p.edge(a, b, center)}
			if !p.covers(weights[0], b, c) || !p.covers(weights[1], c, a) || !p.covers(weights[2], a, b) {
				continue
			}

			for i := range weights {
				weights[i] /= area
			}
			p.blend(4*(y*p.into.size.Width+x), p.affect(p.shade(corners, weights)))
		}
	}
}

// blend combines the premultiplied color with the pixel at the offset by the blend of the draw.
func (p pass) blend(offset int, color [4]float64) {
	uncovered := 1 - color[3]/255
	for i := range color {
		below := float64(p.into.pixels[offset+i])
		switch p.run.Blend {
		case draw.BlendOver:
			color[i] += float64(below * uncovered)
		case draw.BlendAdd:
			color[i] += below
		case draw.BlendMultiply:
			color[i] = float64(color[i]*below)/255 + float64(below*uncovered)
		}
	}
	p.into.set(offset, color)
}

// affect returns the premultiplied color changed by the effect of the draw.
func (p pass) affect(color [4]float64) [4]float64 {
	amount := p.run.Effect.Desaturation
	if amount == 0 {
		return color
	}

	gray := float64(0.2126*color[0]) + float64(0.7152*color[1]) + float64(0.0722*color[2])
	for i := range 3 {
		color[i] = float64(color[i]*(1-amount)) + float64(gray*amount)
	}

	return color
}

// shade returns the color of the point of the triangle at the barycentric weights: the texture
// sampled at its texel multiplied by its color, both premultiplied.
func (p pass) shade(corners [3]driver.Vertex, weights [3]float64) [4]float64 {
	texel := geom.Pt(
		p.interpolate(weights, float64(corners[0].Texel.X), float64(corners[1].Texel.X), float64(corners[2].Texel.X)),
		p.interpolate(weights, float64(corners[0].Texel.Y), float64(corners[1].Texel.Y), float64(corners[2].Texel.Y)),
	)
	color := p.from.sample(texel, p.run.Filter)
	tint := [4]float64{
		p.interpolate(weights, float64(corners[0].Color.R), float64(corners[1].Color.R), float64(corners[2].Color.R)),
		p.interpolate(weights, float64(corners[0].Color.G), float64(corners[1].Color.G), float64(corners[2].Color.G)),
		p.interpolate(weights, float64(corners[0].Color.B), float64(corners[1].Color.B), float64(corners[2].Color.B)),
		p.interpolate(weights, float64(corners[0].Color.A), float64(corners[1].Color.A), float64(corners[2].Color.A)),
	}
	for i := range color {
		color[i] = float64(color[i]*tint[i]) / 255
	}

	return color
}

// interpolate returns the values of the corners weighted.
func (p pass) interpolate(weights [3]float64, a, b, c float64) float64 {
	return float64(weights[0]*a) + float64(weights[1]*b) + float64(weights[2]*c)
}

// edge returns twice the signed area of the triangle of the points, positive when the third lies
// clockwise on screen of the line from the first to the second.
func (p pass) edge(from, to, point geom.Point[float64]) float64 {
	return to.Subtract(from).Cross(point.Subtract(from))
}

// covers reports whether a center at the weight of the edge from one corner to the other is in the
// triangle: inside it, or on an edge the triangle owns, which of two triangles sharing it is the
// one that runs down it, or leftwards along a level one.
func (p pass) covers(weight float64, from, to geom.Point[float64]) bool {
	direction := to.Subtract(from)

	return weight > 0 || weight == 0 && (direction.Y > 0 || direction.Y == 0 && direction.X < 0)
}
