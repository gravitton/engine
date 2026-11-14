// Package scene holds the scenes of the game, in the order the stack meets them: the title, the
// play, and the banner and the pause pushed over it.
package scene

import (
	"image/color"

	geom "github.com/gravitton/geometry"
)

var (
	background = color.NRGBA{R: 24, G: 24, B: 40, A: 255}
	titleSize  = geom.Sz(240, 80)
)

// middle returns the translation to the middle of the screen.
func middle(screen geom.Size[int]) geom.Matrix[float32] {
	return geom.TranslationMatrix(float32(screen.Width)/2, float32(screen.Height)/2)
}
