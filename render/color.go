package render

import "image/color"

// premultiplied returns the color with every channel multiplied by its alpha, as the standard
// library does, the low bits dropped.
func premultiplied(c color.NRGBA) color.RGBA {
	r, g, b, a := c.RGBA()

	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}
