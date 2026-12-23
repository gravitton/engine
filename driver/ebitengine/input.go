package ebitengine

import (
	"slices"

	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
	"github.com/hajimehoshi/ebiten/v2"
)

// sampler reads what Ebitengine reports of the devices and the window into the input of a frame. It
// keeps the gamepad in each place while it stays connected, and the gamepad IDs and the runes typed
// in buffers it reuses.
type sampler struct {
	places [input.MaxGamepads]place
	ids    []ebiten.GamepadID
	runes  []rune
}

// sample sets the keys and mouse buttons held, the cursor, the wheel, the gamepads, the text typed,
// and whether the window is unfocused and being closed.
func (s *sampler) sample(report *driver.Input) {
	report.Keys = s.held(keys, ebiten.IsKeyPressed)
	report.MouseButtons = s.held(mouseButtons, ebiten.IsMouseButtonPressed)
	report.Cursor = geom.Pt(ebiten.CursorPositionF())
	report.Wheel = geom.Vec(ebiten.Wheel())
	s.ids = ebiten.AppendGamepadIDs(s.ids[:0])
	report.Gamepads = s.gamepads(s.ids, ebitenPads)
	s.runes = ebiten.AppendInputChars(s.runes[:0])
	report.Text = s.text(s.runes)
	report.Unfocused = !ebiten.IsFocused()
	report.Close = ebiten.IsWindowBeingClosed()
}

// gamepads returns the gamepads of the IDs connected that have the standard layout, each in the
// place it had while it stayed connected, one connected since the frame before in the first place
// free, and none past the places there are.
func (s *sampler) gamepads(ids []ebiten.GamepadID, query pads) [input.MaxGamepads]driver.Gamepad {
	for i, kept := range s.places {
		if kept.taken && !s.connected(ids, kept.id, query) {
			s.places[i] = place{}
		}
	}
	for _, id := range ids {
		if query.standard(id) && !s.placed(id) {
			s.place(id)
		}
	}

	var gamepads [input.MaxGamepads]driver.Gamepad
	for i, kept := range s.places {
		if kept.taken {
			gamepads[i] = s.gamepad(kept.id, query)
		}
	}

	return gamepads
}

