package input_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/errors/errorstest"
	geom "github.com/gravitton/geometry"
)

func TestBindings_BindKeys(t *testing.T) {
	t.Run("holds the action while any of the keys is held", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindKeys(jump, input.KeySpace, input.KeyW)

		for _, key := range []input.Key{input.KeySpace, input.KeyW} {
			assert.Equal(t, input.Actions{}.Next(held(key), &bindings).Held, input.SetOf(jump))
		}
		assert.True(t, input.Actions{}.Next(held(input.KeyA), &bindings).Held.IsEmpty())
	})
	t.Run("adds to the keys bound before", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindKeys(jump, input.KeySpace)
		bindings.BindKeys(jump, input.KeyW)

		assert.Equal(t, input.Actions{}.Next(held(input.KeySpace), &bindings).Held, input.SetOf(jump))
	})
	t.Run("binds nothing for none", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindKeys(input.ActionNone, input.KeySpace)
		bindings.BindKeys(jump, input.KeyNone)

		assert.Equal(t, input.Actions{}.Next(held(input.KeySpace, input.KeyNone), &bindings), input.Actions{})
	})
}

func TestBindings_BindModifiedKeys(t *testing.T) {
	t.Run("holds the action while a key is held with every modifier, by either of its keys", func(t *testing.T) {
		cases := []struct {
			name     string
			modifier input.Modifiers
			left     input.Key
			right    input.Key
		}{
			{"shift", input.ModifierShift, input.KeyShiftLeft, input.KeyShiftRight},
			{"control", input.ModifierControl, input.KeyControlLeft, input.KeyControlRight},
			{"alt", input.ModifierAlt, input.KeyAltLeft, input.KeyAltRight},
			{"meta", input.ModifierMeta, input.KeyMetaLeft, input.KeyMetaRight},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				var bindings input.Bindings
				bindings.BindModifiedKeys(fire, c.modifier, input.KeyDigit1, input.KeyDigit2)

				for _, modifier := range []input.Key{c.left, c.right} {
					for _, key := range []input.Key{input.KeyDigit1, input.KeyDigit2} {
						assert.Equal(t, input.Actions{}.Next(held(modifier, key), &bindings).Held, input.SetOf(fire))
					}
				}
				assert.True(t, input.Actions{}.Next(held(input.KeyDigit1), &bindings).Held.IsEmpty())
				assert.True(t, input.Actions{}.Next(held(c.left), &bindings).Held.IsEmpty())
			})
		}
	})
	t.Run("holds nothing while one of the modifiers is not held", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindModifiedKeys(shiftedControlled, input.ModifierShift|input.ModifierControl, input.KeyDigit1)

		assert.True(t, input.Actions{}.Next(held(input.KeyShiftLeft, input.KeyDigit1), &bindings).Held.IsEmpty())
		assert.Equal(t, input.Actions{}.Next(held(input.KeyShiftLeft, input.KeyControlRight, input.KeyDigit1), &bindings).Held, input.SetOf(shiftedControlled))
	})
	t.Run("makes only the actions of the bindings of a key with the most modifiers held", func(t *testing.T) {
		bindings := modifiedBindings()
		cases := []struct {
			name    string
			state   input.State
			actions input.Set[input.Action]
		}{
			{"alone with none held", held(input.KeyDigit1), input.SetOf(alone)},
			{"shifted with shift held", held(input.KeyShiftLeft, input.KeyDigit1), input.SetOf(shifted)},
			{"both with both held", held(input.KeyShiftLeft, input.KeyControlLeft, input.KeyDigit1), input.SetOf(shiftedControlled)},
			{"alone with a modifier no binding takes held", held(input.KeyAltLeft, input.KeyDigit1), input.SetOf(alone)},
			{"shifted with a modifier no binding takes held beside shift", held(input.KeyShiftLeft, input.KeyAltLeft, input.KeyDigit1), input.SetOf(shifted)},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				assert.Equal(t, input.Actions{}.Next(c.state, &bindings).Held, c.actions)
			})
		}
	})
	t.Run("makes every action of the bindings of a key with as many modifiers held", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindKeys(alone, input.KeyDigit1)
		bindings.BindModifiedKeys(shifted, input.ModifierShift, input.KeyDigit1)
		bindings.BindModifiedKeys(controlled, input.ModifierControl, input.KeyDigit1)

		actions := input.Actions{}.Next(held(input.KeyShiftLeft, input.KeyControlLeft, input.KeyDigit1), &bindings)
		assert.Equal(t, actions.Held, input.SetOf(shifted, controlled))
	})
	t.Run("leaves the bindings of other keys to their own modifiers", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindKeys(alone, input.KeyDigit1)
		bindings.BindModifiedKeys(shifted, input.ModifierShift, input.KeyDigit2)

		actions := input.Actions{}.Next(held(input.KeyShiftLeft, input.KeyDigit1, input.KeyDigit2), &bindings)
		assert.Equal(t, actions.Held, input.SetOf(alone, shifted))
	})
	t.Run("presses the action on the tick its key is pressed with the modifiers held", func(t *testing.T) {
		bindings := modifiedBindings()
		state := down(input.KeyDigit1)
		state.Keys.Held = state.Keys.Held.Add(input.KeyShiftLeft)
		ticks := next(&bindings, held(input.KeyShiftLeft), state)

		assert.Equal(t, ticks[1].Buttons, input.Buttons[input.Action]{Held: input.SetOf(shifted), Pressed: input.SetOf(shifted)})
	})
	t.Run("holds without pressing the action of a modifier pressed while its key is held", func(t *testing.T) {
		bindings := modifiedBindings()
		state := down(input.KeyShiftLeft)
		state.Keys.Held = state.Keys.Held.Add(input.KeyDigit1)
		ticks := next(&bindings, down(input.KeyDigit1), state, held(input.KeyDigit1))

		assert.Equal(t, ticks[1].Buttons, input.Buttons[input.Action]{Held: input.SetOf(shifted), Released: input.SetOf(alone)})
		assert.Equal(t, ticks[2].Buttons, input.Buttons[input.Action]{Held: input.SetOf(alone), Released: input.SetOf(shifted)})
	})
	t.Run("agrees with BindKeys for no modifiers", func(t *testing.T) {
		var modified input.Bindings
		modified.BindModifiedKeys(jump, 0, input.KeySpace)
		bindings := keyBindings(jump, input.KeySpace)

		for _, state := range []input.State{held(), down(input.KeySpace), held(input.KeyShiftLeft, input.KeySpace)} {
			assert.Equal(t, input.Actions{}.Next(state, &modified), input.Actions{}.Next(state, &bindings))
		}
	})
	t.Run("hides the keys of the modifiers from the contexts after it", func(t *testing.T) {
		var play, menu input.Bindings
		play.BindKeys(alone, input.KeyShiftLeft, input.KeyShiftRight, input.KeyControlLeft)
		menu.BindModifiedKeys(shifted, input.ModifierShift, input.KeyDigit1)

		assert.True(t, input.Actions{}.Next(held(input.KeyShiftLeft), &menu, &play).Held.IsEmpty())
		assert.True(t, input.Actions{}.Next(held(input.KeyShiftRight), &menu, &play).Held.IsEmpty())
		assert.Equal(t, input.Actions{}.Next(held(input.KeyControlLeft), &menu, &play).Held, input.SetOf(alone))
	})
	t.Run("reads no modifier a context before it hides", func(t *testing.T) {
		var play, menu input.Bindings
		play.BindKeys(alone, input.KeyDigit1)
		play.BindModifiedKeys(shifted, input.ModifierShift, input.KeyDigit1)
		menu.BindKeys(back, input.KeyShiftLeft)

		actions := input.Actions{}.Next(held(input.KeyShiftLeft, input.KeyDigit1), &menu, &play)
		assert.Equal(t, actions.Held, input.SetOf(back, alone))
	})
	t.Run("panics for an unknown modifier", func(t *testing.T) {
		var bindings input.Bindings

		errorstest.AssertPanicsWith(t, func() {
			bindings.BindModifiedKeys(shifted, input.ModifierMeta<<1, input.KeyDigit1)
		}, input.ErrUnknownModifier, map[string]any{"modifiers": uint8(input.ModifierMeta << 1)})
	})
}

