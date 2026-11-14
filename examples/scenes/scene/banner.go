package scene

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	geom "github.com/gravitton/geometry"
)

// BannerTicks is how long a banner shows.
const BannerTicks = 60

// Banner is a strip across the top of the screen over the scene below it, which goes on beneath
// it, until it pops.
type Banner struct {
	ticks int
}

// Tick counts the banner down and pops it at its end.
func (b *Banner) Tick(context *engine.Context) {
	b.ticks++
	if b.ticks == BannerTicks {
		context.Scenes.Pop()
	}
}

// Draw draws the strip across the top of the screen.
func (b *Banner) Draw(canvas *engine.Canvas, _ float64) {
	screen := canvas.Screen()
	strip := geom.Sz(screen.Width, bannerHeight)
	canvas.Sprite(draw.Solid(strip), geom.TranslationMatrix(float32(screen.Width)/2, bannerHeight), draw.Style{Tint: draw.TintNRGBA(240, 200, 60, 255)})
}

// bannerHeight is the height of the strip, and how far below the top of the screen its middle is.
const bannerHeight = 48
