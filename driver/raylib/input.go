package raylib

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// sampler reads what raylib reports of the devices and the window into the input of a frame.
type sampler struct{}

// sample sets the size of the screen and its scale, the keys and mouse buttons held, the cursor
// and the wheel, both in the pixels of the screen, the gamepads, the text typed, and whether the
// window is unfocused and being closed.
func (s sampler) sample(report *driver.Input) {
	scale := rl.GetWindowScaleDPI()
	position := rl.GetMousePosition()
	wheel := rl.GetMouseWheelMoveV()

	report.Screen = geom.Sz(rl.GetRenderWidth(), rl.GetRenderHeight())
	report.Scale = float64(scale.X)
	report.Keys = s.held(keys, rl.IsKeyDown)
	report.MouseButtons = s.held(mouseButtons, rl.IsMouseButtonDown)
	report.Cursor = geom.Pt(float64(position.X*scale.X), float64(position.Y*scale.Y))
	report.Wheel = geom.Vec(float64(wheel.X), float64(wheel.Y))
	report.Gamepads = s.gamepads(raylibPads)
	report.Text = s.text(rl.GetCharPressed)
	report.Unfocused = !rl.IsWindowFocused()
	report.Close = rl.WindowShouldClose()
}

// gamepads returns the gamepads raylib reports available, each in the place raylib keeps for it.
func (s sampler) gamepads(query pads) [input.MaxGamepads]driver.Gamepad {
	var gamepads [input.MaxGamepads]driver.Gamepad
	for place := range gamepads {
		if query.available(int32(place)) {
			gamepads[place] = s.gamepad(int32(place), query)
		}
	}

	return gamepads
}

// gamepad returns the gamepad of the place as the query reports it: its buttons held, its sticks,
// and its triggers moved from raylib's minus one let go to nothing.
func (s sampler) gamepad(place int32, query pads) driver.Gamepad {
	gamepad := driver.Gamepad{Connected: true}
	for _, row := range gamepadButtons {
		if query.down(place, row.native) {
			gamepad.Buttons = gamepad.Buttons.Add(row.button)
		}
	}

	gamepad.Axes[input.GamepadAxisLeftX] = float64(query.axis(place, rl.GamepadAxisLeftX))
	gamepad.Axes[input.GamepadAxisLeftY] = float64(query.axis(place, rl.GamepadAxisLeftY))
	gamepad.Axes[input.GamepadAxisRightX] = float64(query.axis(place, rl.GamepadAxisRightX))
	gamepad.Axes[input.GamepadAxisRightY] = float64(query.axis(place, rl.GamepadAxisRightY))
	gamepad.Axes[input.GamepadAxisLeftTrigger] = (float64(query.axis(place, rl.GamepadAxisLeftTrigger)) + 1) / 2
	gamepad.Axes[input.GamepadAxisRightTrigger] = (float64(query.axis(place, rl.GamepadAxisRightTrigger)) + 1) / 2

	return gamepad
}

// text returns the runes the next rune gives until it gives none, as many as the text holds.
func (s sampler) text(next func() int32) input.Text {
	var text input.Text
	for r := next(); r != 0; r = next() {
		text = text.Add(rune(r))
	}

	return text
}

// held returns the buttons of the table whose raylib button down reports held.
func (s sampler) held[K any, E ~uint8](table []entry[K, E], down func(K) bool) input.Set[E] {
	var set input.Set[E]
	for _, row := range table {
		if down(row.native) {
			set = set.Add(row.button)
		}
	}

	return set
}

// pads is what raylib reports of the gamepads, in the places it keeps for them, so the tests ask a
// fake.
type pads struct {
	available func(gamepad int32) bool
	down      func(gamepad, button int32) bool
	axis      func(gamepad, axis int32) float32
}

// raylibPads is what raylib itself reports of the gamepads.
var raylibPads = pads{
	available: rl.IsGamepadAvailable,
	down:      rl.IsGamepadButtonDown,
	axis:      rl.GetGamepadAxisMovement,
}

