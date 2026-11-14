package scene

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/render"
	geom "github.com/gravitton/geometry"
)

const (
	// SlideTicks is how long the box takes to cross the screen one way.
	SlideTicks = 120
	// PauseEvery is how many ticks of play pass between two pauses.
	PauseEvery = 240
)

// Play is a box sliding to and fro across the screen, in front of a box that stays, and a pause
// pushed above it every PauseEvery ticks.
type Play struct {
	ticks int
}

// Tick moves the box on, and pushes the pause when its time comes.
func (p *Play) Tick(context *engine.Context) {
	p.ticks++
	if p.ticks%PauseEvery == 0 {
		context.Scenes.Push(&Pause{}, engine.KeepBelowDrawn)
	}
}

// Draw clears the screen and draws both boxes, the sliding one recorded first but on the higher
// order, so it passes in front.
func (p *Play) Draw(list *render.List) {
	screen := list.Screen()
	list.Clear(background)

	phase := p.ticks % (2 * SlideTicks)
	if phase > SlideTicks {
		phase = 2*SlideTicks - phase
	}
	x := boxSize.Width/2 + phase*(screen.Width-boxSize.Width)/SlideTicks
	y := screen.Height / 2
	list.Sprite(render.Solid(boxSize), geom.TranslationMatrix(float32(x), float32(y)), render.Style{Order: 1, Tint: render.TintNRGBA(230, 90, 60, 255)})

	list.Sprite(render.Solid(pillarSize), middle(screen), render.Style{Tint: render.TintNRGBA(60, 140, 200, 255)})
}

var (
	boxSize    = geom.Sz(64, 64)
	pillarSize = geom.Sz(96, 192)
)
