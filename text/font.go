package text

import (
	"image"
	imagedraw "image/draw"
	"iter"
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

// ASCII is the printable runes of ASCII, from the space to the tilde: the runes BasicFont bakes,
// and those to add the letters of a language to.
const ASCII = " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~"

// padding is the texels kept between the glyphs of a texture.
const padding = 1

// Font is a face at one size baked into a texture: the glyphs of the runes it was baked with, how
// far each advances the pen and how far the pairs of them are kerned, in points, and the pixels of
// the display a point of it spans; a font baked from a typeface also keeps that typeface and its
// size, and the outlines of its glyphs where it was baked with them.
// Its zero value draws and measures nothing.
type Font struct {
	glyphs   map[rune]glyph
	kerns    map[pair]float64
	texture  draw.TextureID
	scale    float64
	ascent   float64
	height   float64
	typeface Typeface
	size     float64
}

// FontFromFace returns the face baked with the runes, in a texture created through the textures, a
// texel a point. A rune the face lacks, a repeated rune and a newline are not baked.
func FontFromFace(face font.Face, textures *engine.Textures, runes string) Font {
	return FontFromScaledFace(face, 1, textures, runes)
}

// FontFromScaledFace returns the face, sized in the pixels of a display of the scale, the pixels a
// point spans, baked with the runes as FontFromFace bakes them: measured and drawn in points, a
// texel a pixel, so a text is as large on any display and as sharp as its pixels. A scale that is
// not positive bakes a texel a point.
func FontFromScaledFace(face font.Face, scale float64, textures *engine.Textures, runes string) Font {
	return fontFromFace(face, scale, 0, textures, runes)
}

// fontFromFace returns the face baked as FontFromScaledFace bakes it, with the outline of every
// glyph as wide as the points given, and none for no width.
func fontFromFace(face font.Face, scale, outline float64, textures *engine.Textures, runes string) Font {
	if scale <= 0 || math.IsNaN(scale) {
		scale = 1
	}

	metrics := face.Metrics()
	f := Font{
		glyphs: map[rune]glyph{},
		kerns:  map[pair]float64{},
		scale:  scale,
		ascent: float64(metrics.Ascent.Ceil()) / scale,
		height: float64(metrics.Height.Ceil()) / scale,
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
			if outline > 0 && !math.IsInf(outline, 1) {
				masks = append(masks, m.outline(outline*scale))
			}
		}
	}
	f.bake(textures, masks)
	f.kern(face)

	return f
}

// BasicFont returns the font of a fixed face of seven by thirteen pixels that needs no file, baked
// with the printable ASCII runes.
func BasicFont(textures *engine.Textures) Font {
	return FontFromFace(basicfont.Face7x13, textures, ASCII)
}

// Typeface returns the typeface the font was baked from, and the zero typeface for a font of a
// face.
func (f Font) Typeface() Typeface {
	return f.typeface
}

// Size returns the size in points the font was baked at from its typeface, and zero for a font of a
// face.
func (f Font) Size() float64 {
	return f.size
}

// LineHeight returns the distance between the baselines of two lines.
func (f Font) LineHeight() float64 {
	return f.height
}

// Measure returns the size of the text as Draw lays it out: the advance of its widest line, and the
// line height times its lines, a trailing newline starting none.
func (f Font) Measure(text string) geom.Size[float64] {
	var size geom.Size[float64]
	for line := range strings.Lines(text) {
		width := float64(0)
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

// Lines returns an iterator over the lines of the text and the index of the byte each starts at,
// each broken at its spaces to fit the width, a word wider than the width alone on its line, and
// the spaces where a line breaks dropped; an infinite width breaks none. An empty text has no line,
// and a trailing newline starts none, as Measure counts them.
func (f Font) Lines(text string, width float64) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for start := 0; start < len(text); {
			paragraph := text[start:]
			end := strings.IndexByte(paragraph, '\n')
			if end < 0 {
				end = len(paragraph)
			}

			cut := f.fit(paragraph[:end], width)
			if !yield(start, paragraph[:cut]) {
				return
			}

			next := cut + len(paragraph[cut:end]) - len(strings.TrimLeft(paragraph[cut:end], " "))
			if next == end {
				next = end + 1
			}

			start += next
		}
	}
}

// Draw records the glyphs of the text onto the target in the style, the point of its box the anchor
// names on the origin of the transform: a corner for a diagonal, the middle of an edge for a
// cardinal, and the center for DirectionNone, its box as Measure gives it. It annotates the text
// beside the glyphs where it drew any. The transform placed is moved onto a whole unit and each
// glyph sits on one, so text drawn through a transform that keeps pixels whole stays sharp,
// wherever it is anchored.
func (f Font) Draw(target engine.Target, text string, anchor geom.Direction, transform geom.Matrix[float64], style draw.Style) {
	if drawn := f.record(target, text, f.placed(text, anchor, transform), style, false); drawn > 0 {
		target.Annotate(text, drawn)
	}
}

// DrawAt records the glyphs of the text as Draw does, the point of its box the anchor names on the
// point.
func (f Font) DrawAt(target engine.Target, text string, anchor geom.Direction, point geom.Point[float64], style draw.Style) {
	f.Draw(target, text, anchor, geom.TranslationMatrix(point.XY()), style)
}

