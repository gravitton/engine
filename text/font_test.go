package text_test

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/math/fixed"
)

func TestFontFromFace(t *testing.T) {
	t.Run("bakes every rune once into one texture", func(t *testing.T) {
		font := bake(t, basicfont.Face7x13, "abba")

		sprites := drawn(font, "ab")
		assert.Length(t, sprites, 2)
		assert.NotEqual(t, sprites[0].Sprite.Texture, draw.Texture{})
		assert.Equal(t, sprites[1].Sprite.Texture, sprites[0].Sprite.Texture)
		assert.NotEqual(t, sprites[1].Sprite.Region, sprites[0].Sprite.Region)
	})
	t.Run("keeps every glyph within the texture, apart from every other", func(t *testing.T) {
		font := text.BasicFont(textures(t))

		sprites := drawn(font, "!\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~")
		assert.Length(t, sprites, 94)
		for i, sprite := range sprites {
			texture := geom.BoxFromSize(sprite.Sprite.Texture.Size)
			assert.True(t, texture.ContainsBox(sprite.Sprite.Region))
			for _, other := range sprites[i+1:] {
				assert.False(t, sprite.Sprite.Region.IntersectsBox(other.Sprite.Region))
			}
		}
	})
	t.Run("bakes no rune it is not given", func(t *testing.T) {
		font := bake(t, basicfont.Face7x13, "a")

		assert.Length(t, drawn(font, "ab"), 1)
		assert.Equal(t, font.Measure("ab").Width, float64(7))
	})
	t.Run("bakes no rune the face lacks", func(t *testing.T) {
		font := bake(t, basicfont.Face7x13, "a€")

		assert.Empty(t, drawn(font, "€"))
		assert.Equal(t, font.Measure("€").Width, float64(0))
	})
	t.Run("bakes no newline", func(t *testing.T) {
		font := bake(t, basicfont.Face7x13, "a\n")

		sprites := drawn(font, "a\na")
		assert.Length(t, sprites, 2)
		assert.Equal(t, enginetest.Center(sprites[1]).Y-enginetest.Center(sprites[0]).Y, float32(13))
	})
	t.Run("bakes a glyph that covers nothing as an advance alone", func(t *testing.T) {
		font := bake(t, basicfont.Face7x13, " ")

		assert.Empty(t, drawn(font, " "))
		assert.Equal(t, font.Measure("  ").Width, float64(14))
	})
	t.Run("creates no texture for glyphs that cover nothing", func(t *testing.T) {
		font := bake(t, basicfont.Face7x13, "")

		assert.Equal(t, font.Measure("a"), geom.Sz[float64](0, 13))
	})
	t.Run("bakes the kerning of the pairs the face kerns", func(t *testing.T) {
		font := bake(t, kerned{Face: basicfont.Face7x13}, "AVB")

		assert.Equal(t, font.Measure("AV").Width, float64(12))
		assert.Equal(t, font.Measure("VA").Width, float64(14))
		sprites := drawn(font, "AV")
		assert.Equal(t, enginetest.Center(sprites[1]).X-enginetest.Center(sprites[0]).X, float32(5))
	})
}

func TestFontFromScaledFace(t *testing.T) {
	shared := textures(t)
	scaled := text.FontFromScaledFace(basicfont.Face7x13, 2, shared, "AB")

	t.Run("measures in points, the pixels of the face over the scale", func(t *testing.T) {
		assert.Equal(t, scaled.LineHeight(), 6.5)
		assert.Equal(t, scaled.Measure("AB"), geom.Sz(7.0, 6.5))
	})
	t.Run("draws a texel a pixel of the scale", func(t *testing.T) {
		sprites := drawn(scaled, "AB")
		assert.Equal(t, box(sprites[0]), geom.Bx(geom.Pt[float32](0, 0), geom.Pt[float32](3, 6.5)))
		assert.Equal(t, box(sprites[1]).Min.X, float32(3.5))
	})
	t.Run("moves the placed transform onto a whole pixel of the scale", func(t *testing.T) {
		var target enginetest.Target
		scaled.Draw(&target, "A", geom.TopLeft, geom.TranslationMatrix(10.3, 4.8), draw.Style{})

		assert.Equal(t, box(target.Commands[0]).Min, geom.Pt[float32](10.5, 5))
	})
	t.Run("bakes a texel a point for a scale that is not positive", func(t *testing.T) {
		for _, scale := range []float64{0, -2, math.NaN()} {
			font := text.FontFromScaledFace(basicfont.Face7x13, scale, shared, "A")
			assert.Equal(t, font.LineHeight(), 13.0)
		}
	})
}

