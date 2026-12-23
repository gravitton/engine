package input_test

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/errors/errorstest"
	geom "github.com/gravitton/geometry"
)

func TestState_AppendBinary(t *testing.T) {
	t.Run("appends to the bytes given", func(t *testing.T) {
		data, err := input.State{}.AppendBinary([]byte{7})

		assert.NoError(t, err)
		assert.Equal(t, data[0], byte(7))
		assert.Length(t, data, 544)
	})
	t.Run("encodes the keys and the buttons a bit each, the numbers little-endian and the device last", func(t *testing.T) {
		state := input.State{
			Last:  input.DeviceMouse,
			Keys:  input.Buttons[input.Key]{Held: input.SetOf(input.KeyA)},
			Mouse: input.Mouse{Buttons: input.Buttons[input.MouseButton]{Released: input.SetOf(input.MouseButtonLeft)}, Cursor: geom.Pt(1.0, 0), PressedAt: geom.Pt(0, 2.0)},
		}
		data, _ := state.AppendBinary(nil)

		want := make([]byte, 543)
		want[0] = 1 << input.KeyA
		want[44] = 1 << input.MouseButtonLeft
		want[51], want[52] = 0xf0, 0x3f
		want[76] = 0x40
		want[542] = byte(input.DeviceMouse)
		assert.Equal(t, data, want)
	})
	t.Run("encodes the window unfocused in the top bit of the device", func(t *testing.T) {
		data, _ := input.State{Last: input.DeviceMouse, Unfocused: true}.AppendBinary(nil)

		assert.Equal(t, data[542], byte(input.DeviceMouse)|0x80)
	})
	t.Run("is StateSize long for every state", func(t *testing.T) {
		empty, _ := input.State{}.AppendBinary(nil)
		full, _ := everything().AppendBinary(nil)

		assert.Length(t, empty, input.StateSize)
		assert.Length(t, full, input.StateSize)
	})
}

func TestState_UnmarshalBinary(t *testing.T) {
	t.Run("reads back the state appended, bit for bit", func(t *testing.T) {
		state := everything()
		data, _ := state.AppendBinary(nil)

		var read input.State
		assert.NoError(t, read.UnmarshalBinary(data))
		assert.Equal(t, read.Keys, state.Keys)
		assert.Equal(t, read.Mouse.Buttons, state.Mouse.Buttons)
		assert.Equal(t, math.Float64bits(read.Mouse.Cursor.X), math.Float64bits(state.Mouse.Cursor.X))
		assert.Equal(t, read.Mouse.PressedAt, state.Mouse.PressedAt)
		assert.True(t, math.IsNaN(read.Mouse.Wheel.Y))
		assert.Equal(t, read.Gamepads[1].Buttons, state.Gamepads[1].Buttons)
		assert.Equal(t, read.Gamepads[2].Axes, state.Gamepads[2].Axes)
		assert.False(t, read.Gamepads[3].Connected)
		assert.Equal(t, read.Text.String(), state.Text.String())
		assert.True(t, read.Unfocused)
		assert.Equal(t, read.Last, state.Last)
		again, _ := read.AppendBinary(nil)
		assert.Equal(t, again, data)
	})
	t.Run("fails with ErrNotState for bytes it could not have appended, leaving the state as it was", func(t *testing.T) {
		cases := []struct {
			name   string
			change func(data []byte) []byte
			fields map[string]any
		}{
			{"fewer bytes", func(data []byte) []byte {
				return data[:542]
			}, map[string]any{"reason": "of another length", "size": 542}},
			{"more bytes", func(data []byte) []byte {
				return append(data, 0)
			}, map[string]any{"reason": "of another length", "size": 544}},
			{"the none of the keys", func(data []byte) []byte {
				data[14] |= 1
				return data
			}, map[string]any{"reason": "a key or a button that is none"}},
			{"a key beyond the last", func(data []byte) []byte {
				data[41] |= 0x80
				return data
			}, map[string]any{"reason": "a key or a button that is none"}},
			{"a mouse button beyond the last", func(data []byte) []byte {
				data[42] |= 0x40
				return data
			}, map[string]any{"reason": "a key or a button that is none"}},
			{"a gamepad neither connected nor not", func(data []byte) []byte {
				data[157] = 2
				return data
			}, map[string]any{"reason": "a gamepad of an unknown button or connection"}},
			{"the none of the buttons of a gamepad", func(data []byte) []byte {
				data[158] |= 1
				return data
			}, map[string]any{"reason": "a gamepad of an unknown button or connection"}},
			{"the none of the pushes", func(data []byte) []byte {
				data[157+1+3*3+6*8] |= 1
				return data
			}, map[string]any{"reason": "a gamepad of an unknown button or connection"}},
			{"a push beyond the last", func(data []byte) []byte {
				data[157+1+3*3+6*8+2] |= 0x80
				return data
			}, map[string]any{"reason": "a gamepad of an unknown button or connection"}},
			{"a text of more runes than it holds", func(data []byte) []byte {
				data[413] = input.MaxText + 1
				return data
			}, map[string]any{"reason": "a text of more runes than it holds"}},
			{"a device used last that is none of the devices", func(data []byte) []byte {
				data[len(data)-1] = byte(input.DeviceGamepad) + 1
				return data
			}, map[string]any{"reason": "an unknown device"}},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				data, _ := input.State{}.AppendBinary(nil)
				state := everything()

				err := state.UnmarshalBinary(c.change(data))
				assert.ErrorIs(t, err, input.ErrNotState)
				assert.Equal(t, err.Error(), "input: not a state of input")
				errorstest.AssertFields(t, err, c.fields)
				assert.Equal(t, state.Keys, everything().Keys)
			})
		}
	})
}

