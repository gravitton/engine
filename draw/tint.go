package draw

import "image/color"

// Tint is the color the texels of a sprite are multiplied by. Its zero value is opaque white,
// which leaves them unchanged.
type Tint struct {
	inverse [4]uint8
}

// TintNRGBA returns the tint of a color.
func TintNRGBA(r, g, b, a uint8) Tint {
	return Tint{[4]uint8{255 - r, 255 - g, 255 - b, 255 - a}}
}

// NRGBA returns the color of the tint.
func (t Tint) NRGBA() color.NRGBA {
	return color.NRGBA{R: 255 - t.inverse[0], G: 255 - t.inverse[1], B: 255 - t.inverse[2], A: 255 - t.inverse[3]}
}
