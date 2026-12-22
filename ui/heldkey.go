//engine:simulation

package ui

import (
	"github.com/gravitton/engine/clock"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	// repeatDelay is how many ticks a key is held before it repeats: 400 ms.
	repeatDelay = clock.TickRate * 2 / 5
	// repeatInterval is how many ticks a key held past the delay repeats after: 50 ms.
	repeatInterval = clock.TickRate / 20
)

// heldKey is the key the root repeats while it is held, pressed on the keyboard or standing for a
// button or a push of a gamepad, and how many ticks it has been held since it was pressed. The zero
// value holds no key.
type heldKey struct {
	key     input.Key
	gamepad int
	button  input.GamepadButton
	push    input.Push
	ticks   int
}

// isHeld reports whether the key is still held in the state, on its gamepad where it stands for a
// button.
func (h *heldKey) isHeld(state input.State) bool {
	if !h.button.IsNone() {
		return state.Gamepads[h.gamepad].Held.Contains(h.button)
	}
	if h.push != 0 {
		return state.Gamepads[h.gamepad].Pushes.Held.Contains(h.push)
	}

	return state.Keys.Held.Contains(h.key)
}

// tick counts one more tick held, and reports whether the key repeats in it.
func (h *heldKey) tick() bool {
	h.ticks++

	return h.ticks >= repeatDelay && (h.ticks-repeatDelay)%repeatInterval == 0
}

// gamepadKey is a button of a gamepad and the key the interface takes it for.
type gamepadKey struct {
	button input.GamepadButton
	key    input.Key
}

// gamepadKeys are the buttons of a gamepad the interface takes for keys: the directional pad for
// the arrows, and the south button for Enter.
var gamepadKeys = [...]gamepadKey{
	{input.GamepadButtonDpadUp, input.KeyArrowUp},
	{input.GamepadButtonDpadDown, input.KeyArrowDown},
	{input.GamepadButtonDpadLeft, input.KeyArrowLeft},
	{input.GamepadButtonDpadRight, input.KeyArrowRight},
	{input.GamepadButtonSouth, input.KeyEnter},
}

// pushKey is a push of a stick and the key the interface takes it for.
type pushKey struct {
	push input.Push
	key  input.Key
}

// pushKeys are the pushes of a stick the interface takes for keys: the left stick toward the four
// sides for the arrows.
var pushKeys = [...]pushKey{
	{input.PushOf(input.StickLeft, geom.DirectionUp), input.KeyArrowUp},
	{input.PushOf(input.StickLeft, geom.DirectionDown), input.KeyArrowDown},
	{input.PushOf(input.StickLeft, geom.DirectionLeft), input.KeyArrowLeft},
	{input.PushOf(input.StickLeft, geom.DirectionRight), input.KeyArrowRight},
}
