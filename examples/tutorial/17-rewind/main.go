// Rewind is a field of boxes drifting from one seed and a box steered among them, knocking each it
// touches away at a random speed, under a clock of the time played and a bar of the history the
// engine keeps of its last ten seconds. R or F stops the field in that history: R held runs it
// backwards tick by tick, F held runs it forward again along the ticks R went back from, and with
// neither held it stands still, until steering goes on live from there. 1 to 3 keep the moment in
// a slot and Shift with the number returns to it, however long ago.
package main

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/random"
	"github.com/gravitton/engine/snapshot"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

const (
	seed       = 2026
	drifters   = 6
	slots      = 3
	side       = 30
	marker     = 12
	margin     = 12
	barHeight  = 6
	steerSpeed = 4
	minSpeed   = 1
	maxSpeed   = 4
	help       = "R back   F forward   steer to go on   1-3 keep   Shift+1-3 return"
)

const (
	_ input.Action = iota
	moveLeft
	moveRight
	moveUp
	moveDown
	goBack
	goForward
	keep1
	keep2
	keep3
	return1
	return2
	return3
)

const (
	orderDrifter int32 = iota
	orderPlayer
	orderSlot
	orderBar
	orderKept
	orderPlayed
	orderCursor
	orderText
)

var (
	config     = engine.Config{Title: "Rewind", Size: geom.Sz(640, 360), Seed: seed, Rewind: 10 * time.Second}
	field      = geom.BoxFromSize(geom.Sz(640.0, 360.0))
	bar        = geom.BoxFromMinMax(geom.Pt(float64(margin), field.Max.Y-margin-barHeight), geom.Pt(field.Max.X-margin, field.Max.Y-margin))
	background = draw.RGB(24, 24, 40)
	rewinding  = draw.RGB(40, 24, 56)
	orange     = draw.RGB(240, 130, 60)
	blue       = draw.RGB(90, 170, 250)
	empty      = draw.RGB(60, 60, 80)
	ahead      = draw.RGB(70, 100, 140)
	muted      = draw.RGB(160, 170, 200)
	white      = draw.RGB(255, 255, 255)
	unit       = draw.SolidSprite(geom.Sz(1, 1))
)

func main() {
	if err := engine.Run(config, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	s := &scene{font: text.BasicFont(services.Textures)}
	s.bindings.BindKeys(moveLeft, input.KeyArrowLeft, input.KeyA)
	s.bindings.BindKeys(moveRight, input.KeyArrowRight, input.KeyD)
	s.bindings.BindKeys(moveUp, input.KeyArrowUp, input.KeyW)
	s.bindings.BindKeys(moveDown, input.KeyArrowDown, input.KeyS)
	s.bindings.BindKeys(goBack, input.KeyR)
	s.bindings.BindKeys(goForward, input.KeyF)
	s.bindings.BindKeys(keep1, input.KeyDigit1)
	s.bindings.BindKeys(keep2, input.KeyDigit2)
	s.bindings.BindKeys(keep3, input.KeyDigit3)
	s.bindings.BindModifiedKeys(return1, input.ModifierShift, input.KeyDigit1)
	s.bindings.BindModifiedKeys(return2, input.ModifierShift, input.KeyDigit2)
	s.bindings.BindModifiedKeys(return3, input.ModifierShift, input.KeyDigit3)
	s.player.Reset(field.Center())

	return s, nil
}

// scene is the field: its font and bindings; its state, which it snapshots, the ticks played, the
// player and the drifters; and what no restore takes back, the slots it keeps, whether the field
// stands in its history, and how long the history may be, how long it is and where the field
// stands in it, as the tick before left them, read at the start of a tick.
type scene struct {
	font      text.Font
	bindings  input.Bindings
	played    int64
	player    engine.Interpolated[geom.Point[float64]]
	drifters  [drifters]drifter
	slots     [slots]engine.Capture
	rewinding bool
	history   int
	kept      int
	cursor    int
}

// drifter is a box drifting across the field, bouncing off its edges.
type drifter struct {
	at       engine.Interpolated[geom.Point[float64]]
	velocity geom.Vector[float64]
}

func (s *scene) Bindings() *input.Bindings {
	return &s.bindings
}

//engine:simulation
func (s *scene) Snapshot(stream *snapshot.Stream) {
	stream.Value(&s.played)
	stream.Value(&s.player)
	stream.Value(&s.drifters)
}

//engine:simulation
func (s *scene) Enter(context *engine.Context) error {
	s.scatter(context.Random)

	return nil
}

//engine:simulation
func (s *scene) Tick(context *engine.Context) {
	s.history, s.kept, s.cursor = context.Timeline.Cap(), context.Timeline.Len(), context.Timeline.Cursor()
	actions := context.Actions
	steer := actions.Held.Direction(moveLeft, moveRight, moveUp, moveDown).Vector[float64](steerSpeed)
	switch {
	case actions.Held.ContainsAny(goBack, goForward):
		s.rewinding = true
	case !steer.IsZero():
		s.rewinding = false
	}
	if s.rewinding {
		context.Timeline.Step(int(actions.Held.Sign(goBack, goForward)))
		s.keep(context.Timeline, actions)
		return
	}

	s.keep(context.Timeline, actions)
	s.played++
	player := field.Nearest(s.player.Current().Add(steer))
	s.player.Set(player)

	for i := range s.drifters {
		s.drift(context.Random, &s.drifters[i], player)
	}
}

func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	if s.rewinding {
		screen.Clear(rewinding)
	} else {
		screen.Clear(background)
	}

	world := screen.View(draw.CameraFitting(screen.Size(), field))
	for i := range s.drifters {
		s.fill(world, boxAt(s.drifters[i].at.At(alpha, geom.Point[float64].Lerp)), orderDrifter, blue)
	}
	s.fill(world, boxAt(s.player.At(alpha, geom.Point[float64].Lerp)), orderPlayer, orange)
	s.drawClock(world)
	s.drawSlots(world)
	s.drawHistory(world)
}

