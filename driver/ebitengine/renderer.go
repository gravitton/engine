package ebitengine

import (
	"image"
	"image/color"
	"slices"

	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
	"github.com/hajimehoshi/ebiten/v2"
)

// shaderSource is the Kage shader of a draw Ebitengine's own cannot make: one sampled linearly,
// which Ebitengine leaves undefined past the edge of a texture, or changed by an effect. It samples
// the texel nearest to a point, or the four whose centers surround it, clamped to the texture,
// multiplies it by the color of its corner and desaturates it toward its luma.
//
//ebitengine:shadersource
const shaderSource = `//kage:unit pixels

package main

var Linear float
var Desaturation float

func Fragment(dst vec4, src vec2, color vec4) vec4 {
	clr := sample(src) * color
	gray := dot(clr.rgb, vec3(0.2126, 0.7152, 0.0722))

	return vec4(mix(clr.rgb, vec3(gray), Desaturation), clr.a)
}

func sample(src vec2) vec4 {
	low := imageSrc0Origin() + 0.5
	high := imageSrc0Origin() + imageSrc0Size() - 0.5
	if Linear == 0 {
		return imageSrc0At(clamp(src, low, high))
	}

	first := clamp(src-0.5, low, high)
	last := clamp(src+0.5, low, high)
	rate := fract(src + 0.5)
	above := mix(imageSrc0At(first), imageSrc0At(vec2(last.x, first.y)), rate.x)
	below := mix(imageSrc0At(vec2(first.x, last.y)), imageSrc0At(last), rate.x)

	return mix(above, below, rate.y)
}
`

// blendMultiply is draw.BlendMultiply as Ebitengine takes it.
var blendMultiply = ebiten.Blend{
	BlendFactorSourceRGB:        ebiten.BlendFactorDestinationColor,
	BlendFactorSourceAlpha:      ebiten.BlendFactorDestinationAlpha,
	BlendFactorDestinationRGB:   ebiten.BlendFactorOneMinusSourceAlpha,
	BlendFactorDestinationAlpha: ebiten.BlendFactorOneMinusSourceAlpha,
	BlendOperationRGB:           ebiten.BlendOperationAdd,
	BlendOperationAlpha:         ebiten.BlendOperationAdd,
}

// renderer keeps the textures of the engine as Ebitengine images, draws frames with them and keeps
// the screenshot of the last, its pixels in a buffer it reuses. The uniforms of its shader are
// slices of one value, kept in the map of its options from the start, so setting one allocates
// nothing.
type renderer struct {
	textures      map[draw.TextureID]*ebiten.Image
	targets       map[draw.TextureID]bool
	freed         []draw.TextureID
	fill          color.RGBA
	vertices      []ebiten.Vertex
	options       ebiten.DrawTrianglesOptions
	shader        *ebiten.Shader
	shaderOptions ebiten.DrawTrianglesShaderOptions
	linear        []float32
	desaturation  []float32
	screenshot    driver.Screenshot
}

func newRenderer() renderer {
	r := renderer{
		options:      ebiten.DrawTrianglesOptions{ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha},
		linear:       make([]float32, 1),
		desaturation: make([]float32, 1),
	}
	r.shaderOptions.Uniforms = map[string]any{"Linear": r.linear, "Desaturation": r.desaturation}

	return r
}

// apply lets go of the textures the frame before freed, which Ebitengine may draw again or never,
// creates the textures of the frame and writes their uploads, but for those of a texture never
// created, and keeps what the frame frees for the next. On its first call, once the graphics are
// ready, it makes the white image of the zero texture, whose texels are sampled at its middle, away
// from the edges a filter would blend, and compiles its shader, whose source never fails.
func (r *renderer) apply(frame *driver.Frame) {
	if r.textures == nil {
		white := r.newImage(image.Rect(0, 0, 3, 3))
		white.Fill(image.White)
		r.textures = map[draw.TextureID]*ebiten.Image{0: white}
		r.targets = map[draw.TextureID]bool{}
		r.shader, _ = ebiten.NewShader([]byte(shaderSource))
	}
	r.release()
	for _, create := range frame.Creates {
		r.textures[create.Texture] = r.newImage(image.Rect(0, 0, create.Size.Width, create.Size.Height))
		r.targets[create.Texture] = create.Target
	}
	for _, upload := range frame.Uploads {
		if texture, created := r.textures[upload.Texture]; created {
			texture.WritePixels(upload.Pixels)
		}
	}
	r.freed = append(r.freed[:0], frame.Frees...)
}

// release deallocates the textures freed, but for the zero texture, and lets go of them.
func (r *renderer) release() {
	for _, id := range r.freed {
		if texture, created := r.textures[id]; created && id != 0 {
			texture.Deallocate()
			delete(r.textures, id)
			delete(r.targets, id)
		}
	}
}