func TestBasicFont(t *testing.T) {
	font := text.BasicFont(textures(t))

	t.Run("bakes the printable ASCII runes", func(t *testing.T) {
		assert.Equal(t, font.Measure(" ~").Width, float64(14))
		assert.Empty(t, drawn(font, "\té"))
	})
	t.Run("bakes glyphs six texels wide and thirteen tall", func(t *testing.T) {
		assert.Equal(t, drawn(font, "A")[0].Sprite.Region.Size(), geom.Sz(6, 13))
	})
}

func TestFont_Typeface(t *testing.T) {
	assert.Equal(t, text.BasicFont(textures(t)).Typeface(), text.Typeface{})
}

func TestFont_Size(t *testing.T) {
	assert.Zero(t, text.BasicFont(textures(t)).Size())
}

func TestFont_LineHeight(t *testing.T) {
	t.Run("is the distance between two baselines", func(t *testing.T) {
		assert.Equal(t, text.BasicFont(textures(t)).LineHeight(), float64(13))
	})
	t.Run("is zero for the zero font", func(t *testing.T) {
		assert.Equal(t, text.Font{}.LineHeight(), float64(0))
	})
}

func TestFont_Measure(t *testing.T) {
	font := text.BasicFont(textures(t))

	t.Run("is zero for no text", func(t *testing.T) {
		assert.Equal(t, font.Measure(""), geom.Size[float64]{})
	})
	t.Run("is the advance of one line", func(t *testing.T) {
		assert.Equal(t, font.Measure("Score"), geom.Sz[float64](35, 13))
	})
	t.Run("is the widest of several lines", func(t *testing.T) {
		assert.Equal(t, font.Measure("ab\nabcd\na"), geom.Sz[float64](28, 39))
	})
	t.Run("starts no line at a trailing newline", func(t *testing.T) {
		assert.Equal(t, font.Measure("a\n"), geom.Sz[float64](7, 13))
	})
	t.Run("counts an empty line", func(t *testing.T) {
		assert.Equal(t, font.Measure("a\n\nb"), geom.Sz[float64](7, 39))
	})
	t.Run("is zero for the zero font", func(t *testing.T) {
		assert.Equal(t, text.Font{}.Measure("Score\nLives"), geom.Size[float64]{})
	})
	t.Run("holds every glyph Draw places", func(t *testing.T) {
		for _, line := range fixtures {
			measured := geom.BoxFromSize(font.Measure(line))
			for _, sprite := range drawn(font, line) {
				assert.True(t, measured.ContainsBox(box(sprite).Float()))
			}
		}
	})
}

func TestFont_Lines(t *testing.T) {
	font := text.BasicFont(textures(t))
	cases := []struct {
		name  string
		text  string
		width float64
		lines []string
	}{
		{"breaks at the spaces to fit the width", "one two three", 50, []string{"one two", "three"}},
		{"breaks a paragraph into as many lines as its words fill", "one two three four", 50, []string{"one two", "three", "four"}},
		{"breaks none for an infinite width", "one two three", math.Inf(1), []string{"one two three"}},
		{"keeps the lines of the newlines, an empty one between two", "one\n\ntwo", math.Inf(1), []string{"one", "", "two"}},
		{"starts no line after a trailing newline", "one\n", math.Inf(1), []string{"one"}},
		{"has no line for an empty text", "", math.Inf(1), nil},
		{"puts a word wider than the width alone on its line", "extraordinary x", 20, []string{"extraordinary", "x"}},
		{"drops the spaces where a line breaks", "one   two", 30, []string{"one", "two"}},
		{"keeps the spaces that lead a paragraph", "  one", math.Inf(1), []string{"  one"}},
		{"keeps a paragraph of spaces", "   ", math.Inf(1), []string{"   "}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var lines []string
			for _, line := range font.Lines(c.text, c.width) {
				lines = append(lines, line)
			}
			assert.Equal(t, lines, c.lines)
		})
	}
	t.Run("stops where the range stops", func(t *testing.T) {
		var first string
		for _, line := range font.Lines("one\ntwo", math.Inf(1)) {
			first = line
			break
		}
		assert.Equal(t, first, "one")
	})
	t.Run("gives the index of the byte each line starts at", func(t *testing.T) {
		var starts []int
		for start, line := range font.Lines("one two\n\n  three four", 30) {
			starts = append(starts, start)
			assert.Equal(t, "one two\n\n  three four"[start:start+len(line)], line)
		}
		assert.Equal(t, starts, []int{0, 4, 8, 9, 17})
	})
	t.Run("counts as many lines as Measure does", func(t *testing.T) {
		for _, each := range []string{"one", "one\ntwo\n", "a\n\nb", ""} {
			count := 0
			for range font.Lines(each, math.Inf(1)) {
				count++
			}
			assert.Equal(t, float64(count)*font.LineHeight(), font.Measure(each).Height, each)
		}
	})
}

