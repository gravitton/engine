package draw

import "image/color"

const (
	// stringSize is the length of what String prints: a hash and two digits a channel.
	stringSize = 9
	// hexDigits are the hexadecimal digits String prints, in lower case.
	hexDigits = "0123456789abcdef"
)

// Color is a color in straight alpha: what a screen is cleared to, and the tint the texels of a
// sprite are multiplied by. Its zero value is opaque white, which as a tint leaves them unchanged.
type Color struct {
	inverse [4]uint8
}

// NRGBA returns the color of the red, green, blue and alpha given.
func NRGBA(r, g, b, a uint8) Color {
	return Color{[4]uint8{255 - r, 255 - g, 255 - b, 255 - a}}
}

// RGB returns the opaque color of the red, green and blue given.
func RGB(r, g, b uint8) Color {
	return NRGBA(r, g, b, 255)
}

// ColorFrom returns the color of the standard library's.
func ColorFrom(c color.NRGBA) Color {
	return NRGBA(c.R, c.G, c.B, c.A)
}

// NRGBA returns the color as the standard library's.
func (c Color) NRGBA() color.NRGBA {
	return color.NRGBA{R: 255 - c.inverse[0], G: 255 - c.inverse[1], B: 255 - c.inverse[2], A: 255 - c.inverse[3]}
}

// RGBA implements color.Color with the color premultiplied by its alpha.
func (c Color) RGBA() (r, g, b, a uint32) {
	return c.NRGBA().RGBA()
}

// String returns the color as its red, green, blue and alpha in hexadecimal, such as "#e65a3c80".
func (c Color) String() string {
	buf := make([]byte, 0, stringSize)
	buf = c.appendString(buf)

	return string(buf)
}

// appendString appends the color as String prints it to dst and returns the extended slice.
func (c Color) appendString(dst []byte) []byte {
	n := c.NRGBA()
	dst = append(dst, '#')
	for _, channel := range [...]uint8{n.R, n.G, n.B, n.A} {
		dst = append(dst, hexDigits[channel>>4], hexDigits[channel&0xf])
	}

	return dst
}