// draw clears the screen itself, Ebitengine's own clear being off, so the frame's clears are the
// only pass over every pixel, fills the targets the frame clears, draws the triangles from their
// textures into their targets, but for those of a texture never created or a target never created
// as one, and captures the screen.
// A clear's color is passed through the fill field, since a pointer boxes into a color.Color
// without the allocation the value would cost.
func (r *renderer) draw(screen *ebiten.Image, frame *driver.Frame) {
	if !r.isScreenCleared(frame) {
		screen.Clear()
	}
	for _, c := range frame.Clears {
		if into, drawn := r.target(screen, c.Target); drawn {
			r.fill = c.Color
			into.Fill(&r.fill)
		}
	}

	for _, run := range frame.Draws {
		into, drawn := r.target(screen, run.Target)
		texture, created := r.textures[run.Texture]
		if !drawn || !created {
			continue
		}

		into, drawn = r.clip(into, run.Clip)
		if !drawn {
			continue
		}

		r.vertices = r.appendVertices(r.vertices[:0], frame.Vertices[run.Vertices.First:run.Vertices.First+run.Vertices.Count], run.Texture == 0)
		r.drawTriangles(into, frame.Indices[run.Indices.First:run.Indices.First+run.Indices.Count], texture, run)
	}

	r.captureScreen(screen, frame.Capture)
}

// drawTriangles draws the vertices, as indexed, from the texture into the image by the blend, the
// filter and the effect of the draw: through Ebitengine's own shader where it samples the nearest
// texel unchanged, and through the renderer's otherwise.
func (r *renderer) drawTriangles(into *ebiten.Image, indices []uint16, texture *ebiten.Image, run driver.Draw) {
	if run.Filter == draw.FilterLinear || run.Effect != (draw.Effect{}) {
		r.linear[0] = 0
		if run.Filter == draw.FilterLinear {
			r.linear[0] = 1
		}
		r.desaturation[0] = float32(run.Effect.Desaturation)
		r.shaderOptions.Blend = r.blend(run.Blend)
		r.shaderOptions.Images[0] = texture
		into.DrawTrianglesShader(r.vertices, indices, r.shader, &r.shaderOptions)

		return
	}

	r.options.Blend = r.blend(run.Blend)
	into.DrawTriangles(r.vertices, indices, texture, &r.options)
}

// clip returns the part of the image within the clip, the whole image for the zero clip, and false
// where the clip leaves none of it.
func (r *renderer) clip(into *ebiten.Image, clip geom.Box[int]) (*ebiten.Image, bool) {
	if clip.IsZero() {
		return into, true
	}

	within := image.Rectangle{Min: image.Pt(clip.Min.XY()), Max: image.Pt(clip.Max.XY())}.Intersect(into.Bounds())
	if within.Empty() {
		return nil, false
	}

	return into.SubImage(within).(*ebiten.Image), true
}

// blend returns the blend as Ebitengine takes it, and its zero blend, the source over the
// destination, for one the contract does not name.
func (r *renderer) blend(blend draw.Blend) ebiten.Blend {
	switch blend {
	case draw.BlendOver:
		return ebiten.BlendSourceOver
	case draw.BlendAdd:
		return ebiten.BlendLighter
	case draw.BlendMultiply:
		return blendMultiply
	default:
		return ebiten.Blend{}
	}
}

// isScreenCleared reports whether a clear of the frame fills the screen.
func (r *renderer) isScreenCleared(frame *driver.Frame) bool {
	for _, c := range frame.Clears {
		if c.Target == 0 {
			return true
		}
	}

	return false
}

// target returns the image drawn into for the target, the screen for the zero ID, and false for a
// texture never created as a target.
func (r *renderer) target(screen *ebiten.Image, target draw.TextureID) (*ebiten.Image, bool) {
	if target == 0 {
		return screen, true
	}

	return r.textures[target], r.targets[target]
}

// captureScreen reads the pixels of the screen into the screenshot when asked, which Ebitengine
// keeps premultiplied as the contract does, or empties it.
func (r *renderer) captureScreen(screen *ebiten.Image, asked bool) {
	if asked {
		size := geom.Sz(screen.Bounds().Dx(), screen.Bounds().Dy())
		length := 4 * size.Area()
		pixels := slices.Grow(r.screenshot.Pixels[:0], length)[:length]
		screen.ReadPixels(pixels)
		r.screenshot = driver.Screenshot{Size: size, Pixels: pixels}
		return
	}

	r.screenshot = driver.Screenshot{Pixels: r.screenshot.Pixels[:0]}
}

// deliver returns the screenshot and empties the one kept, whose pixels the one returned borrows
// until the next draw, so a screenshot is given to one frame alone.
func (r *renderer) deliver() driver.Screenshot {
	screenshot := r.screenshot
	r.screenshot = driver.Screenshot{Pixels: screenshot.Pixels[:0]}

	return screenshot
}

// newImage returns an image of the bounds that Ebitengine's atlas never repacks.
func (r *renderer) newImage(bounds image.Rectangle) *ebiten.Image {
	return ebiten.NewImageWithOptions(bounds, &ebiten.NewImageOptions{Unmanaged: true})
}

// appendVertices appends the vertices as Ebitengine takes them, sampling their texels, or the
// middle of the white image for a white draw, to dst and returns the extended slice.
func (r *renderer) appendVertices(dst []ebiten.Vertex, vertices []driver.Vertex, white bool) []ebiten.Vertex {
	for _, v := range vertices {
		texel := v.Texel
		if white {
			texel = geom.Pt[float32](1.5, 1.5)
		}
		dst = append(dst, ebiten.Vertex{
			DstX:   v.Position.X,
			DstY:   v.Position.Y,
			SrcX:   texel.X,
			SrcY:   texel.Y,
			ColorR: float32(v.Color.R) / 255,
			ColorG: float32(v.Color.G) / 255,
			ColorB: float32(v.Color.B) / 255,
			ColorA: float32(v.Color.A) / 255,
		})
	}

	return dst
}