func FuzzFont_Lines(f *testing.F) {
	f.Add("one two three four", 50.0)
	f.Add("  one   two\nthree  ", 20.0)
	f.Add("é x ünïcode", 0.0)
	var font text.Font
	f.Fuzz(func(t *testing.T, paragraphs string, width float64) {
		if font.LineHeight() == 0 {
			font = text.BasicFont(textures(t))
		}

		var lines []string
		for start, line := range font.Lines(paragraphs, width) {
			lines = append(lines, strconv.Itoa(start)+":"+line)
		}
		assert.Equal(t, lines, linesOf(font, paragraphs, width))
	})
}

func TestFont_Draw(t *testing.T) {
	font := text.BasicFont(textures(t))

	t.Run("puts the top-left corner of the first line at the origin", func(t *testing.T) {
		sprites := drawn(font, "A")
		assert.Equal(t, box(sprites[0]), geom.Bx(geom.Pt[float32](0, 0), geom.Pt[float32](6, 13)))
	})
	t.Run("draws a sprite for each glyph that covers something, a pen's advance apart", func(t *testing.T) {
		sprites := drawn(font, "A b")
		assert.Length(t, sprites, 2)
		assert.Equal(t, enginetest.Center(sprites[1]).X-enginetest.Center(sprites[0]).X, float32(14))
	})
	t.Run("starts a line one line height below at each newline", func(t *testing.T) {
		sprites := drawn(font, "AB\nA")
		assert.Equal(t, enginetest.Center(sprites[2]), enginetest.Center(sprites[0]).Add(geom.Vec[float32](0, 13)))
		assert.Equal(t, sprites[2].Sprite, sprites[0].Sprite)
	})
	t.Run("places the glyphs through the transform", func(t *testing.T) {
		transform := geom.TranslationMatrix[float64](10, 20).Scale(2, 2)
		var target enginetest.Target
		font.Draw(&target, "AB", geom.TopLeft, transform, draw.Style{})

		assert.Equal(t, enginetest.Center(target.Commands[0]), geom.Pt[float32](16, 33))
		assert.Equal(t, enginetest.Center(target.Commands[1]), geom.Pt[float32](30, 33))
	})
	t.Run("draws every glyph in the style", func(t *testing.T) {
		style := draw.Style{Order: 3, Tint: draw.RGB(240, 130, 60)}
		var target enginetest.Target
		font.Draw(&target, "AB", geom.TopLeft, identity, style)

		for _, sprite := range target.Commands {
			assert.Equal(t, sprite.Style, style)
		}
	})
	t.Run("puts each glyph on a whole unit", func(t *testing.T) {
		font := bake(t, kerned{Face: basicfont.Face7x13}, "AB")

		sprites := drawn(font, "AB")
		assert.Equal(t, font.Measure("AB").Width, float64(13.75))
		assert.Equal(t, box(sprites[1]).Min.X, float32(7))
	})
	t.Run("puts the point of the box the anchor names on the origin", func(t *testing.T) {
		cases := []struct {
			anchor geom.Direction
			corner geom.Point[float32]
		}{
			{geom.TopLeft, geom.Pt[float32](100, 50)},
			{geom.Bottom, geom.Pt[float32](93, 37)},
			{geom.BottomRight, geom.Pt[float32](86, 37)},
			{geom.DirectionNone, geom.Pt[float32](93, 44)},
		}
		for _, c := range cases {
			var target enginetest.Target
			font.Draw(&target, "AB", c.anchor, geom.TranslationMatrix[float64](100, 50), draw.Style{})

			assert.Equal(t, box(target.Commands[0]).Min, c.corner, c.anchor.String()+": ")
		}
	})
	t.Run("moves the transform placed onto a whole unit", func(t *testing.T) {
		var target enginetest.Target
		font.Draw(&target, "AB", geom.TopLeft, geom.TranslationMatrix(100.4, 49.6), draw.Style{})

		assert.Equal(t, box(target.Commands[0]).Min, geom.Pt[float32](100, 50))
	})
	t.Run("places the box through the transform", func(t *testing.T) {
		var target enginetest.Target
		font.Draw(&target, "AB", geom.DirectionNone, geom.TranslationMatrix[float64](100, 50).Scale(2, 2), draw.Style{})

		assert.Equal(t, box(target.Commands[0]).Min, geom.Pt[float32](86, 37))
	})
	t.Run("annotates the text beside the glyphs it drew", func(t *testing.T) {
		var target enginetest.Target
		target.Fill(&draw.Path{}, identity, draw.Style{})
		font.Draw(&target, " A b\n", geom.TopLeft, identity, draw.Style{})

		assert.Equal(t, target.Annotations, []draw.Annotation{{Text: " A b\n", First: 1, Count: 2}})
	})
	t.Run("annotations no text of which it drew no glyph", func(t *testing.T) {
		blank, empty := recorded(font, "  \n "), recorded(font, "")
		assert.Empty(t, blank.Annotations)
		assert.Empty(t, empty.Annotations)
	})
	t.Run("draws nothing with the zero font", func(t *testing.T) {
		target := recorded(text.Font{}, "Score")
		assert.Empty(t, target.Commands)
		assert.Empty(t, target.Annotations)
	})
	t.Run("draws onto the screen", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			return writer{font: text.BasicFont(services.Textures), text: "Hi"}, nil
		})

		g.Step(1)
		assert.Length(t, g.Commands(), 2)
		assert.Equal(t, enginetest.Center(g.Commands()[0]), geom.Pt[float32](3, 6.5))
		assert.Equal(t, g.Annotations(), []draw.Annotation{{Text: "Hi", First: 0, Count: 2}})
	})
	t.Run("allocates nothing", func(t *testing.T) {
		target := enginetest.Target{Commands: make([]draw.Command, 0, 64), Annotations: make([]draw.Annotation, 0, 4)}
		assert.Allocates(t, func() {
			target.Reset()
			font.Draw(&target, "Score 12345\nLives 3", geom.TopLeft, identity, draw.Style{})
			sink = font.Measure("Score 12345\nLives 3")
		}, 0)
	})
	t.Run("allocates nothing onto the screen or a view", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			return counter{t: t, font: text.BasicFont(services.Textures)}, nil
		})

		g.Step(1)
	})
}

