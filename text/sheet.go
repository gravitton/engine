package text

import (
	"image"
	imagedraw "image/draw"
	"math"
	"slices"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// sheet is the glyphs of a font baked into one texture at a scale, the pixels of the display a
// point spans: each rune that covers something, none before it is baked.
type sheet struct {
	glyphs  map[rune]glyph
	texture draw.TextureID
	scale   float64
}

// bake bakes the runes of the face, sized in the pixels of the scale, with an outline of the width
// in points around each, none for a width that is not positive and finite, in place of the glyphs
// the sheet held.
func (s *sheet) bake(face font.Face, scale, outline float64, textures *engine.Textures, runes string) {
	s.glyphs, s.texture, s.scale = map[rune]glyph{}, 0, scale

	var masks []mask
	for _, r := range runes {
		if _, baked := s.glyphs[r]; baked || r == '\n' {
			continue
		}
		bounds, picture, at, _, ok := face.Glyph(fixed.Point26_6{}, r)
		if !ok {
			continue
		}

		s.glyphs[r] = glyph{}
		if m, visible := maskOf(r, bounds, picture, at); visible {
			masks = append(masks, m)
			if outline > 0 && !math.IsInf(outline, 1) {
				masks = append(masks, m.outline(outline*scale))
			}
		}
	}

	s.pack(textures, masks)
}

// pack packs the masks into one picture, made a texture, and gives each glyph its region.
func (s *sheet) pack(textures *engine.Textures, masks []mask) {
	packing := newShelves(masks)
	regions := make([]geom.Box[int], len(masks))
	for i, m := range masks {
		size := geom.SizeFromImage[int](m.bounds)
		regions[i] = geom.BoxFromMin(packing.place(size), size)
	}

	atlas := image.NewAlpha(image.Rect(0, 0, packing.width, packing.height()))
	for i, m := range masks {
		imagedraw.Draw(atlas, regions[i].Rectangle().Rectangle(), m.pixels, image.Point{}, imagedraw.Src)
	}
	texture := textures.CreateFromImage(atlas)

	for i, m := range masks {
		g := s.glyphs[m.rune]
		sprite := draw.Sprite{Texture: texture, Region: regions[i]}
		g.center = geom.BoxFromImage[float64](m.bounds).Center().Vector().Divide(s.scale)
		if m.outlined {
			g.outline = sprite
		} else {
			g.sprite = sprite
		}
		s.glyphs[m.rune] = g
	}
	s.texture = texture.ID
}

// glyph is a baked rune: its sprite, none for a glyph that covers nothing, the sprite of its
// outline, none in a font without one, and the offset of the center of both from the pen on the
// baseline.
type glyph struct {
	sprite  draw.Sprite
	outline draw.Sprite
	center  geom.Vector[float64]
}

// spriteOf returns the sprite of the glyph, or of its outline.
func (g glyph) spriteOf(outlined bool) draw.Sprite {
	if outlined {
		return g.outline
	}

	return g.sprite
}

// mask is the coverage of the glyph of a rune, or of its outline, at its bounds about the pen.
type mask struct {
	rune     rune
	outlined bool
	bounds   image.Rectangle
	pixels   *image.Alpha
}

// maskOf returns the coverage of the glyph of the rune copied out of the face, which may reuse its
// own, and false for a glyph that covers nothing.
func maskOf(r rune, bounds image.Rectangle, picture image.Image, at image.Point) (mask, bool) {
	pixels := image.NewAlpha(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	imagedraw.DrawMask(pixels, pixels.Rect, image.Opaque, image.Point{}, picture, at, imagedraw.Src)
	if !slices.ContainsFunc(pixels.Pix, func(value byte) bool { return value != 0 }) {
		return mask{}, false
	}

	return mask{rune: r, bounds: bounds, pixels: pixels}, true
}

// outline returns the mask of the glyph grown by the radius in pixels on every side, its edge as
// smooth as that of the glyph: a pixel is covered as the pixel of the glyph within the radius of it
// that covers it most, one on the rim of the radius in part.
func (m mask) outline(radius float64) mask {
	reach := int(math.Ceil(radius))
	bounds := m.bounds.Inset(-reach)
	pixels := image.NewAlpha(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	for dy := -reach; dy <= reach; dy++ {
		for dx := -reach; dx <= reach; dx++ {
			part := geom.Clamp(radius+0.5-math.Hypot(float64(dx), float64(dy)), 0, 1)
			if part > 0 {
				m.spread(pixels, geom.Vec(reach+dx, reach+dy), part)
			}
		}
	}

	return mask{rune: m.rune, outlined: true, bounds: bounds, pixels: pixels}
}

// spread raises the pixels to the part of the coverage of the glyph moved by the offset, where it
// is more.
func (m mask) spread(pixels *image.Alpha, offset geom.Vector[int], part float64) {
	for y := range m.pixels.Rect.Dy() {
		from := m.pixels.Pix[y*m.pixels.Stride:][:m.pixels.Rect.Dx()]
		to := pixels.Pix[(y+offset.Y)*pixels.Stride+offset.X:]
		for x, value := range from {
			to[x] = max(to[x], uint8(math.Round(float64(value)*part)))
		}
	}
}

// shelves packs boxes in rows from the top, each row as tall as its tallest box, keeping a texel
// between them so no glyph samples its neighbour.
type shelves struct {
	width   int
	next    geom.Point[int]
	tallest int
}

// newShelves returns shelves as wide as the widest mask and about as wide as they are tall once
// every mask is placed.
func newShelves(masks []mask) shelves {
	widest, area := 0, 0
	for _, m := range masks {
		size := geom.SizeFromImage[int](m.bounds)
		widest = max(widest, size.Width+padding)
		area += (size.Width + padding) * (size.Height + padding)
	}

	return shelves{width: max(widest, int(math.Ceil(math.Sqrt(float64(area)))))}
}

// place returns where a box of the size goes, starting a row where the current one has no room.
func (s *shelves) place(size geom.Size[int]) geom.Point[int] {
	if s.next.X+size.Width+padding > s.width {
		s.next = geom.Pt(0, s.next.Y+s.tallest+padding)
		s.tallest = 0
	}
	at := s.next
	s.next.X += size.Width + padding
	s.tallest = max(s.tallest, size.Height)

	return at
}

// height returns the height the rows placed so far take.
func (s *shelves) height() int {
	return s.next.Y + s.tallest
}
