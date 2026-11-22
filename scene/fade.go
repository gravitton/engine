package scene

import (
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/snapshot"
	geom "github.com/gravitton/geometry"
)

// Fade is a transition through a color, pushed with engine.KeepBelowDrawn above the scene it
// replaces: the screen fades to the color over its ticks, the next scene takes the place of the
// scene below, and the screen fades back in over as many ticks, after which the fade pops itself.
// Neither scene ticks while the screen fades. Each is paused as the fade goes above it and resumed
// as the fade leaves it, the scene below before it exits. A fade of no ticks replaces the scene at
// its first tick and draws nothing. A fade makes one transition, and is not pushed again.
type Fade struct {
	// Next is the scene that takes the place of the scene below, keeping nothing below it.
	Next engine.Scene
	// Ticks is the number of ticks the screen takes to fade out, and as many to fade back in.
	Ticks int
	// Color is the color the screen fades to, its alpha the most it covers the screen.
	Color draw.Color

	tick     int
	fadingIn bool
}

// Tick advances the fade by one tick; once the screen has faded out it queues the next scene in
// place of the scene below and the fade above it again, and once it has faded back in it pops the
// fade.
//
//engine:simulation
func (f *Fade) Tick(context *engine.Context) {
	f.tick++
	if f.tick < f.Ticks {
		return
	}

	context.Scenes.Pop()
	if f.fadingIn {
		return
	}

	f.tick, f.fadingIn = 0, true
	context.Scenes.Replace(f.Next, engine.KeepNone)
	context.Scenes.Push(f, engine.KeepBelowDrawn)
}

// Draw covers the screen with the color, its alpha scaled by how far the fade has come, alpha of a
// tick past its last tick, and draws nothing where that alpha is zero.
func (f *Fade) Draw(screen *engine.Screen, alpha float64) {
	color := f.Color.NRGBA()
	color.A = uint8(math.Round(float64(color.A) * f.cover(alpha)))
	if color.A == 0 {
		return
	}

	screen.Sprite(draw.SolidSprite(geom.SzU(1)), screen.Bounds().Matrix(), draw.Style{Tint: draw.ColorFrom(color)})
}

// Snapshot passes the stream the progress of the fade.
//
//engine:simulation
func (f *Fade) Snapshot(stream *snapshot.Stream) {
	stream.Value(&f.tick)
	stream.Value(&f.fadingIn)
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
