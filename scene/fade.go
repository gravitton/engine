package scene

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
)

// Fade is a transition through a color, pushed with engine.KeepBelowDrawn above the scene it
// replaces: the screen fades to the color over its ticks, the next scene takes the place of the
// scene below, and the screen fades back in over as many ticks, after which the fade pops itself.
// Neither scene ticks while the screen fades. The scene below is paused as the fade goes above it
// and exits as the next takes its place; the next enters, is paused and is resumed as the fade
// leaves. A fade of no ticks replaces the scene at its first tick and draws nothing. A fade makes
// one transition.
type Fade struct {
	// Next is the scene that takes the place of the scene below, keeping nothing below it. It is
	// entered again where a history runs the ticks of the fade again, so it starts in its Enter and
	// not in its constructor.
	Next engine.Scene
	// Ticks is the number of ticks the screen takes to fade out, and as many to fade back in.
	Ticks int
	// Color is the color the screen fades to, its alpha the most it covers the screen.
	Color draw.Color

	tick     int
	fadingIn bool
}

// Tick advances the fade by one tick; once the screen has faded out it queues the next scene in
// place of the scene below, and once it has faded back in it pops the fade.
//
//engine:simulation
func (f *Fade) Tick(context *engine.Context) {
	f.tick++
	if f.tick < f.Ticks {
		return
	}

	if f.fadingIn {
		context.Scenes.Pop()
		return
	}

	f.tick, f.fadingIn = 0, true
	context.Scenes.ReplaceBelow(f.Next, engine.KeepNone)
}

// Draw covers the screen with the color, its alpha scaled by how far the fade has come, alpha of a
// tick past its last tick, and draws nothing where that alpha is zero.
func (f *Fade) Draw(screen *engine.Screen, alpha float64) {
	tint := f.Color.MultiplyAlpha(f.cover(alpha))
	if tint.NRGBA().A == 0 {
		return
	}

	engine.FillBox(screen, screen.Bounds(), draw.Style{Tint: tint})
}

// Snapshot passes visit the progress of the fade.
//
//engine:simulation
func (f *Fade) Snapshot(visit func(pointer any)) {
	visit(&f.tick)
	visit(&f.fadingIn)
}

// IsSettled reports whether the fade has faded back in, and so is off the stack.
func (f *Fade) IsSettled() bool {
	return f.fadingIn && f.tick >= f.Ticks
}

// cover returns how much of the color covers the screen alpha of a tick past the last tick, from
// none to all.
func (f *Fade) cover(alpha float64) float64 {
	if f.Ticks <= 0 {
		return 0
	}

	progress := min(1, (float64(f.tick)+alpha)/float64(f.Ticks))
	if f.fadingIn {
		return 1 - progress
	}

	return progress
}
