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
// far each advances the pen and how far the pairs of them are kerned. Its zero value draws and
// measures nothing.
type Font struct {
	glyphs map[rune]glyph
	runes  map[draw.Sprite]rune
	kerns  map[pair]float64
	ascent float64
	height float64
}

// FontFromFace returns the face baked with the runes, in a texture created through the textures. A
// rune the face lacks, a repeated rune and a newline are not baked.
func FontFromFace(face font.Face, textures *engine.Textures, runes string) Font {
	metrics := face.Metrics()
	f := Font{
		glyphs: map[rune]glyph{},
		runes:  map[draw.Sprite]rune{},
		kerns:  map[pair]float64{},
		ascent: float64(metrics.Ascent.Ceil()),
		height: float64(metrics.Height.Ceil()),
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
	return FontFromFace(basicfont.Face7x13, textures, ASCII)
}

// LineHeight returns the distance between the baselines of two lines.
func (f Font) LineHeight() float64 {
	return f.height
}

// Measure returns the size of the text as Draw lays it out: the advance of its widest line, and
// the line height times its lines, a trailing newline starting none.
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

// Draw records the glyphs of the text onto the target, placed by the transform in the style. Each
// glyph sits on a whole unit, so text drawn through a transform that keeps pixels whole stays
// sharp.
func (f Font) Draw(target engine.Target, text string, transform geom.Matrix[float64], style draw.Style) {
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
			x := math.Round(pen.X)
			target.Draw(g.sprite, transform.Translate(x+g.center.X, pen.Y+g.center.Y), style)
		}
		pen.X += g.advance
		previous = r
	}
}

// Texts returns an iterator over the texts the font drew among the commands, read back from their
// glyphs in the order recorded. A glyph continues the text of the one before it where it is drawn
// in the same style, on the same layer and through the same transform but for where it sits, and
// sits where Draw puts it after that glyph: on the same line, read with as many spaces as fill a
// gap, or at the start of a line some line heights below, read with as many newlines. Any other
// glyph starts a text, and a command of no glyph of the font is skipped. Positions match within
// half a unit, a line starts where the first glyph of its text sits, and the spaces that lead or
// end a text and the runes the font was not baked with are not read back.
func (f Font) Texts(commands []draw.Command) iter.Seq[string] {
	return func(yield func(string) bool) {
		var text reader
		for _, command := range commands {
			r, ok := f.runes[command.Sprite]
			if !ok || text.follow(command, r) {
				continue
			}

			if text.Len() > 0 && !yield(text.String()) {
				return
			}
			text.start(f, command, r)
		}
		if text.Len() > 0 {
			yield(text.String())
		}
	}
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
		g.center = geom.BoxFromImage[float64](m.bounds).Center().Vector()
		f.glyphs[m.rune] = g
		f.runes[g.sprite] = m.rune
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
func (f *Font) float(value fixed.Int26_6) float64 {
	return float64(value) / 64
}

// fit returns how much of the paragraph its first line takes: the words that fit the width, the
// first of them whatever its width, up to the end of the last of them.
func (f Font) fit(paragraph string, width float64) int {
	cut := 0
	for i := 0; i <= len(paragraph); i++ {
		if i < len(paragraph) && (paragraph[i] != ' ' || i > 0 && paragraph[i-1] == ' ') {
			continue
		}

		if cut > 0 && f.Measure(paragraph[:i]).Width > width {
			break
		}

		cut = i
	}

	return cut
}

// kerning returns how far the pair moves the pen, nothing after the start of a line.
func (f Font) kerning(previous, next rune) float64 {
	return f.kerns[pair{previous: previous, next: next}]
}

// glyph is a baked rune: its sprite, none for a glyph that covers nothing, the offset of the
// sprite's center from the pen on the baseline, and how far it advances the pen.
type glyph struct {
	sprite  draw.Sprite
	center  geom.Vector[float64]
	advance float64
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

// reader is a text being read back from its glyphs: the text read so far, the font, the first
// glyph, the inverse of its transform without the translation, and the pen after the last glyph
// and its rune, the pen of the first glyph at the origin. Its zero value follows no glyph.
type reader struct {
	strings.Builder
	font     Font
	first    draw.Command
	center   geom.Vector[float64]
	inverse  geom.Matrix[float64]
	pen      geom.Point[float64]
	previous rune
}

// start begins the text again at the glyph of the rune drawn by the command.
func (t *reader) start(font Font, command draw.Command, r rune) {
	*t = reader{font: font, first: command, center: font.glyphs[r].center, previous: -1}
	if linear := command.Transform.Cast[float64](); linear.IsInvertible() {
		linear.C, linear.F = 0, 0
		t.inverse = linear.Inverse()
	}
	t.WriteRune(r)
	t.advance(r)
}

// follow reads the glyph of the rune drawn by the command into the text, after the newlines and
// spaces that put it there, and reports whether it continues the text, leaving the pen anywhere
// where it does not.
func (t *reader) follow(command draw.Command, r rune) bool {
	if !t.continues(command) {
		return false
	}

	moved := command.Transform.Translation().Subtract(t.first.Transform.Translation()).Cast[float64]().Transform(t.inverse)
	at := moved.Add(t.center).Subtract(t.font.glyphs[r].center).Point()
	if !at.IsFinite() {
		return false
	}
	newlines, ok := t.newlines(at.Y)
	if !ok {
		return false
	}
	spaces, ok := t.fill(at.X, r)
	if !ok {
		return false
	}

	for range newlines {
		t.WriteByte('\n')
	}
	for range spaces {
		t.WriteByte(' ')
	}
	t.WriteRune(r)
	t.advance(r)

	return true
}

// continues reports whether the command draws in the style, on the layer and through the
// transform of the first glyph, but for its translation, which an invertible transform maps back.
func (t *reader) continues(command draw.Command) bool {
	a, b := command.Transform, t.first.Transform

	return t.Len() > 0 && command.Style == t.first.Style && command.Layer == t.first.Layer &&
		a.A == b.A && a.B == b.B && a.D == b.D && a.E == b.E && b.IsInvertible()
}

// newlines moves the pen to the start of the line at the height, and returns how many lines below
// the pen it is, none for the line of the pen, and false for a height no line is at.
func (t *reader) newlines(y float64) (int, bool) {
	lines := 0
	if t.font.height > 0 {
		lines = int(math.Round((y - t.pen.Y) / t.font.height))
	}
	line := t.pen.Y + float64(float64(lines)*t.font.height)
	if lines < 0 || !t.near(y, line) {
		return 0, false
	}

	if lines > 0 {
		t.pen = geom.Pt(0, line)
		t.previous = -1
	}

	return lines, true
}

// fill advances the pen over as many spaces as put the glyph of the rune at x and returns how
// many, and false where none do.
func (t *reader) fill(x float64, r rune) (int, bool) {
	space, baked := t.font.glyphs[' ']
	for spaces := 0; ; spaces++ {
		at := math.Round(t.pen.X + t.font.kerning(t.previous, r))
		if t.near(at, x) {
			return spaces, true
		}
		if at > x || !baked || space.advance <= 0 {
			return 0, false
		}
		t.advance(' ')
	}
}

// advance moves the pen past the glyph of the rune, kerned after the rune before it.
func (t *reader) advance(r rune) {
	t.pen.X += t.font.kerning(t.previous, r) + t.font.glyphs[r].advance
	t.previous = r
}

// near reports whether the positions are within half a unit.
func (t *reader) near(a, b float64) bool {
	return geom.EqualDelta(a, b, 0.5)
}
