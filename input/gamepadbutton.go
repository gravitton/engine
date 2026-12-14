package input

import (
	"fmt"
	"slices"

	"github.com/gravitton/errors"
)

// GamepadButton is a button of a gamepad, named by where it sits on a standard pad, whatever the
// pad prints on it. The zero value is GamepadButtonNone.
type GamepadButton uint8

const (
	// GamepadButtonNone is the absence of a button.
	GamepadButtonNone GamepadButton = iota
	// GamepadButtonSouth is the bottom face button: A of an Xbox pad, Cross of a PlayStation one.
	GamepadButtonSouth
	// GamepadButtonEast is the right face button: B of an Xbox pad, Circle of a PlayStation one.
	GamepadButtonEast
	// GamepadButtonWest is the left face button: X of an Xbox pad, Square of a PlayStation one.
	GamepadButtonWest
	// GamepadButtonNorth is the top face button: Y of an Xbox pad, Triangle of a PlayStation one.
	GamepadButtonNorth
	// GamepadButtonLeftShoulder is the left bumper above the trigger.
	GamepadButtonLeftShoulder
	// GamepadButtonRightShoulder is the right bumper above the trigger.
	GamepadButtonRightShoulder
	// GamepadButtonBack is the button left of the center: View of an Xbox pad, Share of a
	// PlayStation one.
	GamepadButtonBack
	// GamepadButtonGuide is the button at the center, the logo of the pad.
	GamepadButtonGuide
	// GamepadButtonStart is the button right of the center: Menu of an Xbox pad, Options of a
	// PlayStation one.
	GamepadButtonStart
	// GamepadButtonLeftStick is the left stick pressed in.
	GamepadButtonLeftStick
	// GamepadButtonRightStick is the right stick pressed in.
	GamepadButtonRightStick
	// GamepadButtonDpadUp is the up of the directional pad.
	GamepadButtonDpadUp
	// GamepadButtonDpadDown is the down of the directional pad.
	GamepadButtonDpadDown
	// GamepadButtonDpadLeft is the left of the directional pad.
	GamepadButtonDpadLeft
	// GamepadButtonDpadRight is the right of the directional pad.
	GamepadButtonDpadRight
	// GamepadButtonMax is the last button, so an array indexed by a button has GamepadButtonMax + 1
	// elements.
	GamepadButtonMax = GamepadButtonDpadRight
)

// GamepadButtons returns every button but GamepadButtonNone, in increasing order.
func GamepadButtons() [GamepadButtonMax]GamepadButton {
	var buttons [GamepadButtonMax]GamepadButton
	for i := range buttons {
		buttons[i] = GamepadButton(i + 1)
	}

	return buttons
}

// ParseGamepadButton returns the button with the name String prints, and an error for any other
// string.
func ParseGamepadButton(name string) (GamepadButton, error) {
	i := slices.Index(gamepadButtonNames[:], name)
	if i < 0 {
		return GamepadButtonNone, errors.New("input: unknown gamepad button").WithField("name", name)
	}

	return GamepadButton(i), nil
}

// IsNone reports whether the button is GamepadButtonNone.
func (b GamepadButton) IsNone() bool {
	return b == GamepadButtonNone
}

// String returns the name of the button without its GamepadButton prefix, such as "South", and
// "GamepadButton(n)" for a value that names no button.
func (b GamepadButton) String() string {
	if int(b) >= len(gamepadButtonNames) {
		return fmt.Sprintf("GamepadButton(%d)", uint8(b))
	}

	return gamepadButtonNames[b]
}

// MarshalText implements encoding.TextMarshaler with the name String prints.
func (b GamepadButton) MarshalText() ([]byte, error) {
	return []byte(b.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler through ParseGamepadButton.
func (b *GamepadButton) UnmarshalText(text []byte) error {
	button, err := ParseGamepadButton(string(text))
	if err != nil {
		return err
	}

	*b = button

	return nil
}

// gamepadButtonNames are the names String prints, by button.
var gamepadButtonNames = [GamepadButtonMax + 1]string{
	GamepadButtonNone:          "None",
	GamepadButtonSouth:         "South",
	GamepadButtonEast:          "East",
	GamepadButtonWest:          "West",
	GamepadButtonNorth:         "North",
	GamepadButtonLeftShoulder:  "LeftShoulder",
	GamepadButtonRightShoulder: "RightShoulder",
	GamepadButtonBack:          "Back",
	GamepadButtonGuide:         "Guide",
	GamepadButtonStart:         "Start",
	GamepadButtonLeftStick:     "LeftStick",
	GamepadButtonRightStick:    "RightStick",
	GamepadButtonDpadUp:        "DpadUp",
	GamepadButtonDpadDown:      "DpadDown",
	GamepadButtonDpadLeft:      "DpadLeft",
	GamepadButtonDpadRight:     "DpadRight",
}
