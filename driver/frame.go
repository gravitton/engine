package driver

import "image/color"

// Frame is what one display frame presents. The screen starts every frame transparent black; a
// driver applies the Clears in order.
type Frame struct {
	// Clears are the fills of the screen with one color.
	Clears []Clear
}

// Reset truncates every slice of the frame to zero length, keeping its capacity.
func (f *Frame) Reset() {
	f.Clears = f.Clears[:0]
}

// Clear is the fill of the whole screen with one color, unblended.
type Clear struct {
	// Color is the premultiplied color of every pixel.
	Color color.RGBA
}