func TestBindings_BindMouse(t *testing.T) {
	t.Run("holds the action while any of the buttons is held", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindMouse(fire, input.MouseButtonLeft, input.MouseButtonRight)

		for _, button := range []input.MouseButton{input.MouseButtonLeft, input.MouseButtonRight} {
			state := input.State{Mouse: input.Mouse{Buttons: buttonsDown(button)}}
			assert.Equal(t, input.Actions{}.Next(state, &bindings).Held, input.SetOf(fire))
		}
	})
	t.Run("reads no key of the same number", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindMouse(fire, input.MouseButtonLeft)

		assert.True(t, input.Actions{}.Next(held(input.Key(input.MouseButtonLeft)), &bindings).Held.IsEmpty())
	})
}

func TestBindings_BindModifiedMouse(t *testing.T) {
	var bindings input.Bindings
	bindings.BindMouse(alone, input.MouseButtonLeft)
	bindings.BindModifiedMouse(controlled, input.ModifierControl, input.MouseButtonLeft, input.MouseButtonRight)
	clicked := func(button input.MouseButton, keys ...input.Key) input.State {
		state := held(keys...)
		state.Mouse.Buttons = buttonsDown(button)

		return state
	}
	t.Run("holds the action while a button is held with every modifier", func(t *testing.T) {
		for _, button := range []input.MouseButton{input.MouseButtonLeft, input.MouseButtonRight} {
			assert.Equal(t, input.Actions{}.Next(clicked(button, input.KeyControlRight), &bindings).Held, input.SetOf(controlled))
		}
		assert.True(t, input.Actions{}.Next(clicked(input.MouseButtonRight), &bindings).Held.IsEmpty())
	})
	t.Run("makes only the actions of the bindings of a button with the most modifiers held", func(t *testing.T) {
		assert.Equal(t, input.Actions{}.Next(clicked(input.MouseButtonLeft), &bindings).Held, input.SetOf(alone))
		assert.Equal(t, input.Actions{}.Next(clicked(input.MouseButtonLeft, input.KeyControlLeft), &bindings).Held, input.SetOf(controlled))
	})
	t.Run("agrees with BindMouse for no modifiers", func(t *testing.T) {
		var modified, plain input.Bindings
		modified.BindModifiedMouse(fire, 0, input.MouseButtonLeft)
		plain.BindMouse(fire, input.MouseButtonLeft)

		for _, state := range []input.State{held(), clicked(input.MouseButtonLeft), clicked(input.MouseButtonLeft, input.KeyShiftLeft)} {
			assert.Equal(t, input.Actions{}.Next(state, &modified), input.Actions{}.Next(state, &plain))
		}
	})
	t.Run("hides the keys of the modifiers from the contexts after it", func(t *testing.T) {
		play := keyBindings(jump, input.KeyControlLeft)

		assert.True(t, input.Actions{}.Next(held(input.KeyControlLeft), &bindings, &play).Held.IsEmpty())
	})
	t.Run("panics for an unknown modifier", func(t *testing.T) {
		var bindings input.Bindings

		errorstest.AssertPanicsWith(t, func() {
			bindings.BindModifiedMouse(controlled, input.ModifierMeta<<1, input.MouseButtonLeft)
		}, input.ErrUnknownModifier, map[string]any{"modifiers": uint8(input.ModifierMeta << 1)})
	})
}

