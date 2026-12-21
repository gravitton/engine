// Package tracker turns the input of each display frame into the state of input of each tick.
package tracker

import (
	"math"

	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

const (
	// deadZone is how far a stick lies from its center, or a trigger from its rest, while it reads
	// as left alone.
	deadZone = 0.125
	// fullZone is how far a stick or a trigger lies past which it reads as pushed all the way.
	fullZone = 0.925
	// axisSteps is how many steps of an axis make one, so the state of a tick holds the same few
	// values on every machine and a replay records as few changes.
	axisSteps = 128
)

// Tracker turns the input of each display frame into the state of input of each tick. What happens
// between ticks, the buttons pressed and released, the cursor moved, the wheel scrolled and the
// text typed, adds up from Sample to Sample until Clear, so a frame that runs no tick loses none of
// it, and of several ticks in one frame only the first sees it. A stick reads as centered within a
// radial dead zone and as pushed all the way past a full zone near its edge, its length rescaled
// from the one to the other along its direction, a trigger alike, every axis held to its range and
// in steps of 1/128 toward zero. The zero value is ready to use, with nothing held before the first
// Sample, which the cursor does not move to.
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
		gamepad.Axes = t.axes(pad.Axes)
	}
	t.state.Text = t.state.Text.Append(report.Text)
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

// pressedAt returns where the cursor was when a button went down in the frame of the cursor: where
// the frame before had it, since the frame sees the press together with the moves after it, or the
// cursor itself in the first frame.
func (t *Tracker) pressedAt(cursor geom.Point[float64]) geom.Point[float64] {
	if t.sampled {
		return t.state.Mouse.Cursor
	}

	return cursor
}

// axes returns the axes as the state holds them: each stick through its dead zone, each trigger
// through its own, and every axis in steps.
func (t *Tracker) axes(raw [input.GamepadAxisMax + 1]float64) [input.GamepadAxisMax + 1]float64 {
	var axes [input.GamepadAxisMax + 1]float64
	leftX, leftY := t.stick(raw[input.GamepadAxisLeftX], raw[input.GamepadAxisLeftY])
	rightX, rightY := t.stick(raw[input.GamepadAxisRightX], raw[input.GamepadAxisRightY])
	axes[input.GamepadAxisLeftX], axes[input.GamepadAxisLeftY] = leftX, leftY
	axes[input.GamepadAxisRightX], axes[input.GamepadAxisRightY] = rightX, rightY
	axes[input.GamepadAxisLeftTrigger] = t.trigger(raw[input.GamepadAxisLeftTrigger])
	axes[input.GamepadAxisRightTrigger] = t.trigger(raw[input.GamepadAxisRightTrigger])

	return axes
}

// stick returns the stick of the axes, each held to its range, rescaled along its direction:
// centered within the dead zone and of length one past the full zone, NaN read as centered. Its
// length is a sum of products each rounded, the same on every architecture.
func (t *Tracker) stick(x, y float64) (float64, float64) {
	x, y = min(max(x, -1), 1), min(max(y, -1), 1)
	length := math.Sqrt(float64(x*x) + float64(y*y))
	if length <= deadZone || math.IsNaN(length) {
		return 0, 0
	}

	zone := t.zone(length)

	return t.step(float64(x / length * zone)), t.step(float64(y / length * zone))
}

// trigger returns the trigger rescaled, let go within the dead zone and pulled in past the full
// zone, NaN read as let go.
func (t *Tracker) trigger(pull float64) float64 {
	if pull <= deadZone || math.IsNaN(pull) {
		return 0
	}

	return t.step(t.zone(pull))
}

// zone returns the distance past the dead zone as a part of the way to the full zone, at most one.
func (t *Tracker) zone(distance float64) float64 {
	return min((distance-deadZone)/(fullZone-deadZone), 1)
}

// step returns the value in steps of an axis toward zero, so a stick stepped stays within the
// length it had, and a zero step positive.
func (t *Tracker) step(value float64) float64 {
	stepped := math.Trunc(float64(value*axisSteps)) / axisSteps
	if stepped == 0 {
		return 0
	}

	return stepped
}
