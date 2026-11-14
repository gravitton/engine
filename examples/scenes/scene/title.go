package scene

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/render"
)

// TitleTicks is how long the title shows.
const TitleTicks = 90

// Title is the first scene: a box in the middle of the screen, until the play takes its place.
type Title struct {
	ticks int
}

// Tick counts the title down and replaces it with the play at its end.
func (t *Title) Tick(context *engine.Context) {
	t.ticks++
	if t.ticks == TitleTicks {
		context.Scenes.Replace(&Play{}, engine.KeepNone)
	}
}

// Draw clears the screen and draws the title box in its middle.
func (t *Title) Draw(list *render.List, _ float64) {
	list.Clear(background)
	list.Sprite(render.Solid(titleSize), middle(list.Screen()), render.Style{Tint: render.TintNRGBA(230, 90, 60, 255)})
}