// gamepad returns the gamepad of the ID as the query reports it: its buttons held, its sticks and
// its triggers.
func (s *sampler) gamepad(id ebiten.GamepadID, query pads) driver.Gamepad {
	gamepad := driver.Gamepad{Connected: true}
	for _, row := range gamepadButtons {
		if query.pressed(id, row.native) {
			gamepad.Buttons = gamepad.Buttons.Add(row.button)
		}
	}

	gamepad.Axes[input.GamepadAxisLeftX] = query.axis(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
	gamepad.Axes[input.GamepadAxisLeftY] = query.axis(id, ebiten.StandardGamepadAxisLeftStickVertical)
	gamepad.Axes[input.GamepadAxisRightX] = query.axis(id, ebiten.StandardGamepadAxisRightStickHorizontal)
	gamepad.Axes[input.GamepadAxisRightY] = query.axis(id, ebiten.StandardGamepadAxisRightStickVertical)
	gamepad.Axes[input.GamepadAxisLeftTrigger] = query.value(id, ebiten.StandardGamepadButtonFrontBottomLeft)
	gamepad.Axes[input.GamepadAxisRightTrigger] = query.value(id, ebiten.StandardGamepadButtonFrontBottomRight)

	return gamepad
}

// connected reports whether the ID is among those connected and has the standard layout.
func (s *sampler) connected(ids []ebiten.GamepadID, id ebiten.GamepadID, query pads) bool {
	return slices.Contains(ids, id) && query.standard(id)
}

// placed reports whether a place holds the ID.
func (s *sampler) placed(id ebiten.GamepadID) bool {
	for _, kept := range s.places {
		if kept.taken && kept.id == id {
			return true
		}
	}

	return false
}

// place puts the ID in the first place free, and nowhere where none is.
func (s *sampler) place(id ebiten.GamepadID) {
	for i, kept := range s.places {
		if !kept.taken {
			s.places[i] = place{id: id, taken: true}
			return
		}
	}
}

// text returns the runes as the text typed, as many as it holds.
func (s *sampler) text(runes []rune) input.Text {
	var text input.Text
	for _, r := range runes {
		text = text.Add(r)
	}

	return text
}

// held returns the buttons of the table whose Ebitengine button pressed reports held.
func (s *sampler) held[K any, E ~uint8](table []entry[K, E], pressed func(K) bool) input.Set[E] {
	var set input.Set[E]
	for _, row := range table {
		if pressed(row.native) {
			set = set.Add(row.button)
		}
	}

	return set
}

// place is where the sampler keeps a gamepad, the ID of the one there and whether one is.
type place struct {
	id    ebiten.GamepadID
	taken bool
}

// pads is what Ebitengine reports of a gamepad of the standard layout, so the tests ask a fake.
type pads struct {
	standard func(id ebiten.GamepadID) bool
	pressed  func(id ebiten.GamepadID, button ebiten.StandardGamepadButton) bool
	value    func(id ebiten.GamepadID, button ebiten.StandardGamepadButton) float64
	axis     func(id ebiten.GamepadID, axis ebiten.StandardGamepadAxis) float64
}

// ebitenPads is what Ebitengine itself reports of the gamepads.
var ebitenPads = pads{
	standard: ebiten.IsStandardGamepadLayoutAvailable,
	pressed:  ebiten.IsStandardGamepadButtonPressed,
	value:    ebiten.StandardGamepadButtonValue,
	axis:     ebiten.StandardGamepadAxisValue,
}

// keys pairs every Ebitengine key with the key at its position, in the order of input.Keys.
var keys = []entry[ebiten.Key, input.Key]{
	{ebiten.KeyA, input.KeyA},
	{ebiten.KeyB, input.KeyB},
	{ebiten.KeyC, input.KeyC},
	{ebiten.KeyD, input.KeyD},
	{ebiten.KeyE, input.KeyE},
	{ebiten.KeyF, input.KeyF},
	{ebiten.KeyG, input.KeyG},
	{ebiten.KeyH, input.KeyH},
	{ebiten.KeyI, input.KeyI},
	{ebiten.KeyJ, input.KeyJ},
	{ebiten.KeyK, input.KeyK},
	{ebiten.KeyL, input.KeyL},
	{ebiten.KeyM, input.KeyM},
	{ebiten.KeyN, input.KeyN},
	{ebiten.KeyO, input.KeyO},
	{ebiten.KeyP, input.KeyP},
	{ebiten.KeyQ, input.KeyQ},
	{ebiten.KeyR, input.KeyR},
	{ebiten.KeyS, input.KeyS},
	{ebiten.KeyT, input.KeyT},
	{ebiten.KeyU, input.KeyU},
	{ebiten.KeyV, input.KeyV},
	{ebiten.KeyW, input.KeyW},
	{ebiten.KeyX, input.KeyX},
	{ebiten.KeyY, input.KeyY},
	{ebiten.KeyZ, input.KeyZ},
	{ebiten.KeyDigit0, input.KeyDigit0},
	{ebiten.KeyDigit1, input.KeyDigit1},
	{ebiten.KeyDigit2, input.KeyDigit2},
	{ebiten.KeyDigit3, input.KeyDigit3},
	{ebiten.KeyDigit4, input.KeyDigit4},
	{ebiten.KeyDigit5, input.KeyDigit5},
	{ebiten.KeyDigit6, input.KeyDigit6},
	{ebiten.KeyDigit7, input.KeyDigit7},
	{ebiten.KeyDigit8, input.KeyDigit8},
	{ebiten.KeyDigit9, input.KeyDigit9},
	{ebiten.KeyF1, input.KeyF1},
	{ebiten.KeyF2, input.KeyF2},
	{ebiten.KeyF3, input.KeyF3},
	{ebiten.KeyF4, input.KeyF4},
	{ebiten.KeyF5, input.KeyF5},
	{ebiten.KeyF6, input.KeyF6},
	{ebiten.KeyF7, input.KeyF7},
	{ebiten.KeyF8, input.KeyF8},
	{ebiten.KeyF9, input.KeyF9},
	{ebiten.KeyF10, input.KeyF10},
	{ebiten.KeyF11, input.KeyF11},
	{ebiten.KeyF12, input.KeyF12},
	{ebiten.KeySpace, input.KeySpace},
	{ebiten.KeyEnter, input.KeyEnter},
	{ebiten.KeyEscape, input.KeyEscape},
	{ebiten.KeyTab, input.KeyTab},
	{ebiten.KeyBackspace, input.KeyBackspace},
	{ebiten.KeyInsert, input.KeyInsert},
	{ebiten.KeyDelete, input.KeyDelete},
	{ebiten.KeyHome, input.KeyHome},
	{ebiten.KeyEnd, input.KeyEnd},
	{ebiten.KeyPageUp, input.KeyPageUp},
	{ebiten.KeyPageDown, input.KeyPageDown},
	{ebiten.KeyArrowUp, input.KeyArrowUp},
	{ebiten.KeyArrowDown, input.KeyArrowDown},
	{ebiten.KeyArrowLeft, input.KeyArrowLeft},
	{ebiten.KeyArrowRight, input.KeyArrowRight},
	{ebiten.KeyShiftLeft, input.KeyShiftLeft},
	{ebiten.KeyShiftRight, input.KeyShiftRight},
	{ebiten.KeyControlLeft, input.KeyControlLeft},
	{ebiten.KeyControlRight, input.KeyControlRight},
	{ebiten.KeyAltLeft, input.KeyAltLeft},
	{ebiten.KeyAltRight, input.KeyAltRight},
	{ebiten.KeyMetaLeft, input.KeyMetaLeft},
	{ebiten.KeyMetaRight, input.KeyMetaRight},
	{ebiten.KeyMinus, input.KeyMinus},
	{ebiten.KeyEqual, input.KeyEqual},
	{ebiten.KeyBracketLeft, input.KeyBracketLeft},
	{ebiten.KeyBracketRight, input.KeyBracketRight},
	{ebiten.KeyBackslash, input.KeyBackslash},
	{ebiten.KeySemicolon, input.KeySemicolon},
	{ebiten.KeyQuote, input.KeyQuote},
	{ebiten.KeyComma, input.KeyComma},
	{ebiten.KeyPeriod, input.KeyPeriod},
	{ebiten.KeySlash, input.KeySlash},
	{ebiten.KeyBackquote, input.KeyBackquote},
	{ebiten.KeyCapsLock, input.KeyCapsLock},
	{ebiten.KeyNumLock, input.KeyNumLock},
	{ebiten.KeyScrollLock, input.KeyScrollLock},
	{ebiten.KeyPrintScreen, input.KeyPrintScreen},
	{ebiten.KeyPause, input.KeyPause},
	{ebiten.KeyContextMenu, input.KeyContextMenu},
	{ebiten.KeyNumpad0, input.KeyNumpad0},
	{ebiten.KeyNumpad1, input.KeyNumpad1},
	{ebiten.KeyNumpad2, input.KeyNumpad2},
	{ebiten.KeyNumpad3, input.KeyNumpad3},
	{ebiten.KeyNumpad4, input.KeyNumpad4},
	{ebiten.KeyNumpad5, input.KeyNumpad5},
	{ebiten.KeyNumpad6, input.KeyNumpad6},
	{ebiten.KeyNumpad7, input.KeyNumpad7},
	{ebiten.KeyNumpad8, input.KeyNumpad8},
	{ebiten.KeyNumpad9, input.KeyNumpad9},
	{ebiten.KeyNumpadDecimal, input.KeyNumpadDecimal},
	{ebiten.KeyNumpadDivide, input.KeyNumpadDivide},
	{ebiten.KeyNumpadMultiply, input.KeyNumpadMultiply},
	{ebiten.KeyNumpadSubtract, input.KeyNumpadSubtract},
	{ebiten.KeyNumpadAdd, input.KeyNumpadAdd},
	{ebiten.KeyNumpadEnter, input.KeyNumpadEnter},
	{ebiten.KeyNumpadEqual, input.KeyNumpadEqual},
}

// mouseButtons pairs every Ebitengine mouse button with the button it is, in the order of
// input.MouseButtons.
var mouseButtons = []entry[ebiten.MouseButton, input.MouseButton]{
	{ebiten.MouseButtonLeft, input.MouseButtonLeft},
	{ebiten.MouseButtonRight, input.MouseButtonRight},
	{ebiten.MouseButtonMiddle, input.MouseButtonMiddle},
	{ebiten.MouseButton3, input.MouseButtonBack},
	{ebiten.MouseButton4, input.MouseButtonForward},
}

// gamepadButtons pairs every button of the standard layout with the button at its place, in the
// order of input.GamepadButtons.
var gamepadButtons = []entry[ebiten.StandardGamepadButton, input.GamepadButton]{
	{ebiten.StandardGamepadButtonRightBottom, input.GamepadButtonSouth},
	{ebiten.StandardGamepadButtonRightRight, input.GamepadButtonEast},
	{ebiten.StandardGamepadButtonRightLeft, input.GamepadButtonWest},
	{ebiten.StandardGamepadButtonRightTop, input.GamepadButtonNorth},
	{ebiten.StandardGamepadButtonFrontTopLeft, input.GamepadButtonLeftShoulder},
	{ebiten.StandardGamepadButtonFrontTopRight, input.GamepadButtonRightShoulder},
	{ebiten.StandardGamepadButtonCenterLeft, input.GamepadButtonBack},
	{ebiten.StandardGamepadButtonCenterCenter, input.GamepadButtonGuide},
	{ebiten.StandardGamepadButtonCenterRight, input.GamepadButtonStart},
	{ebiten.StandardGamepadButtonLeftStick, input.GamepadButtonLeftStick},
	{ebiten.StandardGamepadButtonRightStick, input.GamepadButtonRightStick},
	{ebiten.StandardGamepadButtonLeftTop, input.GamepadButtonDpadUp},
	{ebiten.StandardGamepadButtonLeftBottom, input.GamepadButtonDpadDown},
	{ebiten.StandardGamepadButtonLeftLeft, input.GamepadButtonDpadLeft},
	{ebiten.StandardGamepadButtonLeftRight, input.GamepadButtonDpadRight},
}

// entry pairs a button as Ebitengine names it with the button of the engine at its position.
type entry[K any, E ~uint8] struct {
	native K
	button E
}
