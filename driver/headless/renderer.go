package headless

import (
	"math"
	"slices"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
)

// renderer keeps the textures of the engine and draws a frame in software, the screen only when
// the frame asks for a screenshot. What a frame draws into a target is kept as a painting and
// painted only once a capture or a draw from the target reads it, so a target cleared before
// anything reads it costs nothing but the copy of its vertices. A draw from a target copies its
// pixels into the painting drawn into, so no painting reads another.
type renderer struct {
	textures map[draw.TextureID]texture
	spare    []*painting
}

// apply creates the textures of the frame and copies their uploads, since the pixels of a frame are
// borrowed, an upload of a texture never created into nothing. On its first call it makes the
// zero texture, a single white texel every texel of a draw clamps to. A target starts a painting
// of transparent black, and one uploaded a painting of the pixels uploaded; a texture created or
// uploaded again takes pixels of its own, so a painting that drew from it keeps those it drew.
func (r *renderer) apply(frame *driver.Frame) {
	if r.textures == nil {
		r.textures = map[draw.TextureID]texture{0: {size: geom.Sz(1, 1), pixels: []byte{255, 255, 255, 255}}}
	}
	for _, create := range frame.Creates {
		r.forget(create.Texture)
		if create.Target {
			r.textures[create.Texture] = texture{size: create.Size, painting: r.paint(create.Size, nil, [4]float64{})}
			continue
		}

		r.textures[create.Texture] = texture{size: create.Size, pixels: make([]byte, 4*create.Size.Area())}
	}
	for _, upload := range frame.Uploads {
		t, created := r.textures[upload.Texture]
		if !created {
			continue
		}

		pixels := make([]byte, 4*t.size.Area())
		copy(pixels, upload.Pixels)
		if t.isTarget() {
			r.forget(upload.Texture)
			r.textures[upload.Texture] = texture{size: t.size, painting: r.paint(t.size, pixels, [4]float64{})}
			continue
		}

		r.textures[upload.Texture] = texture{size: t.size, pixels: pixels}
	}
}

// draw clears the targets the frame clears, starting each a painting of its color, keeps the draws
// into a target in its painting, and draws the clears and the draws of the screen into a
// transparent screen of the given size in the pixels of the screenshot when the frame asks for
// one, emptying the screenshot otherwise, since no window would show it. A clear or a draw of a
// texture never created as a target is skipped, as is a draw from a texture never created or of no
// texel.
func (r *renderer) draw(frame *driver.Frame, screen geom.Size[int], screenshot *driver.Screenshot) {
	captured, drawn := r.screen(frame, screen, screenshot)
	for _, c := range frame.Clears {
		color := [4]float64{float64(c.Color.R), float64(c.Color.G), float64(c.Color.B), float64(c.Color.A)}
		if c.Target == 0 {
			if drawn {
				captured.fill(color)
			}
			continue
		}

		if t := r.textures[c.Target]; t.isTarget() {
			r.forget(c.Target)
			r.textures[c.Target] = texture{size: t.size, painting: r.paint(t.size, nil, color)}
		}
	}
	for _, run := range frame.Draws {
		from, created := r.textures[run.Texture]
		if !created || from.isEmpty() {
			continue
		}

		vertices := frame.Vertices[run.Vertices.First : run.Vertices.First+run.Vertices.Count]
		indices := frame.Indices[run.Indices.First : run.Indices.First+run.Indices.Count]
		if run.Target == 0 {
			if drawn {
				r.pass(captured, r.current(from), run, vertices, indices)
			}
			continue
		}

		if into := r.textures[run.Target]; into.isTarget() {
			r.keep(run.Target, into, from, run, vertices, indices)
		}
	}
}

// release lets go of the textures the frame frees, but for the zero texture.
func (r *renderer) release(frame *driver.Frame) {
	for _, texture := range frame.Frees {
		if texture != 0 {
			r.forget(texture)
			delete(r.textures, texture)
		}
	}
}

