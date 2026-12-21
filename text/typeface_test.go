package text_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/text"
	"github.com/gravitton/errors"
	"github.com/gravitton/errors/errorstest"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

func TestTypefaceFromBytes(t *testing.T) {
	t.Run("parses a TrueType font", func(t *testing.T) {
		typeface, err := text.TypefaceFromBytes(goregular.TTF)

		assert.NoError(t, err)
		assert.NotZero(t, typeface.Font(12, 1, "A", textures(t)).LineHeight())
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
		assert.Equal(t, typeface.Font(12, 1, "A", textures(t)).Size(), 12.0)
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
		baked, reference := typeface.Font(20, 1, text.ASCII, shared), text.FontFromFace(face, shared, text.ASCII)

		assert.Equal(t, baked.LineHeight(), reference.LineHeight())
		assert.Equal(t, baked.Measure("Hello"), reference.Measure("Hello"))
	})
	t.Run("bakes at the pixels of the scale, measuring in points", func(t *testing.T) {
		face, _ := opentype.NewFace(parsed, &opentype.FaceOptions{Size: 20, DPI: 144, Hinting: font.HintingFull})
		baked, reference := typeface.Font(20, 2, text.ASCII, shared), text.FontFromScaledFace(face, 2, shared, text.ASCII)

		assert.Equal(t, baked.LineHeight(), reference.LineHeight())
	})
	t.Run("bakes a texel a point for a scale that is not positive", func(t *testing.T) {
		for _, scale := range []float64{0, -2, math.NaN()} {
			assert.Equal(t, typeface.Font(20, scale, "A", shared).LineHeight(), typeface.Font(20, 1, "A", shared).LineHeight())
		}
	})
	t.Run("keeps the typeface and the size", func(t *testing.T) {
		baked := typeface.Font(16, 1, "A", shared)

		assert.Equal(t, baked.Typeface(), typeface)
		assert.Equal(t, baked.Size(), 16.0)
	})
	t.Run("bakes a font that draws nothing of the zero typeface", func(t *testing.T) {
		assert.Equal(t, text.Typeface{}.Font(16, 1, "A", shared), text.Font{})
	})
	t.Run("bakes a font that draws nothing at a size not positive and finite", func(t *testing.T) {
		for _, size := range []float64{0, -12, math.NaN(), math.Inf(1)} {
			assert.Equal(t, typeface.Font(size, 1, "A", shared), text.Font{})
		}
	})
}

func ExampleTypeface_Font() {
	typeface, _ := text.TypefaceFromBytes(goregular.TTF)
	engine.New(engine.Config{}, func(services engine.Services) (engine.Scene, error) {
		font := typeface.Font(20, 1, text.ASCII, services.Textures)
		fmt.Println(font.Size(), font.Measure("Hi").Height > 0)

		return nil, nil
	}, driver.Features{})
	// Output: 20 true
}
