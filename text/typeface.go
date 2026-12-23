package text

import (
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/errors"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

// DisplayScale is the scale of a font that follows the display it is drawn on: baked at the density
// of the display once it is known, before the first frame is drawn, and again whenever it changes,
// as sharp as the pixels of each. It measures the same on every display, as one baked at a scale of
// two, so a tick may lay a text out by it.
const DisplayScale = 0

// displayMeasure is the scale a font of DisplayScale is measured at.
const displayMeasure = 2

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

// LoadTypeface returns the typeface of the data of the file as TypefaceFromBytes does, in the form
// of a decoder Assets.Load takes.
func LoadTypeface(_ *engine.Assets, _ string, data []byte) (Typeface, error) {
	return TypefaceFromBytes(data)
}

// Font returns the typeface at the size in points, sized in the pixels of a display of the scale
// and baked with the runes as FontFromScaledFace bakes a face, keeping the typeface and the size.
// DisplayScale bakes at the density of the display, and a negative scale a texel a point; a size
// that is not positive and finite, and the zero typeface, give the zero font.
func (t Typeface) Font(size, scale float64, textures *engine.Textures, runes string) Font {
	return t.bake(size, scale, 0, textures, runes)
}

// OutlinedFont returns the font Font does, baked with an outline around every glyph too, as wide as
// the points given on every side, for DrawOutlined. A width that is not positive
// and finite bakes none.
func (t Typeface) OutlinedFont(size, scale, width float64, textures *engine.Textures, runes string) Font {
	return t.bake(size, scale, width, textures, runes)
}

// bake returns the typeface baked as Font and OutlinedFont do, with outlines of the width.
func (t Typeface) bake(size, scale, outline float64, textures *engine.Textures, runes string) Font {
	if t.font == nil || size <= 0 || math.IsNaN(size) || math.IsInf(size, 1) {
		return Font{}
	}
	if scale < 0 || math.IsNaN(scale) {
		scale = 1
	}

	baked := t.sized(size, scale, outline, textures, runes)
	baked.typeface, baked.size = t, size

	return baked
}

// sized returns the font of the typeface at the size, baked at the scale, or for DisplayScale at
// the one of the display each time it is known.
func (t Typeface) sized(size, scale, outline float64, textures *engine.Textures, runes string) Font {
	if scale != DisplayScale {
		return fontFromFace(t.face(size, scale), scale, outline, textures, runes)
	}

	f := measured(t.face(size, displayMeasure), displayMeasure, runes)
	textures.Bake(func(scale float64) {
		f.sheet.bake(t.face(size, scale), scale, outline, textures, runes)
	})

	return f
}

// face returns the face of the typeface at the size in points, in the pixels of the scale.
func (t Typeface) face(size, scale float64) font.Face {
	face, _ := opentype.NewFace(t.font, &opentype.FaceOptions{Size: size, DPI: 72 * scale, Hinting: font.HintingFull})

	return face
}
