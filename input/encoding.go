package input

import (
	"encoding/binary"
	"math"

	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

// StateSize is how many bytes AppendBinary appends for a state, whatever it holds.
const StateSize = stateBytes

const (
	// keyBytes and mouseButtonBytes are the bytes a set of keys and of mouse buttons is encoded in.
	keyBytes         = (int(KeyMax+1) + 7) / 8
	mouseButtonBytes = (int(MouseButtonMax+1) + 7) / 8
	// mouseNumbers is the numbers of a Mouse: the cursor, where it was pressed, the delta and the
	// wheel, each X and Y, and the travel of each button.
	mouseNumbers = 8 + int(MouseButtonMax) + 1
	// mouseBytes is the bytes a Mouse is encoded in: three sets of mouse buttons and its numbers.
	mouseBytes = 3*mouseButtonBytes + mouseNumbers*8
	// gamepadButtonBytes and pushBytes are the bytes a set of gamepad buttons and of pushes is
	// encoded in.
	gamepadButtonBytes = (int(GamepadButtonMax+1) + 7) / 8
	pushBytes          = (int(PushMax+1) + 7) / 8
	// gamepadBytes is the bytes a Gamepad is encoded in: whether it is connected, three sets of
	// its buttons, its axes and three sets of its pushes.
	gamepadBytes = 1 + 3*gamepadButtonBytes + (int(GamepadAxisMax)+1)*8 + 3*pushBytes
	// textBytes is the bytes a Text is encoded in: its count and every rune it holds room for.
	textBytes = 1 + MaxText*4
	// stateBytes is the bytes a State is encoded in: three sets of keys, a mouse, the gamepads, the
	// text, and the device used last with whether the window is unfocused in its top bit.
	stateBytes = 3*keyBytes + mouseBytes + MaxGamepads*gamepadBytes + textBytes + 1
	// unfocusedBit is the bit of the last byte set while the window is unfocused.
	unfocusedBit = 0x80
)

// AppendBinary implements encoding.BinaryAppender: the state in a fixed number of bytes, the
// same on every architecture. It never fails.
func (s State) AppendBinary(dst []byte) ([]byte, error) {
	dst = s.Keys.appendBinary(dst, KeyMax+1)
	dst = s.Mouse.appendBinary(dst)
	for _, gamepad := range s.Gamepads {
		dst = gamepad.appendBinary(dst)
	}
	dst = s.Text.appendBinary(dst)

	last := byte(s.Last)
	if s.Unfocused {
		last |= unfocusedBit
	}

	return append(dst, last), nil
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler for the bytes AppendBinary appends, and
// fails with ErrNotState, leaving the state as it was, for bytes of another length, holding a key
// or a button that is none, a gamepad neither connected nor not, a text of more runes than it
// holds, or a device used last that is none of the devices.
func (s *State) UnmarshalBinary(data []byte) error {
	if len(data) != stateBytes {
		return errors.Wrap(ErrNotState).WithField("reason", "of another length").WithField("size", len(data))
	}

	var state State
	keys := state.Keys.unmarshalBinary(data[:3*keyBytes], KeyMax+1)
	buttons := state.Mouse.unmarshalBinary(data[3*keyBytes : 3*keyBytes+mouseBytes])
	if !keys || !buttons {
		return errors.Wrap(ErrNotState).WithField("reason", "a key or a button that is none")
	}

	gamepads := data[3*keyBytes+mouseBytes:]
	for i := range state.Gamepads {
		if !state.Gamepads[i].unmarshalBinary(gamepads[i*gamepadBytes : (i+1)*gamepadBytes]) {
			return errors.Wrap(ErrNotState).WithField("reason", "a gamepad of an unknown button or connection")
		}
	}

	text := gamepads[MaxGamepads*gamepadBytes:]
	if !state.Text.unmarshalBinary(text[:textBytes]) {
		return errors.Wrap(ErrNotState).WithField("reason", "a text of more runes than it holds")
	}
	last := text[textBytes]
	state.Last, state.Unfocused = Device(last&^unfocusedBit), last&unfocusedBit != 0
	if state.Last > DeviceGamepad {
		return errors.Wrap(ErrNotState).WithField("reason", "an unknown device")
	}
	*s = state

	return nil
}

// appendBinary appends the buttons, and the numbers of where the cursor is and was pressed, how far
// it moved and how far the wheel scrolled, each X before Y, and how far each button traveled, all
// little-endian.
func (m Mouse) appendBinary(dst []byte) []byte {
	dst = m.Buttons.appendBinary(dst, MouseButtonMax+1)
	for _, number := range [...]float64{m.Cursor.X, m.Cursor.Y, m.PressedAt.X, m.PressedAt.Y, m.Delta.X, m.Delta.Y, m.Wheel.X, m.Wheel.Y} {
		dst = binary.LittleEndian.AppendUint64(dst, math.Float64bits(number))
	}
	for _, travel := range m.Travel {
		dst = binary.LittleEndian.AppendUint64(dst, math.Float64bits(travel))
	}

	return dst
}

// unmarshalBinary reads the mouse appendBinary appended as data into the zero mouse, and reports
// whether its buttons are only buttons, none excluded.
func (m *Mouse) unmarshalBinary(data []byte) bool {
	buttons := m.Buttons.unmarshalBinary(data[:3*mouseButtonBytes], MouseButtonMax+1)
	numbers := data[3*mouseButtonBytes:]
	var values [mouseNumbers]float64
	for i := range values {
		values[i] = math.Float64frombits(binary.LittleEndian.Uint64(numbers[i*8:]))
	}
	m.Cursor = geom.Pt(values[0], values[1])
	m.PressedAt = geom.Pt(values[2], values[3])
	m.Delta = geom.Vec(values[4], values[5])
	m.Wheel = geom.Vec(values[6], values[7])
	copy(m.Travel[:], values[8:])

	return buttons
}

// appendBinary appends whether the gamepad is connected, its buttons, its axes, each little-endian,
// and its pushes.
func (g Gamepad) appendBinary(dst []byte) []byte {
	connected := byte(0)
	if g.Connected {
		connected = 1
	}

	dst = append(dst, connected)
	dst = g.Buttons.appendBinary(dst, GamepadButtonMax+1)
	for _, axis := range g.Axes {
		dst = binary.LittleEndian.AppendUint64(dst, math.Float64bits(axis))
	}

	return g.Pushes.appendBinary(dst, PushMax+1)
}

// unmarshalBinary reads the gamepad appendBinary appended as data into the zero gamepad, and
// reports whether it is connected or not, and its buttons and its pushes are only those.
func (g *Gamepad) unmarshalBinary(data []byte) bool {
	if data[0] > 1 {
		return false
	}

	g.Connected = data[0] == 1
	buttons := g.Buttons.unmarshalBinary(data[1:1+3*gamepadButtonBytes], GamepadButtonMax+1)
	axes := data[1+3*gamepadButtonBytes:]
	for i := range g.Axes {
		g.Axes[i] = math.Float64frombits(binary.LittleEndian.Uint64(axes[i*8:]))
	}
	pushes := g.Pushes.unmarshalBinary(axes[(int(GamepadAxisMax)+1)*8:], PushMax+1)

	return buttons && pushes
}

// appendBinary appends the count of the runes and every rune it holds room for, the runes past the
// count zero, each little-endian.
func (t Text) appendBinary(dst []byte) []byte {
	dst = append(dst, t.count)
	for _, r := range t.runes {
		dst = binary.LittleEndian.AppendUint32(dst, uint32(r))
	}

	return dst
}

// unmarshalBinary reads the text appendBinary appended as data into the zero text, and reports
// whether its count fits the runes it holds room for.
func (t *Text) unmarshalBinary(data []byte) bool {
	if int(data[0]) > MaxText {
		return false
	}

	t.count = data[0]
	for i := range t.runes {
		t.runes[i] = rune(binary.LittleEndian.Uint32(data[1+i*4:]))
	}

	return true
}

// appendBinary appends the sets held, pressed and released, each in the bytes of an enum of the
// count.
func (b Buttons[E]) appendBinary(dst []byte, count E) []byte {
	dst = b.Held.appendBinary(dst, count)
	dst = b.Pressed.appendBinary(dst, count)
	dst = b.Released.appendBinary(dst, count)

	return dst
}

// unmarshalBinary reads the sets appendBinary appended as data, a third of it each, and reports
// whether every set holds only elements of the enum of the count.
func (b *Buttons[E]) unmarshalBinary(data []byte, count E) bool {
	size := len(data) / 3
	held := b.Held.unmarshalBinary(data[:size], count)
	pressed := b.Pressed.unmarshalBinary(data[size:2*size], count)
	released := b.Released.unmarshalBinary(data[2*size:], count)

	return held && pressed && released
}

// appendBinary appends the set in the bytes of an enum of the count, an element a bit, lowest
// first.
func (s Set[E]) appendBinary(dst []byte, count E) []byte {
	for i := range (int(count) + 7) / 8 {
		dst = append(dst, byte(s.bits[i/8]>>(i%8*8)))
	}

	return dst
}

// unmarshalBinary reads the set appendBinary appended as data into the empty set, and reports
// whether it holds only elements of the enum of the count, its none excluded.
func (s *Set[E]) unmarshalBinary(data []byte, count E) bool {
	for i, b := range data {
		s.bits[i/8] |= uint64(b) << (i % 8 * 8)
	}

	valid := !s.Contains(0)
	for element := int(count); element < len(data)*8; element++ {
		valid = valid && !s.Contains(E(element))
	}

	return valid
}
