package text_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/enginetest"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/errors"
	"github.com/gravitton/errors/errorstest"
	geom "github.com/gravitton/geometry"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

func TestTypefaceFromBytes(t *testing.T) {
	t.Run("parses a TrueType font", func(t *testing.T) {
		typeface, err := text.TypefaceFromBytes(goregular.TTF)

		assert.NoError(t, err)
		assert.NotZero(t, typeface.Font(12, 1, textures(t), "A").LineHeight())
	})
	t.Run("fails with ErrInvalidTypeface for data that is no font, its cause attached", func(t *testing.T) {
		_, err := text.TypefaceFromBytes([]byte("not a font"))

		assert.ErrorIs(t, err, text.ErrInvalidTypeface)
		assert.Equal(t, err.Error(), "text: invalid typeface")
		errorstest.AssertFields(t, err, map[string]any{"reason": "not a TrueType or OpenType font"})
		var failed *errors.Error
		assert.ErrorAs(t, err, &failed)
		assert.Length(t, failed.Unwrap(), 2, "the sentinel and the cause: ")
	})
}

func TestLoadTypeface(t *testing.T) {
	t.Run("loads the typeface of the data", func(t *testing.T) {
		typeface, err := text.LoadTypeface(nil, "go.ttf", goregular.TTF)

		assert.NoError(t, err)
		assert.Equal(t, typeface.Font(12, 1, textures(t), "A").Size(), 12.0)
	})
	t.Run("fails with ErrInvalidTypeface for data that is no font", func(t *testing.T) {
		_, err := text.LoadTypeface(nil, "go.ttf", []byte("not a font"))

		assert.ErrorIs(t, err, text.ErrInvalidTypeface)
	})
}

func TestTypeface_Font(t *testing.T) {
	typeface, _ := text.TypefaceFromBytes(goregular.TTF)
	parsed, _ := opentype.Parse(goregular.TTF)
	shared := textures(t)

	t.Run("bakes the face of the size, as FontFromFace bakes it", func(t *testing.T) {
		face, _ := opentype.NewFace(parsed, &opentype.FaceOptions{Size: 20, DPI: 72, Hinting: font.HintingFull})
		baked, reference := typeface.Font(20, 1, shared, text.ASCII), text.FontFromFace(face, shared, text.ASCII)

		assert.Equal(t, baked.LineHeight(), reference.LineHeight())
		assert.Equal(t, baked.Measure("Hello"), reference.Measure("Hello"))
	})
	t.Run("bakes at the pixels of the scale, measuring in points", func(t *testing.T) {
		face, _ := opentype.NewFace(parsed, &opentype.FaceOptions{Size: 20, DPI: 144, Hinting: font.HintingFull})
		baked, reference := typeface.Font(20, 2, shared, text.ASCII), text.FontFromScaledFace(face, 2, shared, text.ASCII)

		assert.Equal(t, baked.LineHeight(), reference.LineHeight())
	})
	t.Run("bakes a texel a point for a scale that is not positive", func(t *testing.T) {
		for _, scale := range []float64{-2, math.NaN()} {
			assert.Equal(t, typeface.Font(20, scale, shared, "A").LineHeight(), typeface.Font(20, 1, shared, "A").LineHeight())
		}
	})
	t.Run("bakes at the density of the display, measuring the same on each", func(t *testing.T) {
		var baked text.Font
		g := enginetest.Start(t, engine.Config{}, func(services engine.Services) (engine.Scene, error) {
			baked = typeface.Font(21, text.DisplayScale, services.Textures, text.ASCII)

			return writer{}, nil
		})
		reference := typeface.Font(21, 2, shared, text.ASCII)

		for _, scale := range []float64{1, 1.5, 2} {
			g.Input.Scale = scale
			g.Step(1)

			assert.Equal(t, baked.LineHeight(), reference.LineHeight())
			assert.Equal(t, baked.Measure("Hello, text"), reference.Measure("Hello, text"))
			glyphs, exact := drawn(baked, "Hello"), drawn(typeface.Font(21, scale, shared, text.ASCII), "Hello")
			assert.Length(t, glyphs, 5)
			for i, glyph := range glyphs {
				assert.Equal(t, glyph.Sprite.Region.Size(), exact[i].Sprite.Region.Size())
				left := float64(glyph.Transform.C)*scale - float64(glyph.Sprite.Region.Width())/2
				assert.EqualDelta(t, left, math.Round(left), 1e-4)
			}
		}
	})
	t.Run("keeps the typeface and the size", func(t *testing.T) {
		baked := typeface.Font(16, 1, shared, "A")

		assert.Equal(t, baked.Typeface(), typeface)
		assert.Equal(t, baked.Size(), 16.0)
	})
	t.Run("bakes a font that draws nothing of the zero typeface", func(t *testing.T) {
		assert.Equal(t, text.Typeface{}.Font(16, 1, shared, "A"), text.Font{})
	})
	t.Run("bakes a font that draws nothing at a size not positive and finite", func(t *testing.T) {
		for _, size := range []float64{0, -12, math.NaN(), math.Inf(1)} {
			assert.Equal(t, typeface.Font(size, 1, shared, "A"), text.Font{})
		}
	})
}

