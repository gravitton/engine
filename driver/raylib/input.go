package raylib

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// sampler reads what raylib reports of the devices and the window into the input of a frame.
type sampler struct{}

// sample sets the size of the screen, the keys and mouse buttons held, the cursor and the wheel,
// both in the pixels of the screen, and whether the window is being closed.
func (s sampler) sample(report *driver.Input) {
	scale := rl.GetWindowScaleDPI()
	position := rl.GetMousePosition()
	wheel := rl.GetMouseWheelMoveV()

	report.Screen = geom.Sz(rl.GetRenderWidth(), rl.GetRenderHeight())
	report.Keys = s.heldKeys()
	report.MouseButtons = s.heldMouseButtons()
	report.Cursor = geom.Pt(float64(position.X*scale.X), float64(position.Y*scale.Y))
	report.Wheel = geom.Vec(float64(wheel.X), float64(wheel.Y))
	report.Close = rl.WindowShouldClose()
}

// heldKeys returns the keys raylib reports held.
func (s sampler) heldKeys() input.Set[input.Key] {
	var held input.Set[input.Key]
	for key, raylibKey := range keys {
		if rl.IsKeyDown(raylibKey) {
			held = held.Add(key)
		}
	}

	return held
}

// heldMouseButtons returns the mouse buttons raylib reports held.
func (s sampler) heldMouseButtons() input.Set[input.MouseButton] {
	var held input.Set[input.MouseButton]
	for button, raylibButton := range mouseButtons {
		if rl.IsMouseButtonDown(raylibButton) {
			held = held.Add(button)
		}
	}

	return held
}

