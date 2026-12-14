package input_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
)

// The actions the tests bind.
const (
	_ input.Action = iota
	jump
	fire
	pause
	back
	confirm
	alone
	shifted
	controlled
	shiftedControlled
)

func TestActions_Next(t *testing.T) {
	t.Run("presses an action on the tick its key is pressed, holds it and releases it", func(t *testing.T) {
		bindings := keyBindings(jump, input.KeySpace)
		ticks := next(&bindings, down(input.KeySpace), held(input.KeySpace), held())

		assert.Equal(t, ticks[0].Buttons, input.Buttons[input.Action]{Held: input.SetOf(jump), Pressed: input.SetOf(jump)})
		assert.Equal(t, ticks[1].Buttons, input.Buttons[input.Action]{Held: input.SetOf(jump)})
		assert.Equal(t, ticks[2].Buttons, input.Buttons[input.Action]{Released: input.SetOf(jump)})
	})
	t.Run("reads the mouse buttons beside the keys", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindKeys(jump, input.KeySpace)
		bindings.BindMouseButtons(fire, input.MouseButtonLeft)
		state := down(input.KeySpace)
		state.Mouse.Buttons = buttonsDown(input.MouseButtonLeft)

		actions := input.Actions{}.Next(state, &bindings)
		assert.Equal(t, actions.Held, input.SetOf(jump, fire))
	})
	t.Run("does not press an action again for a second source", func(t *testing.T) {
		bindings := keyBindings(jump, input.KeySpace, input.KeyW)
		both := held(input.KeySpace, input.KeyW)
		both.Keys.Pressed = input.SetOf(input.KeyW)
		ticks := next(&bindings, down(input.KeySpace), both)

		assert.True(t, ticks[1].Pressed.IsEmpty())
	})
	t.Run("keeps an action held from one source to another in the same tick", func(t *testing.T) {
		bindings := keyBindings(jump, input.KeySpace, input.KeyW)
		ticks := next(&bindings, down(input.KeySpace), down(input.KeyW))

		assert.Equal(t, ticks[1].Buttons, input.Buttons[input.Action]{Held: input.SetOf(jump)})
	})
	t.Run("presses and releases an action tapped between two ticks", func(t *testing.T) {
		bindings := keyBindings(jump, input.KeySpace)
		state := input.State{Keys: input.Buttons[input.Key]{Pressed: input.SetOf(input.KeySpace), Released: input.SetOf(input.KeySpace)}}

		actions := input.Actions{}.Next(state, &bindings)
		assert.Equal(t, actions.Buttons, input.Buttons[input.Action]{Pressed: input.SetOf(jump), Released: input.SetOf(jump)})
	})
	t.Run("makes every action of a source", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindKeys(jump, input.KeySpace)
		bindings.BindKeys(fire, input.KeySpace)

		actions := input.Actions{}.Next(down(input.KeySpace), &bindings)
		assert.Equal(t, actions.Held, input.SetOf(jump, fire))
	})
	t.Run("hides the sources a context binds from the contexts after it", func(t *testing.T) {
		var play, menu input.Bindings
		play.BindKeys(jump, input.KeySpace)
		play.BindKeys(pause, input.KeyEscape)
		play.BindMouseButtons(fire, input.MouseButtonLeft)
		menu.BindKeys(back, input.KeyEscape)
		menu.BindMouseButtons(confirm, input.MouseButtonLeft)
		state := down(input.KeySpace, input.KeyEscape)
		state.Mouse.Buttons = buttonsDown(input.MouseButtonLeft)

		actions := input.Actions{}.Next(state, &menu, &play)
		assert.Equal(t, actions.Held, input.SetOf(jump, back, confirm))
	})
	t.Run("hides a source a context binds while it is not held", func(t *testing.T) {
		var play, menu input.Bindings
		play.BindKeys(jump, input.KeySpace, input.KeyW)
		menu.BindKeys(back, input.KeySpace)

		actions := input.Actions{}.Next(held(input.KeySpace), &menu, &play)
		assert.Equal(t, actions.Held, input.SetOf(back))
	})
	t.Run("hides nothing from a context of the same source above it", func(t *testing.T) {
		var play, menu input.Bindings
		play.BindKeys(jump, input.KeySpace)
		menu.BindKeys(back, input.KeySpace)

		actions := input.Actions{}.Next(held(input.KeySpace), &play, &menu)
		assert.Equal(t, actions.Held, input.SetOf(jump))
	})
	t.Run("holds without pressing an action whose key was held before its context was read", func(t *testing.T) {
		play, menu := keyBindings(pause, input.KeyEscape), keyBindings(back, input.KeyEscape)
		first := input.Actions{}.Next(down(input.KeyEscape), &play)

		second := first.Next(held(input.KeyEscape), &menu)
		assert.Equal(t, second.Buttons, input.Buttons[input.Action]{Held: input.SetOf(back), Released: input.SetOf(pause)})
	})
	t.Run("hides the devices a claim takes from the levels after it", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindKeys(jump, input.KeySpace)
		bindings.BindMouseButtons(fire, input.MouseButtonLeft)
		state := down(input.KeySpace)
		state.Mouse.Buttons = buttonsDown(input.MouseButtonLeft)

		actions := input.Actions{}.Next(state, input.Claim{Devices: input.SetOf(input.DeviceMouse)}, &bindings)
		assert.Equal(t, actions.Held, input.SetOf(jump))
	})
	t.Run("reads the bindings above a claim", func(t *testing.T) {
		bindings := keyBindings(jump, input.KeySpace)

		actions := input.Actions{}.Next(down(input.KeySpace), &bindings, input.Claim{Devices: input.SetOf(input.DeviceKeyboard)})
		assert.Equal(t, actions.Held, input.SetOf(jump))
	})
	t.Run("reads nothing through no context or a nil one", func(t *testing.T) {
		assert.Equal(t, input.Actions{}.Next(down(input.KeySpace)), input.Actions{})
		assert.Equal(t, input.Actions{}.Next(down(input.KeySpace), nil), input.Actions{})
		assert.Equal(t, input.Actions{}.Next(down(input.KeySpace), (*input.Bindings)(nil)), input.Actions{})
	})
	t.Run("never holds and releases an action at once, and presses only what it holds or releases", func(t *testing.T) {
		bindings := keyBindings(jump, input.KeySpace, input.KeyW)
		states := []input.State{held(), held(input.KeySpace), held(input.KeyW), held(input.KeySpace, input.KeyW)}
		for _, before := range states {
			for _, after := range states {
				for _, tapped := range []bool{false, true} {
					state := after
					state.Keys.Pressed = after.Keys.Held.Difference(before.Keys.Held)
					if tapped {
						state.Keys.Pressed = state.Keys.Pressed.Add(input.KeyW)
						state.Keys.Released = state.Keys.Released.Add(input.KeyW)
					}
					actions := input.Actions{}.Next(before, &bindings).Next(state, &bindings)
					assert.Equal(t, actions.Held.Difference(actions.Released), actions.Held, "held and released: ")
					assert.True(t, actions.Pressed.Difference(actions.Held.Union(actions.Released)).IsEmpty(), "pressed alone: ")
				}
			}
		}
	})
	t.Run("allocates nothing", func(t *testing.T) {
		var play, menu input.Bindings
		play.BindKeys(jump, input.KeySpace, input.KeyW)
		play.BindMouseButtons(fire, input.MouseButtonLeft)
		play.BindModifiedKeys(shifted, input.ModifierShift, input.KeySpace)
		play.BindModifiedMouseButtons(controlled, input.ModifierControl, input.MouseButtonLeft)
		menu.BindKeys(back, input.KeyEscape)
		state := down(input.KeySpace, input.KeyEscape, input.KeyShiftLeft)

		assert.Allocates(t, func() {
			actionsSink = actionsSink.Next(state, &menu, &play)
		}, 0)
	})
}

