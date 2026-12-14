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
// through the levels, the top one first: each hides every source it binds or claims, held or not,
// from the levels after it, and a nil level or Bindings binds nothing. An action is held while a
// source bound to it is held, pressed on the tick one is pressed while it was not held at the tick
// before, and released on the tick it stops being held. One pressed and released between two ticks
// is pressed and released, and not held.
func (a Actions) Next(state State, levels ...Level) Actions {
	var r reading
	for _, level := range levels {
		if level != nil {
			r, state = level.read(r, state)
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

// PressedWithin reports whether the action was pressed in the given number of ticks up to this
// one, this one included. A press is buffered for 255 ticks, so more ticks count as 255, and no
// ticks reports false.
func (a Actions) PressedWithin(action Action, ticks int) bool {
	return maxBuffered-int(a.buffered[action]) < min(ticks, maxBuffered)
}

// Level is what the actions of a tick are read through, the top level first: the Bindings of a
// scene, or a Claim of devices.
type Level interface {
	// read returns the reading with the sources the level binds read from the state, and the state
	// without the sources it binds or claims.
	read(r reading, state State) (reading, State)
}

// Claim is a level that binds nothing and takes devices from the levels after it.
type Claim struct {
	// Devices are the devices taken.
	Devices Set[Device]
}

// read returns the reading as it is, and the state without the devices of the claim.
func (c Claim) read(r reading, state State) (reading, State) {
	return r, state.Without(c.Devices)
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