func TestBindings_BindGamepad(t *testing.T) {
	t.Run("holds the action while any of the buttons is held on any gamepad", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindGamepad(jump, input.GamepadButtonSouth, input.GamepadButtonEast)

		for place, button := range []input.GamepadButton{input.GamepadButtonSouth, input.GamepadButtonEast} {
			var state input.State
			state.Gamepads[place+1] = input.Gamepad{Connected: true, Buttons: input.Buttons[input.GamepadButton]{Held: input.SetOf(button)}}
			assert.Equal(t, input.Actions{}.Next(state, &bindings).Held, input.SetOf(jump))
		}
	})
	t.Run("hides the buttons it binds from the bindings after it", func(t *testing.T) {
		var menu, play input.Bindings
		menu.BindGamepad(confirm, input.GamepadButtonSouth)
		play.BindGamepad(jump, input.GamepadButtonSouth)
		var state input.State
		state.Gamepads[0] = input.Gamepad{Connected: true, Buttons: input.Buttons[input.GamepadButton]{Held: input.SetOf(input.GamepadButtonSouth)}}

		assert.Equal(t, input.Actions{}.Next(state, &menu, &play).Held, input.SetOf(confirm))
	})
}

func TestBindings_BindStick(t *testing.T) {
	pushed := func(pushes input.Buttons[input.Push]) input.State {
		var state input.State
		state.Gamepads[1] = input.Gamepad{Connected: true, Pushes: pushes}

		return state
	}
	right := input.PushOf(input.StickLeft, geom.DirectionRight)

	t.Run("holds the action while the stick is pushed toward the direction, and presses it as it crosses there", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindStick(jump, input.StickLeft, geom.DirectionRight)

		actions := input.Actions{}.Next(pushed(input.Buttons[input.Push]{Held: input.SetOf(right), Pressed: input.SetOf(right)}), &bindings)
		assert.Equal(t, actions.Held, input.SetOf(jump))
		assert.Equal(t, actions.Pressed, input.SetOf(jump))
	})
	t.Run("binds nothing of no direction", func(t *testing.T) {
		var bindings input.Bindings
		bindings.BindStick(jump, input.StickLeft, geom.DirectionNone)

		assert.True(t, input.Actions{}.Next(pushed(input.Buttons[input.Push]{Held: input.SetOf(right)}), &bindings).Held.IsEmpty())
	})
	t.Run("hides the pushes it binds from the bindings after it", func(t *testing.T) {
		var menu, play input.Bindings
		menu.BindStick(confirm, input.StickLeft, geom.DirectionRight)
		play.BindStick(jump, input.StickLeft, geom.DirectionRight)

		assert.Equal(t, input.Actions{}.Next(pushed(input.Buttons[input.Push]{Held: input.SetOf(right)}), &menu, &play).Held, input.SetOf(confirm))
	})
	t.Run("panics with ErrUnknownStick for a stick that is none of the sticks, of any direction", func(t *testing.T) {
		var bindings input.Bindings
		errorstest.AssertPanicsWith(t, func() {
			bindings.BindStick(jump, input.Stick(2), geom.DirectionNone)
		}, input.ErrUnknownStick, map[string]any{"stick": 2})
	})
}

// modifiedBindings returns the bindings of one key alone, with Shift and with Shift and Control.
func modifiedBindings() input.Bindings {
	var bindings input.Bindings
	bindings.BindKeys(alone, input.KeyDigit1)
	bindings.BindModifiedKeys(shifted, input.ModifierShift, input.KeyDigit1)
	bindings.BindModifiedKeys(shiftedControlled, input.ModifierShift|input.ModifierControl, input.KeyDigit1)

	return bindings
}
