package ebitengine

import (
	"image"
	"image/color"
	"slices"

	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
	"github.com/hajimehoshi/ebiten/v2"
)

// renderer keeps the textures of the engine as Ebitengine images, draws frames with them and
// keeps the capture of the last, its pixels in a buffer it reuses.
type renderer struct {
	textures map[driver.TextureID]*ebiten.Image
	targets  map[driver.TextureID]bool
	fill     color.RGBA
	vertices []ebiten.Vertex
	options  ebiten.DrawTrianglesOptions
	capture  driver.Capture
}

func newRenderer() renderer {
	return renderer{options: ebiten.DrawTrianglesOptions{ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha}}
}

// apply creates the textures of the frame and writes their uploads, but for those of a texture
// never created. On its first call, once the
// graphics are ready, it makes the white image of the zero texture, whose texels are sampled at
// its middle, away from the edges a filter would blend.
func (r *renderer) apply(frame *driver.Frame) {
	if r.textures == nil {
		white := r.newImage(image.Rect(0, 0, 3, 3))
		white.Fill(image.White)
		r.textures = map[driver.TextureID]*ebiten.Image{0: white}
		r.targets = map[driver.TextureID]bool{}
	}
	for _, create := range frame.Creates {
		r.textures[create.Texture] = r.newImage(image.Rect(0, 0, create.Size.Width, create.Size.Height))
		r.targets[create.Texture] = create.Target
	}
	for _, upload := range frame.Uploads {
		if texture, created := r.textures[upload.Texture]; created {
			texture.WritePixels(upload.Pixels)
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

		r.vertices = r.appendVertices(r.vertices[:0], frame.Vertices[run.Vertices.First:run.Vertices.First+run.Vertices.Count], run.Texture == 0)
		into.DrawTriangles(r.vertices, frame.Indices[run.Indices.First:run.Indices.First+run.Indices.Count], texture, &r.options)
	}

	r.captureScreen(screen, frame.Capture)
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
func (r *renderer) target(screen *ebiten.Image, target driver.TextureID) (*ebiten.Image, bool) {
	if target == 0 {
		return screen, true
	}

	return r.textures[target], r.targets[target]
}

// captureScreen reads the pixels of the screen into the capture when asked, which Ebitengine keeps
// premultiplied as the contract does, or empties it.
func (r *renderer) captureScreen(screen *ebiten.Image, asked bool) {
	if asked {
		size := geom.Sz(screen.Bounds().Dx(), screen.Bounds().Dy())
		length := 4 * size.Area()
		pixels := slices.Grow(r.capture.Pixels[:0], length)[:length]
		screen.ReadPixels(pixels)
		r.capture = driver.Capture{Size: size, Pixels: pixels}
		return
	}

	r.capture = driver.Capture{Pixels: r.capture.Pixels[:0]}
}

// deliver returns the capture and empties the one kept, whose pixels the one returned borrows until
// the next draw, so a capture is given to one frame alone.
func (r *renderer) deliver() driver.Capture {
	capture := r.capture
	r.capture = driver.Capture{Pixels: capture.Pixels[:0]}

	return capture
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