// keys holds, for every key, the raylib key at its position.
var keys = map[input.Key]int32{
	input.KeyA:              rl.KeyA,
	input.KeyB:              rl.KeyB,
	input.KeyC:              rl.KeyC,
	input.KeyD:              rl.KeyD,
	input.KeyE:              rl.KeyE,
	input.KeyF:              rl.KeyF,
	input.KeyG:              rl.KeyG,
	input.KeyH:              rl.KeyH,
	input.KeyI:              rl.KeyI,
	input.KeyJ:              rl.KeyJ,
	input.KeyK:              rl.KeyK,
	input.KeyL:              rl.KeyL,
	input.KeyM:              rl.KeyM,
	input.KeyN:              rl.KeyN,
	input.KeyO:              rl.KeyO,
	input.KeyP:              rl.KeyP,
	input.KeyQ:              rl.KeyQ,
	input.KeyR:              rl.KeyR,
	input.KeyS:              rl.KeyS,
	input.KeyT:              rl.KeyT,
	input.KeyU:              rl.KeyU,
	input.KeyV:              rl.KeyV,
	input.KeyW:              rl.KeyW,
	input.KeyX:              rl.KeyX,
	input.KeyY:              rl.KeyY,
	input.KeyZ:              rl.KeyZ,
	input.KeyDigit0:         rl.KeyZero,
	input.KeyDigit1:         rl.KeyOne,
	input.KeyDigit2:         rl.KeyTwo,
	input.KeyDigit3:         rl.KeyThree,
	input.KeyDigit4:         rl.KeyFour,
	input.KeyDigit5:         rl.KeyFive,
	input.KeyDigit6:         rl.KeySix,
	input.KeyDigit7:         rl.KeySeven,
	input.KeyDigit8:         rl.KeyEight,
	input.KeyDigit9:         rl.KeyNine,
	input.KeyF1:             rl.KeyF1,
	input.KeyF2:             rl.KeyF2,
	input.KeyF3:             rl.KeyF3,
	input.KeyF4:             rl.KeyF4,
	input.KeyF5:             rl.KeyF5,
	input.KeyF6:             rl.KeyF6,
	input.KeyF7:             rl.KeyF7,
	input.KeyF8:             rl.KeyF8,
	input.KeyF9:             rl.KeyF9,
	input.KeyF10:            rl.KeyF10,
	input.KeyF11:            rl.KeyF11,
	input.KeyF12:            rl.KeyF12,
	input.KeySpace:          rl.KeySpace,
	input.KeyEnter:          rl.KeyEnter,
	input.KeyEscape:         rl.KeyEscape,
	input.KeyTab:            rl.KeyTab,
	input.KeyBackspace:      rl.KeyBackspace,
	input.KeyInsert:         rl.KeyInsert,
	input.KeyDelete:         rl.KeyDelete,
	input.KeyHome:           rl.KeyHome,
	input.KeyEnd:            rl.KeyEnd,
	input.KeyPageUp:         rl.KeyPageUp,
	input.KeyPageDown:       rl.KeyPageDown,
	input.KeyArrowUp:        rl.KeyUp,
	input.KeyArrowDown:      rl.KeyDown,
	input.KeyArrowLeft:      rl.KeyLeft,
	input.KeyArrowRight:     rl.KeyRight,
	input.KeyShiftLeft:      rl.KeyLeftShift,
	input.KeyShiftRight:     rl.KeyRightShift,
	input.KeyControlLeft:    rl.KeyLeftControl,
	input.KeyControlRight:   rl.KeyRightControl,
	input.KeyAltLeft:        rl.KeyLeftAlt,
	input.KeyAltRight:       rl.KeyRightAlt,
	input.KeyMetaLeft:       rl.KeyLeftSuper,
	input.KeyMetaRight:      rl.KeyRightSuper,
	input.KeyMinus:          rl.KeyMinus,
	input.KeyEqual:          rl.KeyEqual,
	input.KeyBracketLeft:    rl.KeyLeftBracket,
	input.KeyBracketRight:   rl.KeyRightBracket,
	input.KeyBackslash:      rl.KeyBackSlash,
	input.KeySemicolon:      rl.KeySemicolon,
	input.KeyQuote:          rl.KeyApostrophe,
	input.KeyComma:          rl.KeyComma,
	input.KeyPeriod:         rl.KeyPeriod,
	input.KeySlash:          rl.KeySlash,
	input.KeyBackquote:      rl.KeyGrave,
	input.KeyCapsLock:       rl.KeyCapsLock,
	input.KeyNumLock:        rl.KeyNumLock,
	input.KeyScrollLock:     rl.KeyScrollLock,
	input.KeyPrintScreen:    rl.KeyPrintScreen,
	input.KeyPause:          rl.KeyPause,
	input.KeyContextMenu:    rl.KeyKbMenu,
	input.KeyNumpad0:        rl.KeyKp0,
	input.KeyNumpad1:        rl.KeyKp1,
	input.KeyNumpad2:        rl.KeyKp2,
	input.KeyNumpad3:        rl.KeyKp3,
	input.KeyNumpad4:        rl.KeyKp4,
	input.KeyNumpad5:        rl.KeyKp5,
	input.KeyNumpad6:        rl.KeyKp6,
	input.KeyNumpad7:        rl.KeyKp7,
	input.KeyNumpad8:        rl.KeyKp8,
	input.KeyNumpad9:        rl.KeyKp9,
	input.KeyNumpadDecimal:  rl.KeyKpDecimal,
	input.KeyNumpadDivide:   rl.KeyKpDivide,
	input.KeyNumpadMultiply: rl.KeyKpMultiply,
	input.KeyNumpadSubtract: rl.KeyKpSubtract,
	input.KeyNumpadAdd:      rl.KeyKpAdd,
	input.KeyNumpadEnter:    rl.KeyKpEnter,
	input.KeyNumpadEqual:    rl.KeyKpEqual,
}

// mouseButtons holds, for every mouse button, the raylib button it is.
var mouseButtons = map[input.MouseButton]rl.MouseButton{
	input.MouseButtonLeft:    rl.MouseButtonLeft,
	input.MouseButtonRight:   rl.MouseButtonRight,
	input.MouseButtonMiddle:  rl.MouseButtonMiddle,
	input.MouseButtonBack:    rl.MouseButtonSide,
	input.MouseButtonForward: rl.MouseButtonExtra,
}