// keep keeps the moment in the slot whose keep is pressed, or returns to the one whose return is,
// in place of any step through the history the tick asked for.
//
//engine:simulation
func (s *scene) keep(timeline *engine.Timeline, actions input.Actions) {
	keeps := [slots]input.Action{keep1, keep2, keep3}
	returns := [slots]input.Action{return1, return2, return3}
	for i := range s.slots {
		if actions.Pressed.Contains(returns[i]) {
			timeline.Restore(&s.slots[i])
		}
		if actions.Pressed.Contains(keeps[i]) {
			timeline.Capture(&s.slots[i])
		}
	}
}

// scatter puts the drifters at random places of the field, each drifting a random way.
//
//engine:simulation
func (s *scene) scatter(rand *random.Rand) {
	for i := range s.drifters {
		at := geom.Pt(rand.Range(0, field.Width()), rand.Range(0, field.Height()))
		s.drifters[i].at.Reset(at)
		s.drifters[i].velocity = s.speed(rand, geom.Vec(rand.Range(-1, 1), rand.Range(-1, 1)))
	}
}

// drift moves the drifter by its velocity, turning it back off the edges of the field, and knocks
// it away from the player at a random speed where they touch.
//
//engine:simulation
func (s *scene) drift(rand *random.Rand, d *drifter, player geom.Point[float64]) {
	at := d.at.Current().Add(d.velocity)
	if at.X < 0 || at.X > field.Width() {
		d.velocity.X = -d.velocity.X
	}
	if at.Y < 0 || at.Y > field.Height() {
		d.velocity.Y = -d.velocity.Y
	}
	if boxAt(at).IntersectsBox(boxAt(player)) {
		d.velocity = s.speed(rand, at.Subtract(player))
	}
	d.at.Set(field.Nearest(at))
}

// speed returns the direction at a speed drawn from the source.
//
//engine:simulation
func (s *scene) speed(rand *random.Rand, direction geom.Vector[float64]) geom.Vector[float64] {
	return direction.Normalize().Multiply(rand.Range(minSpeed, maxSpeed))
}

// drawClock draws the time played in the top left corner, and that the field stands in its
// history while it does.
func (s *scene) drawClock(target engine.Target) {
	clock := fmt.Sprintf("%.2f s", float64(s.played)/engine.TickRate)
	if s.rewinding {
		clock += "   in the history, steer to go on"
	}
	s.font.Draw(target, clock, geom.TranslationMatrix[float64](margin, margin), draw.Style{Order: orderText, Tint: muted})
}

// drawSlots draws a marker of each slot in the top right corner, lit where it keeps a moment.
func (s *scene) drawSlots(target engine.Target) {
	for i := range s.slots {
		tint := orange
		if s.slots[i].IsEmpty() {
			tint = empty
		}
		at := geom.Pt(field.Max.X-margin-float64(marker*(2*(slots-i)-1)), margin+marker/2)
		s.fill(target, geom.BoxFromSize(geom.SzU[float64](marker)).MoveTo(at), orderSlot, tint)
	}
}

// drawHistory draws the bar of the history along the bottom, a line of help above it: the ticks
// kept, the ticks up to the one the field stands at, and a marker at that tick.
func (s *scene) drawHistory(target engine.Target) {
	tick := bar.Width() / float64(s.history)
	s.fill(target, bar, orderBar, empty)
	s.fill(target, s.span(0, float64(s.kept)*tick), orderKept, ahead)
	played := float64(min(s.cursor+1, s.kept)) * tick
	s.fill(target, s.span(0, played), orderPlayed, blue)
	at := bar.Min.X + played
	s.fill(target, geom.BoxFromMinMax(geom.Pt(at-1, bar.Min.Y-4), geom.Pt(at+1, bar.Max.Y+4)), orderCursor, white)

	corner := geom.Pt(bar.Min.X, bar.Min.Y-margin-s.font.LineHeight())
	s.font.Draw(target, help, geom.TranslationMatrix(corner.XY()), draw.Style{Order: orderText, Tint: muted})
}

// span returns the part of the bar between the given distances from its left end.
func (s *scene) span(from, to float64) geom.Box[float64] {
	return geom.BoxFromMinMax(geom.Pt(bar.Min.X+from, bar.Min.Y), geom.Pt(bar.Min.X+to, bar.Max.Y))
}

// fill draws the box filled with the tint.
func (s *scene) fill(target engine.Target, box geom.Box[float64], order int32, tint draw.Color) {
	target.Draw(unit, box.Matrix(), draw.Style{Order: order, Tint: tint})
}

// boxAt returns the box of a side centered on the point.
//
//engine:simulation
func boxAt(center geom.Point[float64]) geom.Box[float64] {
	return geom.BoxFromSize(geom.SzU[float64](side)).MoveTo(center)
}