func TestFont_DrawAt(t *testing.T) {
	font := text.BasicFont(textures(t))
	style := draw.Style{Order: 2, Tint: draw.RGB(240, 130, 60)}

	var at, through enginetest.Target
	font.DrawAt(&at, "AB\nC", geom.Bottom, geom.Pt(100.4, 50.0), style)
	font.Draw(&through, "AB\nC", geom.Bottom, geom.TranslationMatrix(100.4, 50.0), style)
	assert.Equal(t, at, through)
}

func TestFont_DrawOutlined(t *testing.T) {
	typeface, _ := text.TypefaceFromBytes(goregular.TTF)
	font := typeface.OutlinedFont(16, 2, 1.5, textures(t), text.ASCII)
	style := draw.Style{Order: 2, Tint: draw.NRGBA(240, 130, 60, 51)}

	var target enginetest.Target
	font.DrawOutlined(&target, "A b", geom.Bottom, geom.Pt(100.0, 50.0), style, draw.RGB(1, 2, 3))
	t.Run("draws the outlines of the whole text under its glyphs, around the same centers", func(t *testing.T) {
		assert.Length(t, target.Commands, 4)
		for i, outline := range target.Commands[:2] {
			glyph := target.Commands[2+i]
			assert.Equal(t, enginetest.Center(outline), enginetest.Center(glyph))
			assert.Equal(t, outline.Sprite.Region.Size(), glyph.Sprite.Region.Size().GrowXY(6, 6))
		}
	})
	t.Run("draws the glyphs as DrawAt does", func(t *testing.T) {
		var plain enginetest.Target
		font.DrawAt(&plain, "A b", geom.Bottom, geom.Pt(100.0, 50.0), style)

		assert.Equal(t, target.Commands[2:], plain.Commands)
	})
	t.Run("draws the outlines in their color, faded with the text", func(t *testing.T) {
		assert.Equal(t, target.Commands[0].Style, draw.Style{Order: 2, Tint: draw.NRGBA(1, 2, 3, 51)})
	})
	t.Run("annotates the text once, as a text of the font", func(t *testing.T) {
		assert.Equal(t, target.Annotations, []draw.Annotation{{Text: "A b", First: 0, Count: 4}})
		assert.Equal(t, slices.Collect(font.Texts(target.Annotations, target.Commands)), []string{"A b"})
	})
	t.Run("draws the text alone in a font baked with no outlines", func(t *testing.T) {
		font := text.BasicFont(textures(t))
		var outlined, plain enginetest.Target
		font.DrawOutlined(&outlined, "AB", geom.TopLeft, geom.Pt(0.0, 0.0), style, draw.Color{})
		font.DrawAt(&plain, "AB", geom.TopLeft, geom.Pt(0.0, 0.0), style)

		assert.Equal(t, outlined, plain)
	})
	t.Run("draws nothing of no glyph", func(t *testing.T) {
		var blank enginetest.Target
		font.DrawOutlined(&blank, "  ", geom.TopLeft, geom.Pt(0.0, 0.0), style, draw.Color{})

		assert.Empty(t, blank.Commands)
		assert.Empty(t, blank.Annotations)
	})
}

