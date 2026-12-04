package draw

import "github.com/gravitton/engine/driver"

// Clear is one recorded fill of the whole of a target with a color.
type Clear struct {
	// Target is the texture filled, the screen for the zero ID.
	Target driver.TextureID
	// Color is the color of every pixel.
	Color Color
}
