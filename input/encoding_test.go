package input_test

import (
	"math"
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/internal/errorstest"
	geom "github.com/gravitton/geometry"
)

func TestState_AppendBinary(t *testing.T) {
	t.Run("appends to the bytes given", func(t *testing.T) {
		data, err := input.State{}.AppendBinary([]byte{7})

		assert.NoError(t, err)
		assert.Equal(t, data[0], byte(7))
		assert.Length(t, data, 110)
	})
	t.Run("encodes the keys and the buttons a bit each and the numbers little-endian", func(t *testing.T) {
		state := input.State{
			Keys:  input.Buttons[input.Key]{Held: input.SetOf(input.KeyA)},
			Mouse: input.Mouse{Buttons: input.Buttons[input.MouseButton]{Released: input.SetOf(input.MouseButtonLeft)}, Cursor: geom.Pt(1.0, 0), PressedAt: geom.Pt(0, 2.0)},
		}
		data, _ := state.AppendBinary(nil)

		want := make([]byte, 109)
		want[0] = 1 << input.KeyA
		want[44] = 1 << input.MouseButtonLeft
		want[51], want[52] = 0xf0, 0x3f
		want[76] = 0x40
		assert.Equal(t, data, want)
	})
	t.Run("is the same length for every state", func(t *testing.T) {
		empty, _ := input.State{}.AppendBinary(nil)
		full, _ := everything().AppendBinary(nil)

		assert.Length(t, full, len(empty))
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
				return data[:108]
			}, map[string]any{"reason": "of another length", "size": 108}},
			{"more bytes", func(data []byte) []byte {
				return append(data, 0)
			}, map[string]any{"reason": "of another length", "size": 110}},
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

// everything returns a state of every key and button held, pressed and released, a negative zero
// and a NaN among its numbers.
func everything() input.State {
	allKeys, allButtons := input.Keys(), input.MouseButtons()
	keys, buttons := input.SetOf(allKeys[:]...), input.SetOf(allButtons[:]...)

	return input.State{
		Keys: input.Buttons[input.Key]{Held: keys, Pressed: keys, Released: keys},
		Mouse: input.Mouse{
			Buttons:   input.Buttons[input.MouseButton]{Held: buttons, Pressed: buttons, Released: buttons},
			Cursor:    geom.Pt(math.Copysign(0, -1), 12.5),
			PressedAt: geom.Pt(7.5, -2.0),
			Delta:     geom.Vec(-3.0, 4),
			Wheel:     geom.Vec(0.25, math.NaN()),
		},
	}
}