func TestFont_Texts(t *testing.T) {
	font := text.BasicFont(textures(t))

	t.Run("reads back the text Draw drew, as it was given", func(t *testing.T) {
		for _, line := range append(fixtures, "  a b  ", "a\n  b", "a\n\n", "a€ b") {
			target := recorded(font, line)
			assert.Equal(t, textsOf(font, target), []string{line})
		}
	})
	t.Run("reads back each text drawn, in the order drawn, wherever it is", func(t *testing.T) {
		var target enginetest.Target
		font.Draw(&target, "ab", geom.TopLeft, identity, draw.Style{})
		font.Draw(&target, "cd", geom.TopLeft, geom.TranslationMatrix[float64](300, -40).Rotate(0.7).Scale(3, 2), draw.Style{Order: 1})
		font.Draw(&target, "ef", geom.TopLeft, identity.Scale(0, 1), draw.Style{})

		assert.Equal(t, textsOf(font, target), []string{"ab", "cd", "ef"})
	})
	t.Run("reads back the text drawn through a view", func(t *testing.T) {
		var font text.Font
		g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			font = text.BasicFont(services.Textures)

			return viewer{font: font, text: "Hi there"}, nil
		})

		g.Step(1)
		assert.Equal(t, slices.Collect(font.Texts(g.Annotations(), g.Commands())), []string{"Hi there"})
	})
	t.Run("reads the texts of the font alone", func(t *testing.T) {
		shared := textures(t)
		font, other := text.BasicFont(shared), text.FontFromFace(basicfont.Face7x13, shared, "x")
		var target enginetest.Target
		font.Draw(&target, "ab", geom.TopLeft, identity, draw.Style{})
		other.Draw(&target, "x", geom.TopLeft, identity, draw.Style{})
		target.Draw(draw.SolidSprite(geom.Sz(6, 13)), identity, draw.Style{})
		target.Annotate("box", 1)
		font.Draw(&target, "cd", geom.TopLeft, identity, draw.Style{})
		target.Annotate("all", len(target.Commands))

		assert.Equal(t, textsOf(font, target), []string{"ab", "cd"})
		assert.Equal(t, textsOf(other, target), []string{"x"})
	})
	t.Run("reads no annotation that covers no command among those given", func(t *testing.T) {
		commands := drawn(font, "ab")
		annotations := []draw.Annotation{{Text: "none", First: 0, Count: 0}, {Text: "before", First: -1, Count: 2}, {Text: "past", First: 1, Count: 2}}

		assert.Empty(t, slices.Collect(font.Texts(annotations, commands)))
	})
	t.Run("stops at the text the caller stops at", func(t *testing.T) {
		var target enginetest.Target
		font.Draw(&target, "ab", geom.TopLeft, identity, draw.Style{})
		font.Draw(&target, "cd", geom.TopLeft, identity, draw.Style{})

		for line := range font.Texts(target.Annotations, target.Commands) {
			assert.Equal(t, line, "ab")
			break
		}
	})
	t.Run("reads nothing with the zero font", func(t *testing.T) {
		target := recorded(font, "ab")
		assert.Empty(t, textsOf(text.Font{}, target))
	})
}

