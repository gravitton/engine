package ebitengine

import (
	"image"
	"image/color"

	"github.com/gravitton/engine/driver"
	geom "github.com/gravitton/geometry"
	"github.com/hajimehoshi/ebiten/v2"
)

// presenter keeps the textures of the engine as Ebitengine images and draws frames with them.
type presenter struct {
	textures map[driver.TextureID]*ebiten.Image
	fill     color.RGBA
	vertices []ebiten.Vertex
	options  ebiten.DrawTrianglesOptions
}

func newPresenter() presenter {
	return presenter{options: ebiten.DrawTrianglesOptions{ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha}}
}

// apply creates the textures of the frame and writes their uploads. On its first call, once the
// graphics are ready, it makes the white image of the zero texture, whose texels are sampled at
// its middle, away from the edges a filter would blend.
func (p *presenter) apply(frame *driver.Frame) {
	if p.textures == nil {
		white := p.newImage(image.Rect(0, 0, 3, 3))
		white.Fill(image.White)
		p.textures = map[driver.TextureID]*ebiten.Image{0: white}
	}
	for _, create := range frame.Creates {
		p.textures[create.ID] = p.newImage(image.Rect(0, 0, create.Size.Width, create.Size.Height))
	}
	for _, upload := range frame.Uploads {
		p.textures[upload.Texture].WritePixels(upload.Pixels)
	}
}

// draw clears the screen itself, Ebitengine's own clear being off, so the frame's clears are the
// only pass over every pixel, and then draws the triangles from their textures. A clear's color
// is passed through the fill field, since a pointer boxes into a color.Color without the
// allocation the value would cost.
func (p *presenter) draw(screen *ebiten.Image, frame *driver.Frame) {
	if len(frame.Clears) == 0 {
		screen.Clear()
	}
	for _, c := range frame.Clears {
		p.fill = c.Color
		screen.Fill(&p.fill)
	}

	for _, run := range frame.Draws {
		p.vertices = p.appendVertices(p.vertices[:0], frame.Vertices[run.Vertices.First:run.Vertices.First+run.Vertices.Count], run.Texture == 0)
		screen.DrawTriangles(p.vertices, frame.Indices[run.Indices.First:run.Indices.First+run.Indices.Count], p.textures[run.Texture], &p.options)
	}
}

// newImage returns an image of the bounds that Ebitengine's atlas never repacks.
func (p *presenter) newImage(bounds image.Rectangle) *ebiten.Image {
	return ebiten.NewImageWithOptions(bounds, &ebiten.NewImageOptions{Unmanaged: true})
}

// appendVertices appends the vertices as Ebitengine takes them, sampling their texels, or the
// middle of the white image for a white draw, to dst and returns the extended slice.
func (p *presenter) appendVertices(dst []ebiten.Vertex, vertices []driver.Vertex, white bool) []ebiten.Vertex {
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