func FuzzState_UnmarshalBinary(f *testing.F) {
	whole, _ := everything().AppendBinary(nil)
	f.Add(whole)
	f.Add(whole[:10])
	f.Fuzz(func(t *testing.T, data []byte) {
		var state input.State
		if err := state.UnmarshalBinary(data); err != nil {
			assert.Equal(t, state, input.State{})
			return
		}

		again, _ := state.AppendBinary(nil)
		assert.Equal(t, again, data)
	})
}

// everything returns a state of every key and button held, pressed and released, three gamepads
// connected of every button and their axes set, a negative zero and a NaN among its numbers, and a
// text of every rune it holds room for.
func everything() input.State {
	allKeys, allButtons, allPadButtons := input.Keys(), input.MouseButtons(), input.GamepadButtons()
	var pushes input.Set[input.Push]
	for push := range input.PushMax {
		pushes = pushes.Add(push + 1)
	}
	keys, buttons, padButtons := input.SetOf(allKeys[:]...), input.SetOf(allButtons[:]...), input.SetOf(allPadButtons[:]...)
	text := input.Text{}
	for i := range input.MaxText {
		text = text.Add(rune('a' + i%26))
	}
	pad := input.Gamepad{
		Connected: true,
		Buttons:   input.Buttons[input.GamepadButton]{Held: padButtons, Pressed: padButtons, Released: padButtons},
		Axes:      [input.GamepadAxisMax + 1]float64{-1, 1, 0.5, -0.25, 0, 1},
		Pushes:    input.Buttons[input.Push]{Held: pushes, Pressed: pushes, Released: pushes},
	}

	return input.State{
		Last:      input.DeviceGamepad,
		Unfocused: true,
		Gamepads:  [input.MaxGamepads]input.Gamepad{pad, pad, pad},
		Text:      text,
		Keys:      input.Buttons[input.Key]{Held: keys, Pressed: keys, Released: keys},
		Mouse: input.Mouse{
			Buttons:   input.Buttons[input.MouseButton]{Held: buttons, Pressed: buttons, Released: buttons},
			Cursor:    geom.Pt(math.Copysign(0, -1), 12.5),
			PressedAt: geom.Pt(7.5, -2.0),
			Delta:     geom.Vec(-3.0, 4),
			Wheel:     geom.Vec(0.25, math.NaN()),
			Travel:    [input.MouseButtonMax + 1]float64{0, 3.5, 0, 12},
		},
	}
}
