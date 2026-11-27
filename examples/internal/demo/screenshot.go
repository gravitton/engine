package demo

import (
	"image"
	"image/png"
	"io"

	"github.com/gravitton/engine/enginetest"
)

// Screenshot is the picture of one frame of a game, written as a PNG.
type Screenshot struct {
	picture *image.RGBA
}

// ScreenshotFromGame returns the screenshot of the next frame of the game.
func ScreenshotFromGame(g *enginetest.Game) Screenshot {
	return Screenshot{picture: g.Capture()}
}

// Encode writes the screenshot to the writer as a PNG, or returns ErrEnded for a game that ended.
func (s Screenshot) Encode(w io.Writer) error {
	if s.picture == nil {
		return ErrEnded
	}

	return png.Encode(w, s.picture)
}
