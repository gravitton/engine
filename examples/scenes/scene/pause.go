package scene

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/render"
)

// PauseTicks is how long a pause lasts.
const PauseTicks = 90

// Pause covers the scene below it with a veil, drawn above it whatever its orders, until it pops.
type Pause struct {
	ticks int
}

// Tick counts the pause down and pops it at its end.
func (p *Pause) Tick(context *engine.Context) {
	p.ticks++
	if p.ticks == PauseTicks {
		context.Scenes.Pop()
	}
}

// Draw covers the screen with a translucent veil, with a box in its middle.
func (p *Pause) Draw(list *render.List, _ float64) {
	screen := list.Screen()
	list.Sprite(render.Solid(screen), middle(screen), render.Style{Tint: render.TintNRGBA(0, 0, 0, 160)})
	list.Sprite(render.Solid(titleSize), middle(screen), render.Style{Tint: render.TintNRGBA(240, 240, 240, 255)})
}
