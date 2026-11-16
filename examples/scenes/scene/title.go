package scene

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
)

// TitleTicks is how long the title shows.
const TitleTicks = 90

// Title is the first scene: a box in the middle of the screen, until the play of the crate takes
// its place.
type Title struct {
	// Crate is the texture of the crate the play moves.
	Crate draw.Texture
	ticks int
}

// Tick counts the title down and replaces it with the play at its end.
func (t *Title) Tick(context *engine.Context) {
	t.ticks++
	if t.ticks == TitleTicks {
		context.Scenes.Replace(&Play{Crate: t.Crate}, engine.KeepNone)
	}
}

// Draw clears the screen and draws the title box in its middle.
func (t *Title) Draw(canvas *engine.Canvas, _ float64) {
	canvas.Clear(background)
	canvas.Sprite(draw.Solid(titleSize), middle(canvas.Screen()), draw.Style{Tint: draw.TintNRGBA(230, 90, 60, 255)})
}
