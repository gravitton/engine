package input_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

func TestState_Without(t *testing.T) {
	state := input.State{
		Keys: input.Buttons[input.Key]{Held: input.SetOf(input.KeySpace)},
		Gamepads: [input.MaxGamepads]input.Gamepad{{
			Connected: true,
			Buttons:   input.Buttons[input.GamepadButton]{Held: input.SetOf(input.GamepadButtonSouth)},
			Axes:      [input.GamepadAxisMax + 1]float64{0.5},
			Pushes:    input.Buttons[input.Push]{Held: input.SetOf(input.PushOf(input.StickLeft, geom.DirectionRight))},
		}},
		Text: input.Text{}.Add('a'),
		Last: input.DeviceGamepad,
		Mouse: input.Mouse{
			Buttons:   buttonsDown(input.MouseButtonLeft),
			Cursor:    geom.Pt(4.0, 2),
			PressedAt: geom.Pt(3.0, 1),
			Delta:     geom.Vec(1.0, 1),
			Wheel:     geom.Vec(0.0, 1),
			Travel:    [input.MouseButtonMax + 1]float64{0, 2},
		},
	}

	t.Run("takes the keys of the keyboard and the text they typed away", func(t *testing.T) {
		without := state.Without(input.SetOf(input.DeviceKeyboard))

		assert.Equal(t, without.Keys, input.Buttons[input.Key]{})
		assert.True(t, without.Text.IsEmpty())
		assert.Equal(t, without.Mouse, state.Mouse)
	})
	t.Run("takes the buttons and the wheel of the mouse away, and keeps where the cursor is", func(t *testing.T) {
		without := state.Without(input.SetOf(input.DeviceMouse))

		assert.Equal(t, without.Keys, state.Keys)
		assert.Equal(t, without.Mouse, input.Mouse{Cursor: geom.Pt(4.0, 2), Delta: geom.Vec(1.0, 1)})
	})
	t.Run("takes the buttons, the sticks and the triggers of every gamepad away, and keeps which are connected", func(t *testing.T) {
		without := state.Without(input.SetOf(input.DeviceGamepad))

		assert.Equal(t, without.Gamepads[0], input.Gamepad{Connected: true})
		assert.Equal(t, without.Gamepads[1], input.Gamepad{})
		assert.Equal(t, without.Keys, state.Keys)
	})
	t.Run("takes nothing for no devices", func(t *testing.T) {
		assert.Equal(t, state.Without(input.Set[input.Device]{}), state)
	})
	t.Run("takes the pushes of the sticks away with the gamepads", func(t *testing.T) {
		without := state.Without(input.SetOf(input.DeviceGamepad))

		assert.Equal(t, without.Gamepads[0].Pushes, input.Buttons[input.Push]{})
	})
	t.Run("keeps the device used last", func(t *testing.T) {
		without := state.Without(input.SetOf(input.DeviceKeyboard, input.DeviceMouse, input.DeviceGamepad))

		assert.Equal(t, without.Last, input.DeviceGamepad)
	})
	t.Run("keeps whether the window is unfocused", func(t *testing.T) {
		without := input.State{Unfocused: true}.Without(input.SetOf(input.DeviceKeyboard, input.DeviceMouse, input.DeviceGamepad))

		assert.True(t, without.Unfocused)
	})
}

func TestState_Below(t *testing.T) {
	held := input.State{Keys: input.Buttons[input.Key]{Held: input.SetOf(input.KeySpace, input.KeyA)}}
	var jump input.Bindings
	jump.BindKeys(1, input.KeySpace)

	t.Run("hides the sources the bindings bind", func(t *testing.T) {
		assert.Equal(t, held.Below(&jump).Keys.Held, input.SetOf(input.KeyA))
	})
	t.Run("hides the devices a claim takes", func(t *testing.T) {
		assert.Equal(t, held.Below(&input.Claim{Devices: input.SetOf(input.DeviceKeyboard)}).Keys, input.Buttons[input.Key]{})
	})
	t.Run("keeps the device used last through a claim of it", func(t *testing.T) {
		used := input.State{Last: input.DeviceKeyboard}

		assert.Equal(t, used.Below(&input.Claim{Devices: input.SetOf(input.DeviceKeyboard)}).Last, input.DeviceKeyboard)
	})
	t.Run("hides nothing for nil bindings or no level", func(t *testing.T) {
		var none *input.Bindings

		assert.Equal(t, held.Below(none, nil), held)
		assert.Equal(t, held.Below(), held)
	})
	for _, row := range []struct {
		name string
		keys []input.Key
	}{
		{"leaves the levels after what Next leaves them: a key the level above binds", []input.Key{input.KeySpace}},
		{"leaves the levels after what Next leaves them: a key it does not", []input.Key{input.KeyA}},
		{"leaves the levels after what Next leaves them: both", []input.Key{input.KeySpace, input.KeyA}},
	} {
		t.Run(row.name, func(t *testing.T) {
			var walk input.Bindings
			walk.BindKeys(2, row.keys...)

			together := input.Actions{}.Next(held, &jump, &walk).Held.Contains(2)
			apart := input.Actions{}.Next(held.Below(&jump), &walk).Held.Contains(2)
			assert.Equal(t, apart, together)
		})
	}
}

