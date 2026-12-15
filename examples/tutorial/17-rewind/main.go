// Rewind is a row of dominoes set on a floor, toppled to ring a bell at its end, under a clock of
// the time played and a bar of the history the engine keeps of its last ten seconds. A click on
// the floor sets a domino there and a click on a domino topples it, each that falls toppling the
// next in its reach. R or F stops the row in that history: R held runs the fall backwards tick by
// tick, F held runs it forward again along the ticks R went back from, and with neither held it
// stands still, until a click goes on live from there. 1 to 3 keep the moment in a slot and Shift
// with the number returns to it, however long ago.
package main

import (
	"fmt"
	"log/slog"
	"math"
	"os"
	"time"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/examples/internal/window"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/snapshot"
	"github.com/gravitton/engine/text"
	geom "github.com/gravitton/geometry"
)

const (
	dominoes  = 24
	slots     = 3
	height    = 60.0
	thickness = 10.0
	spacing   = 20.0
	floorY    = 270.0
	bellX     = 600.0
	bellSide  = 24.0
	push      = 0.5
	gravity   = 0.15
	marker    = 12
	margin    = 12
	barHeight = 6
	help      = "click sets or topples   R back   F forward   1-3 keep   Shift+1-3 return"
)

const (
	_ input.Action = iota
	click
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
	orderFloor int32 = iota
	orderBell
	orderDomino
	orderSlot
	orderBar
	orderKept
	orderPlayed
	orderCursor
	orderText
)

var (
	config     = engine.Config{Title: "Rewind", Size: geom.Sz(640, 360), Rewind: 10 * time.Second}
	field      = geom.BoxFromSize(geom.Sz(640.0, 360.0))
	floor      = geom.BoxFromMinMax(geom.Pt(0, floorY), geom.Pt(field.Max.X, floorY+8))
	bell       = geom.BoxFromCenter(geom.Pt(bellX, floorY-bellSide/2), geom.SzU(bellSide))
	bar        = geom.BoxFromMinMax(geom.Pt(float64(margin), field.Max.Y-margin-barHeight), geom.Pt(field.Max.X-margin, field.Max.Y-margin))
	background = draw.RGB(24, 24, 40)
	rewinding  = draw.RGB(40, 24, 56)
	orange     = draw.RGB(240, 130, 60)
	gold       = draw.RGB(250, 210, 90)
	blue       = draw.RGB(90, 170, 250)
	empty      = draw.RGB(60, 60, 80)
	ahead      = draw.RGB(70, 100, 140)
	muted      = draw.RGB(160, 170, 200)
	white      = draw.RGB(255, 255, 255)
)

