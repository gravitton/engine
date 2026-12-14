// Package tracker turns the input of each display frame into the state of input of each tick.
package tracker

import (
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// Tracker turns the input of each display frame into the state of input of each tick. What happens
// between ticks, the buttons pressed and released, the cursor moved, the wheel scrolled and the
// text typed, adds up
// from Sample to Sample until Clear, so a frame that runs no tick loses none of it, and of several
// ticks in one frame only the first sees it. The zero value is ready to use, with nothing held
// before the first Sample, which the cursor does not move to.
type Tracker struct {
	state   input.State
	sampled bool
}

// Sample adds the input of a display frame to the state of the next tick, its cursor in points of
// the scale, pixels of the screen to a point.
func (t *Tracker) Sample(report *driver.Input, scale float64) {
	cursor := report.Cursor.Divide(scale)
	t.state.Keys = t.track(t.state.Keys, report.Keys)
	buttons := t.track(t.state.Mouse.Buttons, report.MouseButtons)
	if t.state.Mouse.Pressed.IsEmpty() && !buttons.Pressed.IsEmpty() {
		t.state.Mouse.PressedAt = t.pressedAt(cursor)
	}
	t.state.Mouse.Buttons = buttons
	if t.sampled {
		t.state.Mouse.Delta = t.state.Mouse.Delta.Add(cursor.Subtract(t.state.Mouse.Cursor))
	}
	t.state.Mouse.Cursor = cursor
	t.sampled = true
	t.state.Mouse.Wheel = t.state.Mouse.Wheel.Add(report.Wheel)
	for i, pad := range report.Gamepads {
		gamepad := &t.state.Gamepads[i]
		gamepad.Connected = pad.Connected
		gamepad.Buttons = t.track(gamepad.Buttons, pad.Buttons)
		gamepad.Axes = pad.Axes
	}
	t.state.Text = t.state.Text.Append(report.Text)
}

// pressedAt returns where the cursor was when a button went down in the frame of the cursor: where
// the frame before had it, since the frame sees the press together with the moves after it, or the
// cursor itself in the first frame.
func (t *Tracker) pressedAt(cursor geom.Point[float64]) geom.Point[float64] {
	if t.sampled {
		return t.state.Mouse.Cursor
	}

	return cursor
}

// State returns the state of input of the next tick.
func (t *Tracker) State() input.State {
	return t.state
}

// Clear clears what a tick has seen of the state: the buttons pressed and released and where, the
// cursor moved, the wheel scrolled and the text typed.
func (t *Tracker) Clear() {
	t.state.Keys = input.Buttons[input.Key]{Held: t.state.Keys.Held}
	t.state.Mouse.Buttons = input.Buttons[input.MouseButton]{Held: t.state.Mouse.Held}
	t.state.Mouse.PressedAt = geom.Point[float64]{}
	t.state.Mouse.Delta = geom.Vector[float64]{}
	t.state.Mouse.Wheel = geom.Vector[float64]{}
	for i := range t.state.Gamepads {
		t.state.Gamepads[i].Buttons = input.Buttons[input.GamepadButton]{Held: t.state.Gamepads[i].Held}
	}
	t.state.Text = input.Text{}
}

// track returns the buttons with those held now, adding the presses and releases since those it
// held before.
func (t *Tracker) track[E ~uint8](buttons input.Buttons[E], held input.Set[E]) input.Buttons[E] {
	return input.Buttons[E]{
		Held:     held,
		Pressed:  buttons.Pressed.Union(held.Difference(buttons.Held)),
		Released: buttons.Released.Union(buttons.Held.Difference(held)),
	}
}
