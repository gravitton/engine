//engine:simulation

package input

import "math"

// maxBuffered is the most ticks a press stays buffered for, the most a counter of a pressBuffer
// holds.
const maxBuffered = math.MaxUint8

// Actions is the state of the actions at a tick: which are held, pressed and released, read from
// the state of input through the bindings of the contexts, and the presses buffered over the
// ticks before. The zero value is nothing held, pressed, released or buffered.
type Actions struct {
	Buttons[Action]

	buffered pressBuffer
}

// Next returns the actions of the tick after these, read from the state of input of that tick
// through the contexts, the top one first: each context hides every source it binds, held or not,
// from the contexts after it, and a nil context binds nothing. An action is held while a source
// bound to it is held, pressed on the tick one is pressed while it was not held at the tick
// before, and released on the tick it stops being held. One pressed and released between two
// ticks is pressed and released, and not held.
func (a Actions) Next(state State, contexts ...*Bindings) Actions {
	var r reading
	for _, bindings := range contexts {
		if bindings != nil {
			r, state = bindings.read(r, state)
		}
	}

	pressed := r.pressed.Difference(a.Held)

	return Actions{
		Held:     r.held,
		Pressed:  pressed,
		Released: a.Held.Union(pressed).Difference(r.held),
		buffered: a.buffered.after(pressed),
	}
}

// Axis returns the axis of the two actions held: minus one while only negative is held, one
// while only positive is, and zero while both or neither are.
func (a Actions) Axis(negative, positive Action) float64 {
	axis := 0.0
	if a.Held.Contains(negative) {
		axis--
	}
	if a.Held.Contains(positive) {
		axis++
	}

	return axis
}

// PressedWithin reports whether the action was pressed in the given number of ticks up to this
// one, this one included. A press is buffered for 255 ticks, so more ticks count as 255, and no
// ticks reports false.
func (a Actions) PressedWithin(action Action, ticks int) bool {
	return maxBuffered-int(a.buffered[action]) < min(ticks, maxBuffered)
}

// Action is an action of a game, such as a jump or a confirm, made by the sources its bindings
// bind to it. A game numbers its own from one, since the zero value is ActionNone:
//
//	const (
//		_ input.Action = iota
//		Jump
//		Pause
//	)
type Action uint8

// ActionNone is the absence of an action, which no source makes.
const ActionNone Action = 0

// pressBuffer is how many more ticks each action stays buffered for, maxBuffered at the tick it is
// pressed and zero once its press is no longer buffered.
type pressBuffer [math.MaxUint8 + 1]uint8

// after returns the buffer a tick later, the pressed actions buffered anew.
func (b pressBuffer) after(pressed Set[Action]) pressBuffer {
	for i := range b {
		if pressed.Contains(Action(i)) {
			b[i] = maxBuffered
		} else if b[i] > 0 {
			b[i]--
		}
	}

	return b
}