func main() {
	if err := engine.Run(config, setup, window.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}

func setup(services engine.Services) (engine.Scene, error) {
	s := &scene{font: text.BasicFont(services.Textures)}
	s.bindings.BindMouse(click, input.MouseButtonLeft)
	s.bindings.BindKeys(goBack, input.KeyR)
	s.bindings.BindKeys(goForward, input.KeyF)
	s.bindings.BindKeys(keep1, input.KeyDigit1)
	s.bindings.BindKeys(keep2, input.KeyDigit2)
	s.bindings.BindKeys(keep3, input.KeyDigit3)
	s.bindings.BindModifiedKeys(return1, input.ModifierShift, input.KeyDigit1)
	s.bindings.BindModifiedKeys(return2, input.ModifierShift, input.KeyDigit2)
	s.bindings.BindModifiedKeys(return3, input.ModifierShift, input.KeyDigit3)

	return s, nil
}

// scene is the row: its font and bindings; its state, which it snapshots, the ticks played, the
// dominoes set, from the left, and whether the bell has rung; and what no restore takes back, the
// slots it keeps, whether the row stands in its history, and how long the history may be, how long
// it is and where the row stands in it, as the tick before left them, read at the start of a tick.
type scene struct {
	font      text.Font
	bindings  input.Bindings
	played    int64
	set       int
	dominoes  [dominoes]domino
	rung      bool
	slots     [slots]engine.Capture
	rewinding bool
	history   int
	kept      int
	cursor    int
}

// domino is a domino standing on the floor at x, the middle of its foot. It falls to the right
// about the right corner of its foot: lean is how far its top has gone right, from zero standing to
// its height lying, and speed how far it goes the next tick while it falls.
type domino struct {
	x       float64
	lean    engine.Interpolated[float64]
	speed   float64
	falling bool
}

func (s *scene) Bindings() *input.Bindings {
	return &s.bindings
}

//engine:simulation
func (s *scene) Snapshot(stream *snapshot.Stream) {
	stream.Value(&s.played)
	stream.Value(&s.set)
	stream.Value(&s.dominoes)
	stream.Value(&s.rung)
}

//engine:simulation
func (s *scene) Tick(context *engine.Context) {
	actions := context.Actions
	clicked := actions.Pressed.Contains(click)
	if !context.Timeline.IsRerun() && s.rewind(context.Timeline, actions, clicked) {
		return
	}

	s.keep(context.Timeline, actions)
	s.played++
	if clicked {
		s.touch(context.Input.Mouse.Cursor.X)
	}
	s.topple()
}

func (s *scene) Draw(screen *engine.Screen, alpha float64) {
	if s.rewinding {
		screen.Clear(rewinding)
	} else {
		screen.Clear(background)
	}

	world := screen.View(draw.CameraFitting(screen.Size(), field))
	s.fill(world, floor, orderFloor, empty)
	s.drawBell(world)
	for i := range s.set {
		s.drawDomino(world, &s.dominoes[i], alpha)
	}
	s.drawClock(world)
	s.drawSlots(world)
	s.drawHistory(world)
}

// rewind reads the history for its bar, steps through it while R or F is held, standing at the tick
// it reached once they are let go until a click goes on live, and reports whether the tick rewound
// rather than played. It is left out of a tick run again, which was live when it first ran.
//
//engine:simulation
func (s *scene) rewind(timeline *engine.Timeline, actions input.Actions, clicked bool) bool {
	s.history, s.kept, s.cursor = timeline.Cap(), timeline.Len(), timeline.Cursor()
	switch {
	case actions.Held.ContainsAny(goBack, goForward):
		s.rewinding = true
	case clicked:
		s.rewinding = false
	}
	if !s.rewinding {
		return false
	}

	timeline.Step(int(actions.Held.Sign(goBack, goForward)))
	s.keep(timeline, actions)

	return true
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

// touch topples the standing domino whose foot is at x, or sets one there, at the nearest place
// of the floor's spacing, where the row has room and the place is short of the bell.
//
//engine:simulation
func (s *scene) touch(x float64) {
	at := math.Round(x/spacing) * spacing
	for i := range s.set {
		d := &s.dominoes[i]
		if d.x != at {
			continue
		}
		if !d.falling {
			d.falling, d.speed = true, push
		}
		return
	}
	if s.set == dominoes || at <= 0 || at >= bellX-bellSide/2 {
		return
	}

	s.insert(domino{x: at})
}

// insert sets the domino in the row, keeping the row ordered from the left.
//
//engine:simulation
func (s *scene) insert(d domino) {
	i := s.set
	for i > 0 && s.dominoes[i-1].x > d.x {
		s.dominoes[i] = s.dominoes[i-1]
		i--
	}
	s.dominoes[i] = d
	s.set++
}

// topple leans every falling domino further, faster each tick, until it lies flat or rests on what
// is next to it, the next domino toppled or the bell rung where its top reaches them.
//
//engine:simulation
func (s *scene) topple() {
	for i := range s.set {
		d := &s.dominoes[i]
		if !d.falling {
			continue
		}

		reach := s.reach(i)
		d.speed += gravity
		lean := min(d.lean.Current()+d.speed, reach)
		d.lean.Set(lean)
		if lean < reach || reach == height {
			continue
		}
		if i+1 == s.set {
			s.rung = true
			continue
		}
		if next := &s.dominoes[i+1]; !next.falling {
			next.falling, next.speed = true, d.speed
		}
	}
}

// reach returns how far the top of the domino at the index may lean: as far as the next domino, or
// the bell for the last, where they are nearer than its height, and its height otherwise.
//
//engine:simulation
func (s *scene) reach(i int) float64 {
	next := bell.Min.X
	if i+1 < s.set {
		next = s.dominoes[i+1].x - thickness/2
	}

	return min(next-s.dominoes[i].x-thickness/2, height)
}

// drawDomino draws the domino turned about the right corner of its foot as far as it leans.
func (s *scene) drawDomino(target engine.Target, d *domino, alpha float64) {
	lean := d.lean.At(alpha, geom.Lerp)
	angle := math.Asin(lean / height)
	sprite := draw.UnitSprite()
	sprite.Origin = geom.Pt(0.5, 0.5)
	transform := geom.TranslationMatrix(d.x+thickness/2, floorY).Rotate(angle).Scale(thickness, height)
	target.Draw(sprite, transform, draw.Style{Order: orderDomino, Tint: orange})
}

// drawBell draws the bell at the end of the row, lit once it has rung.
func (s *scene) drawBell(target engine.Target) {
	tint := blue
	if s.rung {
		tint = gold
		size := s.font.Measure("RUNG")
		corner := geom.Pt(bell.Center().X-size.Width/2, bell.Min.Y-margin-size.Height)
		s.font.Draw(target, "RUNG", geom.TopLeft, geom.TranslationMatrix(corner.XY()), draw.Style{Order: orderText, Tint: gold})
	}
	s.fill(target, bell, orderBell, tint)
}

// drawClock draws the time played in the top left corner, and that the row stands in its history
// while it does.
func (s *scene) drawClock(target engine.Target) {
	clock := fmt.Sprintf("%.2f s", float64(s.played)/engine.TickRate)
	if s.rewinding {
		clock += "   in the history, click to go on"
	}
	s.font.Draw(target, clock, geom.TopLeft, geom.TranslationMatrix[float64](margin, margin), draw.Style{Order: orderText, Tint: muted})
}

// drawSlots draws a marker of each slot in the top right corner, lit where it keeps a moment.
func (s *scene) drawSlots(target engine.Target) {
	for i := range s.slots {
		tint := orange
		if s.slots[i].IsEmpty() {
			tint = empty
		}
		at := geom.Pt(field.Max.X-margin-float64(marker*(2*(slots-i)-1)), margin+marker/2)
		s.fill(target, geom.BoxFromCenter(at, geom.SzU[float64](marker)), orderSlot, tint)
	}
}

// drawHistory draws the bar of the history along the bottom, a line of help above it: the ticks
// kept, the ticks up to the one the row stands at, and a marker at that tick.
func (s *scene) drawHistory(target engine.Target) {
	tick := bar.Width() / float64(s.history)
	s.fill(target, bar, orderBar, empty)
	s.fill(target, s.span(0, float64(s.kept)*tick), orderKept, ahead)
	played := float64(min(s.cursor+1, s.kept)) * tick
	s.fill(target, s.span(0, played), orderPlayed, blue)
	at := bar.Min.X + played
	s.fill(target, geom.BoxFromMinMax(geom.Pt(at-1, bar.Min.Y-4), geom.Pt(at+1, bar.Max.Y+4)), orderCursor, white)

	corner := geom.Pt(bar.Min.X, bar.Min.Y-margin-s.font.LineHeight())
	s.font.Draw(target, help, geom.TopLeft, geom.TranslationMatrix(corner.XY()), draw.Style{Order: orderText, Tint: muted})
}

// span returns the part of the bar between the given distances from its left end.
func (s *scene) span(from, to float64) geom.Box[float64] {
	return geom.BoxFromMinMax(geom.Pt(bar.Min.X+from, bar.Min.Y), geom.Pt(bar.Min.X+to, bar.Max.Y))
}

// fill draws the box filled with the tint.
func (s *scene) fill(target engine.Target, box geom.Box[float64], order int32, tint draw.Color) {
	target.Draw(draw.UnitSprite(), box.Matrix(), draw.Style{Order: order, Tint: tint})
}