func TestTypeface_OutlinedFont(t *testing.T) {
	typeface, _ := text.TypefaceFromBytes(goregular.TTF)

	t.Run("measures as the font without outlines", func(t *testing.T) {
		shared := textures(t)
		outlined, plain := typeface.OutlinedFont(20, 2, 2, shared, text.ASCII), typeface.Font(20, 2, shared, text.ASCII)

		assert.Equal(t, outlined.Measure("Hello"), plain.Measure("Hello"))
		assert.Equal(t, outlined.Size(), 20.0)
	})
	t.Run("bakes no outlines of a width that is not positive and finite", func(t *testing.T) {
		for _, width := range []float64{0, -1, math.NaN(), math.Inf(1)} {
			var target enginetest.Target
			font := typeface.OutlinedFont(20, 1, width, textures(t), "A")
			font.DrawOutlined(&target, "A", geom.TopLeft, geom.Pt(0.0, 0.0), draw.Style{}, draw.Color{})

			assert.Length(t, target.Commands, 1)
		}
	})
	t.Run("covers every pixel within the width of the glyph, and none past it", func(t *testing.T) {
		const side, width = 40, 3
		g := enginetest.Start(t, engine.Config{Size: geom.SzU(side)}, func(services engine.Services) (engine.Scene, error) {
			return outlining{font: typeface.OutlinedFont(20, 1, width, services.Textures, "I")}, nil
		})
		picture := g.Capture()

		glyph := func(x, y int) bool {
			return picture.RGBAAt(x, y).R > 200
		}
		for y := range side {
			for x := range side {
				nearest := math.Inf(1)
				for v := range side {
					for u := range side {
						if glyph(u, v) {
							nearest = min(nearest, math.Hypot(float64(u-x), float64(v-y)))
						}
					}
				}
				if nearest > 0 && nearest <= width-0.5 {
					assert.Greater(t, picture.RGBAAt(x, y).B, uint8(200), fmt.Sprintf("%d,%d: ", x, y))
				}
				if nearest > width+1.5 {
					assert.Zero(t, picture.RGBAAt(x, y).B, fmt.Sprintf("%d,%d: ", x, y))
				}
			}
		}
	})
}

func ExampleTypeface_Font() {
	typeface, _ := text.TypefaceFromBytes(goregular.TTF)
	engine.New(engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		font := typeface.Font(20, 1, services.Textures, text.ASCII)
		fmt.Println(font.Size(), font.Measure("Hi").Height > 0)

		return nil, nil
	}, driver.Features{})
	// Output: 20 true
}

// outlining is a scene that draws an I in white over a blue outline, in the middle of a black
// screen.
type outlining struct {
	font text.Font
}

func (o outlining) Tick(*engine.Context) {
}

func (o outlining) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(draw.RGB(0, 0, 0))
	o.font.DrawOutlined(screen, "I", geom.DirectionNone, screen.Bounds().Center(), draw.Style{}, draw.RGB(0, 0, 255))
}