// keys pairs every raylib key with the key at its position, in the order of input.Keys.
var keys = []entry[int32, input.Key]{
	{rl.KeyA, input.KeyA},
	{rl.KeyB, input.KeyB},
	{rl.KeyC, input.KeyC},
	{rl.KeyD, input.KeyD},
	{rl.KeyE, input.KeyE},
	{rl.KeyF, input.KeyF},
	{rl.KeyG, input.KeyG},
	{rl.KeyH, input.KeyH},
	{rl.KeyI, input.KeyI},
	{rl.KeyJ, input.KeyJ},
	{rl.KeyK, input.KeyK},
	{rl.KeyL, input.KeyL},
	{rl.KeyM, input.KeyM},
	{rl.KeyN, input.KeyN},
	{rl.KeyO, input.KeyO},
	{rl.KeyP, input.KeyP},
	{rl.KeyQ, input.KeyQ},
	{rl.KeyR, input.KeyR},
	{rl.KeyS, input.KeyS},
	{rl.KeyT, input.KeyT},
	{rl.KeyU, input.KeyU},
	{rl.KeyV, input.KeyV},
	{rl.KeyW, input.KeyW},
	{rl.KeyX, input.KeyX},
	{rl.KeyY, input.KeyY},
	{rl.KeyZ, input.KeyZ},
	{rl.KeyZero, input.KeyDigit0},
	{rl.KeyOne, input.KeyDigit1},
	{rl.KeyTwo, input.KeyDigit2},
	{rl.KeyThree, input.KeyDigit3},
	{rl.KeyFour, input.KeyDigit4},
	{rl.KeyFive, input.KeyDigit5},
	{rl.KeySix, input.KeyDigit6},
	{rl.KeySeven, input.KeyDigit7},
	{rl.KeyEight, input.KeyDigit8},
	{rl.KeyNine, input.KeyDigit9},
	{rl.KeyF1, input.KeyF1},
	{rl.KeyF2, input.KeyF2},
	{rl.KeyF3, input.KeyF3},
	{rl.KeyF4, input.KeyF4},
	{rl.KeyF5, input.KeyF5},
	{rl.KeyF6, input.KeyF6},
	{rl.KeyF7, input.KeyF7},
	{rl.KeyF8, input.KeyF8},
	{rl.KeyF9, input.KeyF9},
	{rl.KeyF10, input.KeyF10},
	{rl.KeyF11, input.KeyF11},
	{rl.KeyF12, input.KeyF12},
	{rl.KeySpace, input.KeySpace},
	{rl.KeyEnter, input.KeyEnter},
	{rl.KeyEscape, input.KeyEscape},
	{rl.KeyTab, input.KeyTab},
	{rl.KeyBackspace, input.KeyBackspace},
	{rl.KeyInsert, input.KeyInsert},
	{rl.KeyDelete, input.KeyDelete},
	{rl.KeyHome, input.KeyHome},
	{rl.KeyEnd, input.KeyEnd},
	{rl.KeyPageUp, input.KeyPageUp},
	{rl.KeyPageDown, input.KeyPageDown},
	{rl.KeyUp, input.KeyArrowUp},
	{rl.KeyDown, input.KeyArrowDown},
	{rl.KeyLeft, input.KeyArrowLeft},
	{rl.KeyRight, input.KeyArrowRight},
	{rl.KeyLeftShift, input.KeyShiftLeft},
	{rl.KeyRightShift, input.KeyShiftRight},
	{rl.KeyLeftControl, input.KeyControlLeft},
	{rl.KeyRightControl, input.KeyControlRight},
	{rl.KeyLeftAlt, input.KeyAltLeft},
	{rl.KeyRightAlt, input.KeyAltRight},
	{rl.KeyLeftSuper, input.KeyMetaLeft},
	{rl.KeyRightSuper, input.KeyMetaRight},
	{rl.KeyMinus, input.KeyMinus},
	{rl.KeyEqual, input.KeyEqual},
	{rl.KeyLeftBracket, input.KeyBracketLeft},
	{rl.KeyRightBracket, input.KeyBracketRight},
	{rl.KeyBackSlash, input.KeyBackslash},
	{rl.KeySemicolon, input.KeySemicolon},
	{rl.KeyApostrophe, input.KeyQuote},
	{rl.KeyComma, input.KeyComma},
	{rl.KeyPeriod, input.KeyPeriod},
	{rl.KeySlash, input.KeySlash},
	{rl.KeyGrave, input.KeyBackquote},
	{rl.KeyCapsLock, input.KeyCapsLock},
	{rl.KeyNumLock, input.KeyNumLock},
	{rl.KeyScrollLock, input.KeyScrollLock},
	{rl.KeyPrintScreen, input.KeyPrintScreen},
	{rl.KeyPause, input.KeyPause},
	{rl.KeyKbMenu, input.KeyContextMenu},
	{rl.KeyKp0, input.KeyNumpad0},
	{rl.KeyKp1, input.KeyNumpad1},
	{rl.KeyKp2, input.KeyNumpad2},
	{rl.KeyKp3, input.KeyNumpad3},
	{rl.KeyKp4, input.KeyNumpad4},
	{rl.KeyKp5, input.KeyNumpad5},
	{rl.KeyKp6, input.KeyNumpad6},
	{rl.KeyKp7, input.KeyNumpad7},
	{rl.KeyKp8, input.KeyNumpad8},
	{rl.KeyKp9, input.KeyNumpad9},
	{rl.KeyKpDecimal, input.KeyNumpadDecimal},
	{rl.KeyKpDivide, input.KeyNumpadDivide},
	{rl.KeyKpMultiply, input.KeyNumpadMultiply},
	{rl.KeyKpSubtract, input.KeyNumpadSubtract},
	{rl.KeyKpAdd, input.KeyNumpadAdd},
	{rl.KeyKpEnter, input.KeyNumpadEnter},
	{rl.KeyKpEqual, input.KeyNumpadEqual},
}

