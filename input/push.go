//engine:simulation

package input

import (
	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

// pushDirections is the directions a stick is pushed toward, the eight of geom.Direction.
const pushDirections = 8

// pushReach is how far a stick lies toward a direction while it is pushed that way: half way.
const pushReach = 0.5

// PushMax is the last push, so a Set holds every push.
const PushMax = Push(2 * pushDirections)

// Push is a stick of a gamepad pushed past half way toward one of the eight directions, held as a
// button while it stays there, so a stick presses and releases as the directional pad does: past
// half way across a side for the side, and across both its sides for a diagonal, which pushes
// toward those sides too. The zero value is no push.
type Push uint8

// PushOf returns the push of the stick toward the direction, a direction past the eight wrapped
// into them, and no push for DirectionNone. The pushes are numbered from one, the left stick's
// before the right's, each in the order of geom.Direction. It panics with ErrUnknownStick for a
// stick that is none of the sticks.
func PushOf(stick Stick, direction geom.Direction) Push {
	if stick > StickRight {
		panic(errors.Wrap(ErrUnknownStick).WithField("stick", int(stick)))
	}
	if direction.IsNone() {
		return 0
	}

	return Push(int(stick)*pushDirections + int(direction.Turn(0)) + 1)
}

// Stick returns the stick of the push, the left one for no push.
func (p Push) Stick() Stick {
	return Stick((int(p) - 1) / pushDirections)
}

// Direction returns the direction of the push, and DirectionNone for no push.
func (p Push) Direction() geom.Direction {
	if p == 0 {
		return geom.DirectionNone
	}

	return geom.Direction((int(p) - 1) % pushDirections)
}

// String returns the stick and the direction of the push, such as "left Up", and "none" for no
// push.
func (p Push) String() string {
	if p == 0 {
		return "none"
	}

	return p.Stick().String() + " " + p.Direction().String()
}
