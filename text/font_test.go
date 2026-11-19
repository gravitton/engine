package text_test

import (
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

var identity = geom.IdentityMatrix[float32]()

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
		assert.Equal(t, font.Measure("ab").Width, float32(7))
	})
	t.Run("bakes no rune the face lacks", func(t *testing.T) {
		font := bake(t, basicfont.Face7x13, "a€")

		assert.Empty(t, drawn(font, "€"))
		assert.Equal(t, font.Measure("€").Width, float32(0))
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
		assert.Equal(t, font.Measure("  ").Width, float32(14))
	})
	t.Run("creates no texture for glyphs that cover nothing", func(t *testing.T) {
		font := bake(t, basicfont.Face7x13, "")

		assert.Equal(t, font.Measure("a"), geom.Sz[float32](0, 13))
	})
	t.Run("bakes the kerning of the pairs the face kerns", func(t *testing.T) {
		font := bake(t, kerned{Face: basicfont.Face7x13}, "AVB")

		assert.Equal(t, font.Measure("AV").Width, float32(12))
		assert.Equal(t, font.Measure("VA").Width, float32(14))
		sprites := drawn(font, "AV")
		assert.Equal(t, enginetest.Center(sprites[1]).X-enginetest.Center(sprites[0]).X, float32(5))
	})
}

func TestBasicFont(t *testing.T) {
	font := text.BasicFont(textures(t))

	t.Run("bakes the printable ASCII runes", func(t *testing.T) {
		assert.Equal(t, font.Measure(" ~").Width, float32(14))
		assert.Empty(t, drawn(font, "\té"))
	})
	t.Run("bakes glyphs six texels wide and thirteen tall", func(t *testing.T) {
		assert.Equal(t, drawn(font, "A")[0].Sprite.Region.Size(), geom.Sz(6, 13))
	})
}

func TestFont_LineHeight(t *testing.T) {
	t.Run("is the distance between two baselines", func(t *testing.T) {
		assert.Equal(t, text.BasicFont(textures(t)).LineHeight(), float32(13))
	})
	t.Run("is zero for the zero font", func(t *testing.T) {
		assert.Equal(t, text.Font{}.LineHeight(), float32(0))
	})
}

func TestFont_Measure(t *testing.T) {
	font := text.BasicFont(textures(t))

	t.Run("is zero for no text", func(t *testing.T) {
		assert.Equal(t, font.Measure(""), geom.Size[float32]{})
	})
	t.Run("is the advance of one line", func(t *testing.T) {
		assert.Equal(t, font.Measure("Score"), geom.Sz[float32](35, 13))
	})
	t.Run("is the widest of several lines", func(t *testing.T) {
		assert.Equal(t, font.Measure("ab\nabcd\na"), geom.Sz[float32](28, 39))
	})
	t.Run("starts no line at a trailing newline", func(t *testing.T) {
		assert.Equal(t, font.Measure("a\n"), geom.Sz[float32](7, 13))
	})
	t.Run("counts an empty line", func(t *testing.T) {
		assert.Equal(t, font.Measure("a\n\nb"), geom.Sz[float32](7, 39))
	})
	t.Run("is zero for the zero font", func(t *testing.T) {
		assert.Equal(t, text.Font{}.Measure("Score\nLives"), geom.Size[float32]{})
	})
	t.Run("holds every glyph Draw places", func(t *testing.T) {
		for _, line := range fixtures {
			measured := geom.BoxFromSize(font.Measure(line))
			for _, sprite := range drawn(font, line) {
				assert.True(t, measured.ContainsBox(box(sprite)))
			}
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
		transform := geom.TranslationMatrix[float32](10, 20).Scale(2, 2)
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
		assert.Equal(t, font.Measure("AB").Width, float32(13.75))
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
		allocations := testing.AllocsPerRun(100, func() {
			target = target[:0]
			font.Draw(&target, "Score 12345\nLives 3", identity, draw.Style{})
			sink = font.Measure("Score 12345\nLives 3")
		})
		assert.Equal(t, allocations, 0.0)
	})
	t.Run("allocates nothing onto the screen or a view", func(t *testing.T) {
		var allocations [2]float64
		g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			return counter{font: text.BasicFont(services.Textures), allocations: &allocations}, nil
		})

		g.Step(1)
		assert.Equal(t, allocations, [2]float64{0, 0})
	})
}

var sink geom.Size[float32]

var fixtures = []string{"A", "Score 12345", "ab\nabcd\na", "Lives 3\n", "x\n\ny"}

type sprites []draw.Command

func (s *sprites) Sprite(sprite draw.Sprite, transform geom.Matrix[float32], style draw.Style) {
	*s = append(*s, draw.Command{Sprite: sprite, Transform: transform, Style: style})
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

type writer struct {
	font text.Font
	text string
}

func (w writer) Tick(*engine.Context) {
}

func (w writer) Draw(screen *engine.Screen, _ float64) {
	w.font.Draw(screen, w.text, identity, draw.Style{})
}

type counter struct {
	font        text.Font
	allocations *[2]float64
}

func (c counter) Tick(*engine.Context) {
}

func (c counter) Draw(screen *engine.Screen, _ float64) {
	world := screen.View(draw.Camera{})
	c.allocations[0] = testing.AllocsPerRun(100, func() {
		c.font.Draw(screen, "Hi", identity, draw.Style{})
	})
	c.allocations[1] = testing.AllocsPerRun(100, func() {
		c.font.Draw(world, "Hi", identity, draw.Style{})
	})
}

func bake(t *testing.T, face font.Face, runes string) text.Font {
	return text.FontFromFace(face, textures(t), runes)
}

func textures(t *testing.T) *engine.Textures {
	var textures *engine.Textures
	enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		textures = services.Textures

		return writer{}, nil
	})

	return textures
}

func drawn(font text.Font, line string) sprites {
	var target sprites
	font.Draw(&target, line, identity, draw.Style{})

	return target
}

func box(command draw.Command) geom.Box[float32] {
	size := command.Transform.Scaling()
	region := command.Sprite.Region.Size()

	return geom.BoxFromSize(geom.Sz(size.X*float32(region.Width), size.Y*float32(region.Height))).MoveTo(enginetest.Center(command))
}