// mouseButtons pairs every raylib mouse button with the button it is, in the order of
// input.MouseButtons.
var mouseButtons = []entry[rl.MouseButton, input.MouseButton]{
	{rl.MouseButtonLeft, input.MouseButtonLeft},
	{rl.MouseButtonRight, input.MouseButtonRight},
	{rl.MouseButtonMiddle, input.MouseButtonMiddle},
	{rl.MouseButtonSide, input.MouseButtonBack},
	{rl.MouseButtonExtra, input.MouseButtonForward},
}

// gamepadButtons pairs every raylib gamepad button with the button at its place, in the order of
// input.GamepadButtons.
var gamepadButtons = []entry[int32, input.GamepadButton]{
	{rl.GamepadButtonRightFaceDown, input.GamepadButtonSouth},
	{rl.GamepadButtonRightFaceRight, input.GamepadButtonEast},
	{rl.GamepadButtonRightFaceLeft, input.GamepadButtonWest},
	{rl.GamepadButtonRightFaceUp, input.GamepadButtonNorth},
	{rl.GamepadButtonLeftTrigger1, input.GamepadButtonLeftShoulder},
	{rl.GamepadButtonRightTrigger1, input.GamepadButtonRightShoulder},
	{rl.GamepadButtonMiddleLeft, input.GamepadButtonBack},
	{rl.GamepadButtonMiddle, input.GamepadButtonGuide},
	{rl.GamepadButtonMiddleRight, input.GamepadButtonStart},
	{rl.GamepadButtonLeftThumb, input.GamepadButtonLeftStick},
	{rl.GamepadButtonRightThumb, input.GamepadButtonRightStick},
	{rl.GamepadButtonLeftFaceUp, input.GamepadButtonDpadUp},
	{rl.GamepadButtonLeftFaceDown, input.GamepadButtonDpadDown},
	{rl.GamepadButtonLeftFaceLeft, input.GamepadButtonDpadLeft},
	{rl.GamepadButtonLeftFaceRight, input.GamepadButtonDpadRight},
}

// entry pairs a button as raylib names it with the button of the engine at its position.
type entry[K any, E ~uint8] struct {
	native K
	button E
}