// screen returns the screen of the given size in the pixels of the screenshot, cleared, when the
// frame asks for a screenshot, and reports whether it does, emptying the screenshot otherwise.
func (r *renderer) screen(frame *driver.Frame, screen geom.Size[int], screenshot *driver.Screenshot) (surface, bool) {
	if !frame.Capture {
		*screenshot = driver.Screenshot{Pixels: screenshot.Pixels[:0]}

		return surface{}, false
	}

	length := 4 * screen.Area()
	pixels := slices.Grow(screenshot.Pixels[:0], length)[:length]
	clear(pixels)
	*screenshot = driver.Screenshot{Size: screen, Pixels: pixels}

	return surface{size: screen, pixels: pixels}, true
}

// keep adds the draw from the texture to the painting of the target, a target read as a copy of
// its pixels now, and paints the target into a painting of its own once the painting holds as many
// vertices as a bound, so a target never cleared keeps no more than that.
func (r *renderer) keep(id draw.TextureID, into, from texture, run driver.Draw, vertices []driver.Vertex, indices []uint16) {
	p := into.painting
	read := r.current(from)
	if from.isTarget() {
		read.pixels = p.copyPixels(read.pixels)
	}
	p.add(read, run, vertices, indices)
	if len(p.vertices) < paintingBound {
		return
	}

	base := slices.Clone(r.resolve(p))
	r.forget(id)
	r.textures[id] = texture{size: into.size, painting: r.paint(into.size, base, [4]float64{})}
}

// current returns the texture as a draw reads it now: the texture itself, or a target with the
// pixels of its painting.
func (r *renderer) current(t texture) texture {
	if !t.isTarget() {
		return t
	}

	return texture{size: t.size, pixels: r.resolve(t.painting)}
}

// pass draws the triangles of the indices of the vertices from the texture into the surface by the
// sampling, effect, blend and clip of the run.
func (r *renderer) pass(into surface, from texture, run driver.Draw, vertices []driver.Vertex, indices []uint16) {
	p := pass{into: into, from: from, run: run, within: into.clip(run.Clip)}
	for i := 0; i+2 < len(indices); i += 3 {
		p.triangle([3]driver.Vertex{vertices[indices[i]], vertices[indices[i+1]], vertices[indices[i+2]]})
	}
}

// resolve returns the pixels of the painting with its passes drawn, carrying on from those it drew
// before.
func (r *renderer) resolve(p *painting) []byte {
	if p.applied < 0 {
		p.pixels = slices.Grow(p.pixels[:0], 4*p.size.Area())[:4*p.size.Area()]
		p.start(p.pixels)
		p.applied = 0
	}
	into := surface{size: p.size, pixels: p.pixels}
	for _, kept := range p.passes[p.applied:] {
		vertices := p.vertices[kept.run.Vertices.First : kept.run.Vertices.First+kept.run.Vertices.Count]
		indices := p.indices[kept.run.Indices.First : kept.run.Indices.First+kept.run.Indices.Count]
		r.pass(into, kept.from, kept.run, vertices, indices)
	}
	p.applied = len(p.passes)

	return p.pixels
}

// paint returns a painting of the size starting from the pixels, or from the color where there are
// none, reusing one let go of.
func (r *renderer) paint(size geom.Size[int], base []byte, color [4]float64) *painting {
	last := len(r.spare) - 1
	if last < 0 {
		r.spare = append(r.spare, &painting{})
		last = 0
	}
	p := r.spare[last]
	r.spare = r.spare[:last]
	p.size, p.base, p.color, p.applied = size, base, color, -1

	return p
}

// forget lets go of the painting of the texture, if it has one, to be reused.
func (r *renderer) forget(id draw.TextureID) {
	if t := r.textures[id]; t.isTarget() {
		t.painting.reset()
		r.spare = append(r.spare, t.painting)
	}
}

// texture is the size and the premultiplied pixels of a texture, or the painting of a target,
// which holds its pixels.
type texture struct {
	size     geom.Size[int]
	pixels   []byte
	painting *painting
}

// isTarget reports whether the texture is a target, drawn into through its painting.
func (t texture) isTarget() bool {
	return t.painting != nil
}

// isEmpty reports whether the texture holds no texel.
func (t texture) isEmpty() bool {
	return !t.size.IsPositive()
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
