package text

import (
	"image"
	imagedraw "image/draw"
	"math"
	"slices"
	"strings"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const (
	printableASCII = " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~"
	padding        = 1
)

// Font is a face at one size baked into a texture: the glyphs of the runes it was baked with, how
// far each advances the pen and how far the pairs of them are kerned. Its zero value draws and
// measures nothing.
type Font struct {
	glyphs map[rune]glyph
	kerns  map[pair]float32
	ascent float32
	height float32
}

// FontFromFace returns the face baked with the runes, in a texture created through the textures. A
// rune the face lacks, a repeated rune and a newline are not baked.
func FontFromFace(face font.Face, textures *engine.Textures, runes string) Font {
	metrics := face.Metrics()
	f := Font{
		glyphs: map[rune]glyph{},
		kerns:  map[pair]float32{},
		ascent: float32(metrics.Ascent.Ceil()),
		height: float32(metrics.Height.Ceil()),
	}

	var masks []mask
	for _, r := range runes {
		if _, baked := f.glyphs[r]; baked || r == '\n' {
			continue
		}
		bounds, picture, at, advance, ok := face.Glyph(fixed.Point26_6{}, r)
		if !ok {
			continue
		}

		f.glyphs[r] = glyph{advance: f.float(advance)}
		if m, visible := f.mask(r, bounds, picture, at); visible {
			masks = append(masks, m)
		}
	}
	f.bake(textures, masks)
	f.kern(face)

	return f
}

// BasicFont returns the font of a fixed face of seven by thirteen pixels that needs no file,
// baked with the printable ASCII runes.
func BasicFont(textures *engine.Textures) Font {
	return FontFromFace(basicfont.Face7x13, textures, printableASCII)
}

// mask returns the coverage of the glyph of the rune copied out of the face, which may reuse its
// own, and false for a glyph that covers nothing.
func (f *Font) mask(r rune, bounds image.Rectangle, picture image.Image, at image.Point) (mask, bool) {
	pixels := image.NewAlpha(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	imagedraw.DrawMask(pixels, pixels.Rect, image.Opaque, image.Point{}, picture, at, imagedraw.Src)
	if !slices.ContainsFunc(pixels.Pix, func(value byte) bool { return value != 0 }) {
		return mask{}, false
	}

	return mask{rune: r, bounds: bounds, pixels: pixels}, true
}

// bake packs the masks into one picture, made a texture, and gives each glyph its region.
func (f *Font) bake(textures *engine.Textures, masks []mask) {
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
		g := f.glyphs[m.rune]
		g.sprite = draw.Sprite{Texture: texture, Region: regions[i]}
		g.center = geom.BoxFromImage[float32](m.bounds).Center().Vector()
		f.glyphs[m.rune] = g
	}
}

// kern keeps the kerning of every pair of baked runes the face kerns.
func (f *Font) kern(face font.Face) {
	for previous := range f.glyphs {
		for next := range f.glyphs {
			if kern := face.Kern(previous, next); kern != 0 {
				f.kerns[pair{previous: previous, next: next}] = f.float(kern)
			}
		}
	}
}

// float returns the value of a 26.6 fixed-point number.
func (f *Font) float(value fixed.Int26_6) float32 {
	return float32(value) / 64
}

// LineHeight returns the distance between the baselines of two lines.
func (f Font) LineHeight() float32 {
	return f.height
}

// Measure returns the size of the text as Draw lays it out: the advance of its widest line, and
// the line height times its lines, a trailing newline starting none.
func (f Font) Measure(text string) geom.Size[float32] {
	var size geom.Size[float32]
	for line := range strings.Lines(text) {
		width := float32(0)
		previous := rune(-1)
		for _, r := range strings.TrimSuffix(line, "\n") {
			g, ok := f.glyphs[r]
			if !ok {
				continue
			}
			width += f.kerning(previous, r) + g.advance
			previous = r
		}
		size.Width = max(size.Width, width)
		size.Height += f.height
	}

	return size
}

// Draw records the glyphs of the text onto the target, placed by the transform in the style. Each
// glyph sits on a whole unit, so text drawn through a transform that keeps pixels whole stays
// sharp.
func (f Font) Draw(target engine.Target, text string, transform geom.Matrix[float32], style draw.Style) {
	pen := geom.Pt(0, f.ascent)
	previous := rune(-1)
	for _, r := range text {
		if r == '\n' {
			pen = geom.Pt(0, pen.Y+f.height)
			previous = -1
			continue
		}
		g, ok := f.glyphs[r]
		if !ok {
			continue
		}

		pen.X += f.kerning(previous, r)
		if !g.sprite.Region.IsZero() {
			x := float32(math.Round(float64(pen.X)))
			target.Sprite(g.sprite, transform.Translate(x+g.center.X, pen.Y+g.center.Y), style)
		}
		pen.X += g.advance
		previous = r
	}
}

// kerning returns how far the pair moves the pen, nothing after the start of a line.
func (f Font) kerning(previous, next rune) float32 {
	return f.kerns[pair{previous: previous, next: next}]
}

// glyph is a baked rune: its sprite, none for a glyph that covers nothing, the offset of the
// sprite's center from the pen on the baseline, and how far it advances the pen.
type glyph struct {
	sprite  draw.Sprite
	center  geom.Vector[float32]
	advance float32
}

// pair is two runes in the order they are drawn.
type pair struct {
	previous rune
	next     rune
}

// mask is the coverage of the glyph of a rune, at its bounds about the pen.
type mask struct {
	rune   rune
	bounds image.Rectangle
	pixels *image.Alpha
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
