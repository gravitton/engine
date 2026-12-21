//engine:simulation

package main

import (
	"github.com/gravitton/engine/animation"
	"github.com/gravitton/engine/clock"
	geom "github.com/gravitton/geometry"
)

// body is a box in a level: where its top left corner is, in pixels, its size, how far it moves a
// tick and the way it faces, and what the level told it of its last move. It is drawn between
// where it was and is.
type body struct {
	shown    clock.Interpolated[geom.Point[float64]]
	at       geom.Point[float64]
	size     geom.Size[float64]
	velocity geom.Vector[float64]
	// facing is the way the body faces across: one to the right and minus one to the left.
	facing float64
	// grounded is whether the body stands on ground.
	grounded bool
	// blocked is whether ground or a side of the level stopped the body across.
	blocked bool
}

// bodyOn returns the body of the size standing on the point of the ground, facing right, drawn
// there from the start.
func bodyOn(foot geom.Point[float64], size geom.Size[float64]) body {
	b := body{size: size, facing: 1}
	b.place(foot)

	return b
}

// place stands the body on the point of the ground, still, and draws it there at once.
func (b *body) place(foot geom.Point[float64]) {
	b.at = foot.Add(geom.Vec(-b.size.Width/2, -b.size.Height))
	b.velocity = geom.Vector[float64]{}
	b.shown.Reset(b.at)
}

// moveTo moves the body to the point, and shows it there.
func (b *body) moveTo(at geom.Point[float64]) {
	b.at = at
	b.shown.Set(at)
}

// box returns the box of the body.
func (b *body) box() geom.Box[float64] {
	return geom.BoxFromMin(b.at, b.size)
}

// footAt returns the point of the ground the body is drawn standing on at the alpha.
func (b *body) footAt(alpha float64) geom.Point[float64] {
	return b.shown.At(alpha, geom.Point[float64].Lerp).Add(geom.Vec(b.size.Width/2, b.size.Height))
}

// centerAt returns the center of the body as it is drawn at the alpha.
func (b *body) centerAt(alpha float64) geom.Point[float64] {
	return b.shown.At(alpha, geom.Point[float64].Lerp).Add(b.size.Vector().Multiply(0.5))
}

// look is the animation a body shows.
type look struct {
	player animation.Player
}

// heavy is the tag of a body gravity pulls down and the ground stops.
type heavy struct{}

// hero is what makes a body the hero: the time in which a jump still takes off after the ground
// was left, the time before the next shot, and the time it cannot be hurt for.
type hero struct {
	coyote   clock.Timer
	cooldown clock.Timer
	safe     clock.Timer
}

// slime is the tag of a body that patrols its ground and hurts the hero.
type slime struct{}

// coin is the tag of a body the hero collects.
type coin struct{}

// shot is what makes a body a shot: the time before it fades.
type shot struct {
	life clock.Timer
}
