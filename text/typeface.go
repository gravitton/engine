package text

import (
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/errors"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

// Typeface is a TrueType or OpenType font of every size, parsed once, which bakes a Font at each
// size and scale a game asks for. Its zero value bakes fonts that draw and measure nothing.
type Typeface struct {
	font *opentype.Font
}

// TypefaceFromBytes returns the typeface of the TrueType or OpenType data, and an error matching
// ErrInvalidTypeface, with the error of parsing it as its cause, for data that is neither.
func TypefaceFromBytes(data []byte) (Typeface, error) {
	parsed, err := opentype.Parse(data)
	if err != nil {
		return Typeface{}, errors.Wrap(ErrInvalidTypeface).WithField("reason", "not a TrueType or OpenType font").WithCause(err)
	}

	return Typeface{font: parsed}, nil
}

// LoadTypeface is a decoder of a typeface as Assets.Load takes it: it returns the typeface of the
// data of the file as TypefaceFromBytes does.
func LoadTypeface(_ *engine.Assets, _ string, data []byte) (Typeface, error) {
	return TypefaceFromBytes(data)
}

// Font returns the typeface at the size in points, sized in the pixels of a display of the scale
// and baked with the runes as FontFromScaledFace bakes a face, keeping the typeface and the size.
// A scale that is not positive bakes a texel a point; a size that is not positive and finite, and
// the zero typeface, give the zero font.
func (t Typeface) Font(size, scale float64, runes string, textures *engine.Textures) Font {
	if t.font == nil || size <= 0 || math.IsNaN(size) || math.IsInf(size, 1) {
		return Font{}
	}
	if scale <= 0 || math.IsNaN(scale) {
		scale = 1
	}

	face, _ := opentype.NewFace(t.font, &opentype.FaceOptions{Size: size, DPI: 72 * scale, Hinting: font.HintingFull})
	baked := FontFromScaledFace(face, scale, textures, runes)
	baked.typeface, baked.size = t, size

	return baked
}