func TestButtons_HeldBefore(t *testing.T) {
	cases := []struct {
		name    string
		before  bool
		changes int
		held    bool
	}{
		{"leaves out a button up since the tick before", false, 0, false},
		{"holds a button down since the tick before", true, 0, true},
		{"leaves out a button pressed since", false, 1, false},
		{"holds a button released since", true, 1, true},
		{"leaves out a button tapped since", false, 2, false},
		{"holds a button released and pressed again since", true, 2, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, changed(input.KeyA, c.before, c.changes).HeldBefore().Contains(input.KeyA), c.held)
		})
	}
	t.Run("agrees with the actions held at the tick before", func(t *testing.T) {
		bindings := keyBindings(jump, input.KeySpace, input.KeyW)
		states := []input.State{held(), held(input.KeySpace), held(input.KeyW), held(input.KeySpace, input.KeyW)}
		for _, before := range states {
			for _, after := range states {
				for _, tapped := range []bool{false, true} {
					state := after
					state.Keys.Pressed = after.Keys.Held.Difference(before.Keys.Held)
					state.Keys.Released = before.Keys.Held.Difference(after.Keys.Held)
					if tapped {
						state.Keys.Pressed = state.Keys.Pressed.Add(input.KeyW)
						state.Keys.Released = state.Keys.Released.Add(input.KeyW)
					}
					first := input.Actions{}.Next(before, &bindings)
					second := first.Next(state, &bindings)
					assert.Equal(t, second.HeldBefore(), first.Held)
				}
			}
		}
	})
}

// changed returns the buttons of a tick after the key, held at the tick before or not, changed the
// given number of times since.
func changed(key input.Key, before bool, changes int) input.Buttons[input.Key] {
	var buttons input.Buttons[input.Key]
	if before {
		buttons.Held = input.SetOf(key)
	}
	for range changes {
		if buttons.Held.Contains(key) {
			buttons.Held = buttons.Held.Difference(input.SetOf(key))
			buttons.Released = buttons.Released.Add(key)
		} else {
			buttons.Held = buttons.Held.Add(key)
			buttons.Pressed = buttons.Pressed.Add(key)
		}
	}

	return buttons
}

func TestGamepad_Stick(t *testing.T) {
	pad := input.Gamepad{Axes: [input.GamepadAxisMax + 1]float64{0.5, -0.25, 1, 0.75}}

	assert.Equal(t, pad.Stick(input.StickLeft), geom.Vec(0.5, -0.25))
	assert.Equal(t, pad.Stick(input.StickRight), geom.Vec(1.0, 0.75))
	assert.Equal(t, pad.Stick(input.Stick(7)), geom.Vector[float64]{})
}

func TestGamepad_Pushed(t *testing.T) {
	for _, row := range []struct {
		name   string
		axes   [input.GamepadAxisMax + 1]float64
		pushes input.Set[input.Push]
	}{
		{"pushes nothing of a stick at rest", [input.GamepadAxisMax + 1]float64{}, input.Set[input.Push]{}},
		{"pushes a stick half way toward its side", [input.GamepadAxisMax + 1]float64{0.5}, input.SetOf(input.PushOf(input.StickLeft, geom.DirectionRight))},
		{"pushes nothing of a stick short of half way", [input.GamepadAxisMax + 1]float64{0.49}, input.Set[input.Push]{}},
		{"pushes a stick back toward its other side", [input.GamepadAxisMax + 1]float64{-0.7, 0.7}, input.SetOf(
			input.PushOf(input.StickLeft, geom.DirectionLeft),
			input.PushOf(input.StickLeft, geom.DirectionDownLeft),
			input.PushOf(input.StickLeft, geom.DirectionDown),
		)},
		{"pushes no diagonal of a stick short of half way across one side", [input.GamepadAxisMax + 1]float64{0.5, 0.49}, input.SetOf(input.PushOf(input.StickLeft, geom.DirectionRight))},
		{"pushes a stick between two sides toward both and the diagonal", [input.GamepadAxisMax + 1]float64{0, 0, 0.6, -0.6}, input.SetOf(
			input.PushOf(input.StickRight, geom.DirectionRight),
			input.PushOf(input.StickRight, geom.DirectionUpRight),
			input.PushOf(input.StickRight, geom.DirectionUp),
		)},
	} {
		t.Run(row.name, func(t *testing.T) {
			assert.Equal(t, input.Gamepad{Axes: row.axes}.Pushed(), row.pushes)
		})
	}
}
