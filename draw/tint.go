package draw

import "image/color"

// Tint is the color the texels of a sprite are multiplied by. Its zero value is opaque white,
// which leaves them unchanged.
type Tint struct {
	inverse [4]uint8
}

// NRGBA returns the tint of the color of the red, green, blue and alpha given.
func NRGBA(r, g, b, a uint8) Tint {
	return Tint{[4]uint8{255 - r, 255 - g, 255 - b, 255 - a}}
}

// RGB returns the tint of the opaque color of the red, green and blue given.
func RGB(r, g, b uint8) Tint {
	return NRGBA(r, g, b, 255)
}

// TintFrom returns the tint of the color.
func TintFrom(tint color.NRGBA) Tint {
	return NRGBA(tint.R, tint.G, tint.B, tint.A)
}

// NRGBA returns the color of the tint.
func (t Tint) NRGBA() color.NRGBA {
	return color.NRGBA{R: 255 - t.inverse[0], G: 255 - t.inverse[1], B: 255 - t.inverse[2], A: 255 - t.inverse[3]}
}
