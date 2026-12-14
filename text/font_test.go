package text_test

import (
	"math"
	"slices"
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
		var target sprites
		font.Draw(&target, "AB", transform, draw.Style{})

		assert.Equal(t, enginetest.Center(target[0]), geom.Pt[float32](16, 33))
		assert.Equal(t, enginetest.Center(target[1]), geom.Pt[float32](30, 33))
	})
	t.Run("draws every glyph in the style", func(t *testing.T) {
		style := draw.Style{Order: 3, Tint: draw.RGB(240, 130, 60)}
		var target sprites
		font.Draw(&target, "AB", identity, style)

		for _, sprite := range target {
			assert.Equal(t, sprite.Style, style)
		}
	})
	t.Run("puts each glyph on a whole unit", func(t *testing.T) {
		font := bake(t, kerned{Face: basicfont.Face7x13}, "AB")

		sprites := drawn(font, "AB")
		assert.Equal(t, font.Measure("AB").Width, float64(13.75))
		assert.Equal(t, box(sprites[1]).Min.X, float32(7))
	})
	t.Run("draws nothing with the zero font", func(t *testing.T) {
		assert.Empty(t, drawn(text.Font{}, "Score"))
	})
	t.Run("draws onto the screen", func(t *testing.T) {
		g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			return writer{font: text.BasicFont(services.Textures), text: "Hi"}, nil
		})

		g.Step(1)
		assert.Length(t, g.Commands(), 2)
		assert.Equal(t, enginetest.Center(g.Commands()[0]), geom.Pt[float32](3, 6.5))
	})
	t.Run("allocates nothing", func(t *testing.T) {
		target := make(sprites, 0, 64)
		assert.Allocates(t, func() {
			target = target[:0]
			font.Draw(&target, "Score 12345\nLives 3", identity, draw.Style{})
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

func TestFont_Texts(t *testing.T) {
	font := text.BasicFont(textures(t))

	t.Run("reads back the text Draw drew, but for the spaces and newlines that lead or end it", func(t *testing.T) {
		for _, line := range append(fixtures, "  a b  ", "a\n  b", "a\n\n") {
			assert.Equal(t, slices.Collect(font.Texts(drawn(font, line))), []string{strings.TrimSpace(line)})
		}
	})
	t.Run("reads back a kerned text", func(t *testing.T) {
		font := bake(t, kerned{Face: basicfont.Face7x13}, "AVB ")

		assert.Equal(t, slices.Collect(font.Texts(drawn(font, "AVA B\nVAB"))), []string{"AVA B\nVAB"})
	})
	t.Run("reads back the text through any transform", func(t *testing.T) {
		transform := geom.TranslationMatrix[float64](300, -40).Rotate(0.7).Scale(3, 2)
		var target sprites
		font.Draw(&target, "Score 12\nLives 3", transform, draw.Style{})

		assert.Equal(t, slices.Collect(font.Texts(target)), []string{"Score 12\nLives 3"})
	})
	t.Run("reads back the text drawn through a view", func(t *testing.T) {
		var font text.Font
		g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			font = text.BasicFont(services.Textures)

			return viewer{font: font, text: "Hi there"}, nil
		})

		g.Step(1)
		assert.Equal(t, slices.Collect(font.Texts(g.Commands())), []string{"Hi there"})
	})
	t.Run("reads each text drawn elsewhere, in another style or on another layer", func(t *testing.T) {
		var target sprites
		font.Draw(&target, "ab", identity, draw.Style{})
		font.Draw(&target, "cd", identity, draw.Style{})
		font.Draw(&target, "ef", geom.TranslationMatrix[float64](14, 0), draw.Style{Order: 1})
		font.Draw(&target, "gh", geom.TranslationMatrix[float64](0, 6), draw.Style{})
		font.Draw(&target, "ij", geom.TranslationMatrix[float64](0, 26), draw.Style{})
		target[len(target)-1].Layer = 1

		assert.Equal(t, slices.Collect(font.Texts(target)), []string{"ab", "cd", "ef", "gh", "i", "j"})
	})
	t.Run("reads a text drawn where the one before it ends as one", func(t *testing.T) {
		var target sprites
		font.Draw(&target, "ab", identity, draw.Style{})
		font.Draw(&target, "cd", geom.TranslationMatrix[float64](21, 0), draw.Style{})
		font.Draw(&target, "ef", geom.TranslationMatrix[float64](0, 13), draw.Style{})

		assert.Equal(t, slices.Collect(font.Texts(target)), []string{"ab cd\nef"})
	})
	t.Run("starts a text at a line that starts left of its first glyph", func(t *testing.T) {
		assert.Equal(t, slices.Collect(font.Texts(drawn(font, " a\nb"))), []string{"a", "b"})
	})
	t.Run("skips the sprites of no glyph of the font", func(t *testing.T) {
		shared := textures(t)
		font, other := text.BasicFont(shared), text.FontFromFace(basicfont.Face7x13, shared, "x")
		target := drawn(font, "ab")
		target = append(target[:1], append(drawn(other, "x"), target[1])...)
		target = append(target, draw.Command{Sprite: draw.SolidSprite(geom.Sz(6, 13))})

		assert.Equal(t, slices.Collect(font.Texts(target)), []string{"ab"})
		assert.Equal(t, slices.Collect(other.Texts(target)), []string{"x"})
	})
	t.Run("reads no rune the font was not baked with", func(t *testing.T) {
		font := bake(t, basicfont.Face7x13, "ab ")

		assert.Equal(t, slices.Collect(font.Texts(drawn(font, "a€ b"))), []string{"a b"})
	})
	t.Run("reads no spaces without a baked space", func(t *testing.T) {
		font := bake(t, basicfont.Face7x13, "ab")
		var target sprites
		font.Draw(&target, "a", identity, draw.Style{})
		font.Draw(&target, "b", geom.TranslationMatrix[float64](14, 0), draw.Style{})

		assert.Equal(t, slices.Collect(font.Texts(target)), []string{"a", "b"})
	})
	t.Run("reads each glyph drawn through a singular transform as a text", func(t *testing.T) {
		var target sprites
		font.Draw(&target, "ab", identity.Scale(0, 1), draw.Style{})

		assert.Equal(t, slices.Collect(font.Texts(target)), []string{"a", "b"})
	})
	t.Run("reads a glyph drawn nowhere finite as a text", func(t *testing.T) {
		for _, x := range []float64{float64(math.NaN()), float64(math.Inf(1))} {
			var target sprites
			font.Draw(&target, "a", identity, draw.Style{})
			font.Draw(&target, "b", identity.Translate(x, 0), draw.Style{})

			assert.Equal(t, slices.Collect(font.Texts(target)), []string{"a", "b"})
		}
	})
	t.Run("stops at the text the caller stops at", func(t *testing.T) {
		var target sprites
		font.Draw(&target, "ab", identity, draw.Style{})
		font.Draw(&target, "cd", identity, draw.Style{Order: 1})

		for line := range font.Texts(target) {
			assert.Equal(t, line, "ab")
			break
		}
	})
	t.Run("reads nothing from no glyph and with the zero font", func(t *testing.T) {
		assert.Empty(t, slices.Collect(font.Texts(nil)))
		assert.Empty(t, slices.Collect(text.Font{}.Texts(drawn(font, "ab"))))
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
	w.font.Draw(screen, w.text, identity, draw.Style{})
}

func textures(t *testing.T) *engine.Textures {
	var textures *engine.Textures
	enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		textures = services.Textures

		return writer{}, nil
	})

	return textures
}

type sprites []draw.Command

func (s *sprites) Draw(sprite draw.Sprite, transform geom.Matrix[float64], style draw.Style) {
	*s = append(*s, draw.Command{Sprite: sprite, Transform: transform.Cast[float32](), Style: style})
}

func (s *sprites) Fill(path *draw.Path, transform geom.Matrix[float64], style draw.Style) {
	*s = append(*s, draw.Command{Kind: draw.KindFill, Transform: transform.Cast[float32](), Style: style})
}

func (s *sprites) Stroke(path *draw.Path, stroke draw.Stroke, transform geom.Matrix[float64], style draw.Style) {
	*s = append(*s, draw.Command{Kind: draw.KindStroke, Transform: transform.Cast[float32](), Style: style})
}

func drawn(font text.Font, line string) sprites {
	var target sprites
	font.Draw(&target, line, identity, draw.Style{})

	return target
}

type counter struct {
	t    *testing.T
	font text.Font
}

func (c counter) Tick(*engine.Context) {
}

func (c counter) Draw(screen *engine.Screen, _ float64) {
	world := screen.View(draw.Camera{})
	assert.Allocates(c.t, func() {
		c.font.Draw(screen, "Hi", identity, draw.Style{})
	}, 0, "screen: ")
	assert.Allocates(c.t, func() {
		c.font.Draw(world, "Hi", identity, draw.Style{})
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
	v.font.Draw(screen.View(camera), v.text, geom.TranslationMatrix[float64](80, 40), draw.Style{})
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
