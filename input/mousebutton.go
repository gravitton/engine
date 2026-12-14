package input

import (
	"fmt"
	"slices"

	"github.com/gravitton/errors"
)

// MouseButton is a button of the mouse. The zero value is MouseButtonNone.
type MouseButton uint8

const (
	// MouseButtonNone is the absence of a button.
	MouseButtonNone MouseButton = iota
	MouseButtonLeft
	MouseButtonRight
	MouseButtonMiddle
	// MouseButtonBack is the side button that goes back, the fourth of the mouse.
	MouseButtonBack
	// MouseButtonForward is the side button that goes forward, the fifth of the mouse.
	MouseButtonForward
	// MouseButtonMax is the last button, so an array indexed by a button has MouseButtonMax + 1
	// elements.
	MouseButtonMax = MouseButtonForward
)

// MouseButtons returns every button but MouseButtonNone, in increasing order.
func MouseButtons() [MouseButtonMax]MouseButton {
	var buttons [MouseButtonMax]MouseButton
	for i := range buttons {
		buttons[i] = MouseButton(i + 1)
	}

	return buttons
}

// ParseMouseButton returns the button with the name String prints, and an error for any other
// string.
func ParseMouseButton(name string) (MouseButton, error) {
	i := slices.Index(mouseButtonNames[:], name)
	if i < 0 {
		return MouseButtonNone, errors.New("input: unknown mouse button").WithField("name", name)
	}

	return MouseButton(i), nil
}

// IsNone reports whether the button is MouseButtonNone.
func (b MouseButton) IsNone() bool {
	return b == MouseButtonNone
}

// String returns the name of the button without its MouseButton prefix, such as "Left", and
// "MouseButton(n)" for a value that names no button.
func (b MouseButton) String() string {
	if int(b) >= len(mouseButtonNames) {
		return fmt.Sprintf("MouseButton(%d)", uint8(b))
	}

	return mouseButtonNames[b]
}

// MarshalText implements encoding.TextMarshaler with the name String prints.
func (b MouseButton) MarshalText() ([]byte, error) {
	return []byte(b.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler through ParseMouseButton.
func (b *MouseButton) UnmarshalText(text []byte) error {
	button, err := ParseMouseButton(string(text))
	if err != nil {
		return err
	}

	*b = button

	return nil
}

// mouseButtonNames are the names String prints, by button.
var mouseButtonNames = [MouseButtonMax + 1]string{
	MouseButtonNone:    "None",
	MouseButtonLeft:    "Left",
	MouseButtonRight:   "Right",
	MouseButtonMiddle:  "Middle",
	MouseButtonBack:    "Back",
	MouseButtonForward: "Forward",
}