func box(command draw.Command) geom.Box[float32] {
	size := command.Transform.Scaling()
	region := command.Sprite.Region.Size()

	return geom.BoxFromCenter(enginetest.Center(command), geom.Sz(size.X*float32(region.Width), size.Y*float32(region.Height)))
}

func bake(t *testing.T, face font.Face, runes string) text.Font {
	return text.FontFromFace(face, textures(t), runes)
}

type writer struct {
	font text.Font
	text string
}

func (w writer) Tick(*engine.Context) {
}

func (w writer) Draw(screen *engine.Screen, _ float64) {
	w.font.Draw(screen, w.text, geom.TopLeft, identity, draw.Style{})
}

// linesOf returns the lines of the text, each with the index of its first byte, as Lines breaks
// them, by the reference of a line measured whole from its start at every space.
func linesOf(font text.Font, paragraphs string, width float64) []string {
	var lines []string
	for start := 0; start < len(paragraphs); {
		paragraph := paragraphs[start:]
		end := strings.IndexByte(paragraph, '\n')
		if end < 0 {
			end = len(paragraph)
		}
		cut := 0
		for i := 0; i <= end; i++ {
			if i < end && (paragraph[i] != ' ' || i > 0 && paragraph[i-1] == ' ') {
				continue
			}
			if cut > 0 && font.Measure(paragraph[:i]).Width > width {
				break
			}
			cut = i
		}
		lines = append(lines, strconv.Itoa(start)+":"+paragraph[:cut])
		next := cut + len(paragraph[cut:end]) - len(strings.TrimLeft(paragraph[cut:end], " "))
		if next == end {
			next = end + 1
		}
		start += next
	}

	return lines
}

func textures(t *testing.T) *engine.Textures {
	var textures *engine.Textures
	enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		textures = services.Textures

		return writer{}, nil
	})

	return textures
}

// textsOf returns the texts the font drew onto the target.
func textsOf(font text.Font, target enginetest.Target) []string {
	return slices.Collect(font.Texts(target.Annotations, target.Commands))
}

// drawn returns the commands the font records of the line.
func drawn(font text.Font, line string) []draw.Command {
	target := recorded(font, line)

	return target.Commands
}

// recorded returns what the font records of the line, its commands and its annotations.
func recorded(font text.Font, line string) enginetest.Target {
	var target enginetest.Target
	font.Draw(&target, line, geom.TopLeft, identity, draw.Style{})

	return target
}

type counter struct {
	t    *testing.T
	font text.Font
}

func (c counter) Tick(*engine.Context) {
}

func (c counter) Draw(screen *engine.Screen, _ float64) {
	var world engine.View
	world.Look(screen, draw.Camera{})
	assert.Allocates(c.t, func() {
		c.font.Draw(screen, "Hi", geom.TopLeft, identity, draw.Style{})
	}, 0, "screen: ")
	assert.Allocates(c.t, func() {
		c.font.Draw(&world, "Hi", geom.TopLeft, identity, draw.Style{})
	}, 0, "view: ")
}

type viewer struct {
	font text.Font
	text string
}

func (v viewer) Tick(*engine.Context) {
}

func (v viewer) Draw(screen *engine.Screen, _ float64) {
	camera := draw.Camera{Center: geom.Pt(100.0, 50.0), Zoom: 2, Angle: 0.3}
	var world engine.View
	world.Look(screen, camera)
	v.font.Draw(&world, v.text, geom.TopLeft, geom.TranslationMatrix[float64](80, 40), draw.Style{})
}

type kerned struct {
	font.Face
}

func (k kerned) Kern(previous, next rune) fixed.Int26_6 {
	switch {
	case previous == 'A' && next == 'V':
		return -fixed.I(2)
	case previous == 'A' && next == 'B':
		return fixed.I(-1) / 4
	default:
		return 0
	}
}

var (
	identity = geom.IdentityMatrix[float64]()

	sink geom.Size[float64]

	fixtures = []string{"A", "Score 12345", "ab\nabcd\na", "Lives 3\n", "x\n\ny"}
)
