package input

import (
	"encoding/binary"
	"math"

	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

const (
	// keyBytes and mouseButtonBytes are the bytes a set of keys and of mouse buttons is encoded in.
	keyBytes         = (int(keyCount) + 7) / 8
	mouseButtonBytes = (int(mouseButtonCount) + 7) / 8
	// mouseNumbers is the numbers of a Mouse: the cursor, where it was pressed, the delta and the
	// wheel, each X and Y.
	mouseNumbers = 8
	// mouseBytes is the bytes a Mouse is encoded in: three sets of mouse buttons and its numbers.
	mouseBytes = 3*mouseButtonBytes + mouseNumbers*8
	// stateBytes is the bytes a State is encoded in: three sets of keys and a mouse.
	stateBytes = 3*keyBytes + mouseBytes
)

// AppendBinary implements encoding.BinaryAppender: the state in a fixed number of bytes, the
// same on every architecture. It never fails.
func (s State) AppendBinary(dst []byte) ([]byte, error) {
	dst = s.Keys.appendBinary(dst, keyCount)
	dst = s.Mouse.appendBinary(dst)

	return dst, nil
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler for the bytes AppendBinary appends, and
// fails with ErrNotState, leaving the state as it was, for bytes of another length or holding a
// key or a button that is none.
func (s *State) UnmarshalBinary(data []byte) error {
	if len(data) != stateBytes {
		return errors.Wrap(ErrNotState).WithField("reason", "of another length").WithField("size", len(data))
	}

	var state State
	keys := state.Keys.unmarshalBinary(data[:3*keyBytes], keyCount)
	buttons := state.Mouse.unmarshalBinary(data[3*keyBytes:])
	if !keys || !buttons {
		return errors.Wrap(ErrNotState).WithField("reason", "a key or a button that is none")
	}
	*s = state

	return nil
}

// appendBinary appends the buttons, and the numbers of where the cursor is and was pressed, how far
// it moved and how far the wheel scrolled, each X before Y and little-endian.
func (m Mouse) appendBinary(dst []byte) []byte {
	dst = m.Buttons.appendBinary(dst, mouseButtonCount)
	for _, number := range [mouseNumbers]float64{m.Cursor.X, m.Cursor.Y, m.PressedAt.X, m.PressedAt.Y, m.Delta.X, m.Delta.Y, m.Wheel.X, m.Wheel.Y} {
		dst = binary.LittleEndian.AppendUint64(dst, math.Float64bits(number))
	}

	return dst
}

// unmarshalBinary reads the mouse appendBinary appended as data into the zero mouse, and reports
// whether its buttons are only buttons, none excluded.
func (m *Mouse) unmarshalBinary(data []byte) bool {
	buttons := m.Buttons.unmarshalBinary(data[:3*mouseButtonBytes], mouseButtonCount)
	numbers := data[3*mouseButtonBytes:]
	var values [mouseNumbers]float64
	for i := range values {
		values[i] = math.Float64frombits(binary.LittleEndian.Uint64(numbers[i*8:]))
	}
	m.Cursor = geom.Pt(values[0], values[1])
	m.PressedAt = geom.Pt(values[2], values[3])
	m.Delta = geom.Vec(values[4], values[5])
	m.Wheel = geom.Vec(values[6], values[7])

	return buttons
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