func TestActions_PressedWithin(t *testing.T) {
	bindings := keyBindings(jump, input.KeySpace)
	pressed := input.Actions{}.Next(down(input.KeySpace), &bindings)
	later := func(ticks int) input.Actions {
		actions := pressed
		for range ticks {
			actions = actions.Next(held(), &bindings)
		}

		return actions
	}
	t.Run("reports a press of this tick for one tick", func(t *testing.T) {
		assert.True(t, pressed.PressedWithin(jump, 1))
		assert.False(t, later(1).PressedWithin(jump, 1))
	})
	t.Run("reports a press within the ticks, this one included", func(t *testing.T) {
		assert.True(t, later(3).PressedWithin(jump, 4))
		assert.False(t, later(4).PressedWithin(jump, 4))
	})
	t.Run("agrees with Pressed for one tick", func(t *testing.T) {
		for ticks := range 3 {
			actions := later(ticks)
			assert.Equal(t, actions.PressedWithin(jump, 1), actions.Pressed.Contains(jump))
		}
	})
	t.Run("buffers a press again when the action is pressed again", func(t *testing.T) {
		actions := later(10).Next(down(input.KeySpace), &bindings).Next(held(), &bindings)

		assert.True(t, actions.PressedWithin(jump, 2))
	})
	t.Run("buffers a press for 255 ticks at most", func(t *testing.T) {
		assert.True(t, later(254).PressedWithin(jump, 1000))
		assert.False(t, later(255).PressedWithin(jump, 1000))
	})
	t.Run("reports false for no ticks", func(t *testing.T) {
		assert.False(t, pressed.PressedWithin(jump, 0))
		assert.False(t, pressed.PressedWithin(jump, -1))
	})
	t.Run("reports false for an action never pressed", func(t *testing.T) {
		assert.False(t, input.Actions{}.PressedWithin(jump, 255))
		assert.False(t, pressed.PressedWithin(fire, 255))
	})
}

// next returns the actions of the ticks of the states, read through the bindings one after
// another from none.
func next(bindings *input.Bindings, states ...input.State) []input.Actions {
	var (
		actions input.Actions
		ticks   []input.Actions
	)
	for _, state := range states {
		actions = actions.Next(state, bindings)
		ticks = append(ticks, actions)
	}

	return ticks
}

// keyBindings returns the bindings of the keys to the action.
func keyBindings(action input.Action, keys ...input.Key) input.Bindings {
	var bindings input.Bindings
	bindings.BindKeys(action, keys...)

	return bindings
}

// held returns the state of the keys held since a tick before.
func held(keys ...input.Key) input.State {
	return input.State{Keys: input.Buttons[input.Key]{Held: input.SetOf(keys...)}}
}

// down returns the state of the keys pressed since the tick before and held.
func down(keys ...input.Key) input.State {
	set := input.SetOf(keys...)

	return input.State{Keys: input.Buttons[input.Key]{Held: set, Pressed: set}}
}

// buttonsDown returns the mouse buttons pressed since the tick before and held.
func buttonsDown(buttons ...input.MouseButton) input.Buttons[input.MouseButton] {
	set := input.SetOf(buttons...)

	return input.Buttons[input.MouseButton]{Held: set, Pressed: set}
}

// actionsSink keeps the result of a run measured for its allocations.
var actionsSink input.Actions
