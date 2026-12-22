package draw

import (
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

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

// Transparent returns the color of no alpha, which paints nothing: what to name where the zero
// color, opaque white, is not meant.
func Transparent() Color {
	return NRGBA(0, 0, 0, 0)
}

// ParseColor returns the color String prints, or of six or three digits for an opaque one, each
// of three digits doubled, in either case, and an error for any other string.
func ParseColor(name string) (Color, error) {
	digits, found := strings.CutPrefix(name, "#")
	value, err := strconv.ParseUint(digits, 16, 32)
	if !found || err != nil {
		return Color{}, errors.New("draw: unknown color").WithField("name", name)
	}

	switch len(digits) {
	case 3:
		r, g, b := uint8(value>>8&0xf), uint8(value>>4&0xf), uint8(value&0xf)
		return RGB(r*0x11, g*0x11, b*0x11), nil
	case 6:
		return RGB(uint8(value>>16), uint8(value>>8), uint8(value)), nil
	case 8:
		return NRGBA(uint8(value>>24), uint8(value>>16), uint8(value>>8), uint8(value)), nil
	default:
		return Color{}, errors.New("draw: unknown color").WithField("name", name)
	}
}

// WithAlpha returns the color at the opacity, from zero for transparent to one for opaque, its
// red, green and blue kept. An opacity beyond either end is clamped to it, and NaN is transparent.
func (c Color) WithAlpha(opacity float64) Color {
	if opacity <= 0 || math.IsNaN(opacity) {
		c.inverse[3] = 255

		return c
	}

	c.inverse[3] = 255 - uint8(math.Round(255*min(opacity, 1)))

	return c
}

// Multiply returns the color multiplied by the tint channel by channel, alpha included, as a tint
// multiplies the texels of a sprite: opaque white leaves it unchanged.
func (c Color) Multiply(color Color) Color {
	for i, channel := range color.inverse {
		product := uint16(255-c.inverse[i]) * uint16(255-channel)
		c.inverse[i] = 255 - uint8((product+127)/255)
	}

	return c
}

// MultiplyAlpha returns the color with its alpha multiplied by the factor, its red, green and blue
// kept. A factor beyond zero or one is clamped to it, and NaN is transparent.
func (c Color) MultiplyAlpha(factor float64) Color {
	if factor <= 0 || math.IsNaN(factor) {
		c.inverse[3] = 255

		return c
	}

	alpha := float64(255 - c.inverse[3])
	c.inverse[3] = 255 - uint8(math.Round(alpha*min(factor, 1)))

	return c
}

// Lerp returns the color the fraction t of the way to the given one, channel by channel in
// straight alpha. A t beyond either end is clamped to it, and NaN gives the color.
func (c Color) Lerp(color Color, t float64) Color {
	if t >= 1 {
		return color
	}
	if t <= 0 || math.IsNaN(t) {
		return c
	}

	for i, channel := range color.inverse {
		start, end := int(255-c.inverse[i]), int(255-channel)
		c.inverse[i] = 255 - uint8(geom.Lerp(start, end, t))
	}

	return c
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

// MarshalText implements encoding.TextMarshaler with the text String prints.
func (c Color) MarshalText() ([]byte, error) {
	return c.appendString(make([]byte, 0, stringSize)), nil
}

// UnmarshalText implements encoding.TextUnmarshaler through ParseColor.
func (c *Color) UnmarshalText(text []byte) error {
	parsed, err := ParseColor(string(text))
	if err != nil {
		return err
	}

	*c = parsed

	return nil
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