// DrawOutlined records the text as DrawAt does over its outlines, which are drawn in the color, its
// alpha multiplied by the alpha of the tint of the style, so the two fade together; the outlines of
// the whole text lie under its glyphs. A font baked with no outlines draws the text alone. The text
// is annotated once.
func (f Font) DrawOutlined(target engine.Target, text string, anchor geom.Direction, point geom.Point[float64], style draw.Style, outline draw.Color) {
	placed := f.placed(text, anchor, geom.TranslationMatrix(point.XY()))
	under := style
	under.Tint = outline.MultiplyAlpha(float64(style.Tint.NRGBA().A) / 255)

	if drawn := f.record(target, text, placed, under, true) + f.record(target, text, placed, style, false); drawn > 0 {
		target.Annotate(text, drawn)
	}
}

// Texts returns an iterator over the texts the font drew among the commands, in the order
// annotated: those of the annotations whose commands are all glyphs of the font, as Draw was given
// them.
func (f Font) Texts(annotations []draw.Annotation, commands []draw.Command) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, annotation := range annotations {
			if f.drew(annotation, commands) && !yield(annotation.Text) {
				return
			}
		}
	}
}

// placed returns the transform of the top-left corner of the box of the text, moved onto a whole
// unit, the point of the box the anchor names on the origin of the transform given.
func (f Font) placed(text string, anchor geom.Direction, transform geom.Matrix[float64]) geom.Matrix[float64] {
	point := geom.BoxFromSize(f.Measure(text)).Anchor(anchor)
	placed := transform.Translate(-point.X, -point.Y)
	placed.C, placed.F = f.round(placed.C), f.round(placed.F)

	return placed
}

// record records the glyphs of the text in the style, or the outlines of them, and returns how many
// it recorded.
func (f Font) record(target engine.Target, text string, placed geom.Matrix[float64], style draw.Style, outlined bool) int {
	pen := geom.Pt(0, f.ascent)
	previous := rune(-1)
	drawn := 0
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
		if sprite := g.spriteOf(outlined); !sprite.Region.IsZero() {
			x := f.round(pen.X)
			target.Draw(sprite, placed.Translate(x+g.center.X, pen.Y+g.center.Y).Scale(1/f.scale, 1/f.scale), style)
			drawn++
		}
		pen.X += g.advance
		previous = r
	}

	return drawn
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
		sprite := draw.Sprite{Texture: texture, Region: regions[i]}
		g.center = geom.BoxFromImage[float64](m.bounds).Center().Vector().Divide(f.scale)
		if m.outlined {
			g.outline = sprite
		} else {
			g.sprite = sprite
		}
		f.glyphs[m.rune] = g
	}
	f.texture = texture.ID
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

// float returns the value of a 26.6 fixed-point number of pixels in points.
func (f *Font) float(value fixed.Int26_6) float64 {
	return float64(value) / 64 / f.scale
}

// round returns the length in points moved onto the nearest whole pixel of the font.
func (f Font) round(length float64) float64 {
	return math.Round(float64(length*f.scale)) / f.scale
}

// fit returns how much of the paragraph its first line takes: the words that fit the width, the
// first of them whatever its width, up to the end of the last of them.
func (f Font) fit(paragraph string, width float64) int {
	cut, measured := 0, float64(0)
	previous := rune(-1)
	for i, r := range paragraph {
		if r == ' ' && (i == 0 || paragraph[i-1] != ' ') {
			if cut > 0 && measured > width {
				return cut
			}
			cut = i
		}
		if g, ok := f.glyphs[r]; ok {
			measured += f.kerning(previous, r) + g.advance
			previous = r
		}
	}
	if cut > 0 && measured > width {
		return cut
	}

	return len(paragraph)
}

// drew reports whether the font drew the annotation: whether it covers commands, all of them glyphs
// of the font.
func (f Font) drew(annotation draw.Annotation, commands []draw.Command) bool {
	if f.texture == 0 || annotation.Count <= 0 || annotation.First < 0 || annotation.First+annotation.Count > len(commands) {
		return false
	}

	for _, command := range commands[annotation.First : annotation.First+annotation.Count] {
		if command.Kind != draw.KindSprite || command.Sprite.Texture.ID != f.texture {
			return false
		}
	}

	return true
}

// kerning returns how far the pair moves the pen, nothing after the start of a line.
func (f Font) kerning(previous, next rune) float64 {
	return f.kerns[pair{previous: previous, next: next}]
}

// glyph is a baked rune: its sprite, none for a glyph that covers nothing, the sprite of its
// outline, none in a font without one, the offset of the center of both from the pen on the
// baseline, and how far it advances the pen.
type glyph struct {
	sprite  draw.Sprite
	outline draw.Sprite
	center  geom.Vector[float64]
	advance float64
}

// spriteOf returns the sprite of the glyph, or of its outline.
func (g glyph) spriteOf(outlined bool) draw.Sprite {
	if outlined {
		return g.outline
	}

	return g.sprite
}

// pair is two runes in the order they are drawn.
type pair struct {
	previous rune
	next     rune
}

// mask is the coverage of the glyph of a rune, or of its outline, at its bounds about the pen.
type mask struct {
	rune     rune
	outlined bool
	bounds   image.Rectangle
	pixels   *image.Alpha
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
