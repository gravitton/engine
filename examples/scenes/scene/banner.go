package scene

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/render"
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
func (b *Banner) Draw(list *render.List, _ float64) {
	screen := list.Screen()
	strip := geom.Sz(screen.Width, bannerHeight)
	list.Sprite(render.Solid(strip), geom.TranslationMatrix(float32(screen.Width)/2, bannerHeight), render.Style{Tint: render.TintNRGBA(240, 200, 60, 255)})
}

// bannerHeight is the height of the strip, and how far below the top of the screen its middle is.
const bannerHeight = 48
