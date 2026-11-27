package input_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
)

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
