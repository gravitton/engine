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

// Play is a box sliding to and fro across the screen, in front of a box that stays, with a pause
// pushed above it every PauseEvery ticks, freezing it, and a banner halfway between two pauses,
// under which it slides on.
type Play struct {
	ticks    int
	previous float64
	across   float64
}

// Tick moves the box on, and pushes the pause or the banner when its time comes.
func (p *Play) Tick(context *engine.Context) {
	p.ticks++
	p.previous = p.across
	p.across = p.slide()

	switch p.ticks % PauseEvery {
	case 0:
		context.Scenes.Push(&Pause{}, engine.KeepBelowDrawn)
	case PauseEvery / 2:
		context.Scenes.Push(&Banner{}, engine.KeepBelowDrawn|engine.KeepBelowTicking)
	}
}

// slide returns how far across the screen the box is after the ticks so far, from zero at the left
// to one at the right.
func (p *Play) slide() float64 {
	phase := p.ticks % (2 * SlideTicks)
	if phase > SlideTicks {
		phase = 2*SlideTicks - phase
	}

	return float64(phase) / SlideTicks
}

// Draw clears the screen and draws both boxes, the sliding one between where its last two ticks
// left it, recorded first but on the higher order, so it passes in front.
func (p *Play) Draw(list *render.List, alpha float64) {
	screen := list.Screen()
	list.Clear(background)

	across := geom.Lerp(p.previous, p.across, alpha)
	x := float64(boxSize.Width/2) + float64(across*float64(screen.Width-boxSize.Width))
	y := float64(screen.Height) / 2
	list.Sprite(render.Solid(boxSize), geom.TranslationMatrix(float32(x), float32(y)), render.Style{Order: 1, Tint: render.TintNRGBA(230, 90, 60, 255)})

	list.Sprite(render.Solid(pillarSize), middle(screen), render.Style{Tint: render.TintNRGBA(60, 140, 200, 255)})
}

var (
	boxSize    = geom.Sz(64, 64)
	pillarSize = geom.Sz(96, 192)
)
