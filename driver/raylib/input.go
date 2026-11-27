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
// and the wheel, both in the pixels of the screen, and whether the window is being closed.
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
	report.Close = rl.WindowShouldClose()
}

// held returns the buttons of the table whose raylib button down reports held.
func (s sampler) held[K comparable, E ~uint8](table map[K]E, down func(K) bool) input.Set[E] {
	var set input.Set[E]
	for button, element := range table {
		if down(button) {
			set = set.Add(element)
		}
	}

	return set
}

// keys holds, for every raylib key, the key at its position.
var keys = map[int32]input.Key{
	rl.KeyA:            input.KeyA,
	rl.KeyB:            input.KeyB,
	rl.KeyC:            input.KeyC,
	rl.KeyD:            input.KeyD,
	rl.KeyE:            input.KeyE,
	rl.KeyF:            input.KeyF,
	rl.KeyG:            input.KeyG,
	rl.KeyH:            input.KeyH,
	rl.KeyI:            input.KeyI,
	rl.KeyJ:            input.KeyJ,
	rl.KeyK:            input.KeyK,
	rl.KeyL:            input.KeyL,
	rl.KeyM:            input.KeyM,
	rl.KeyN:            input.KeyN,
	rl.KeyO:            input.KeyO,
	rl.KeyP:            input.KeyP,
	rl.KeyQ:            input.KeyQ,
	rl.KeyR:            input.KeyR,
	rl.KeyS:            input.KeyS,
	rl.KeyT:            input.KeyT,
	rl.KeyU:            input.KeyU,
	rl.KeyV:            input.KeyV,
	rl.KeyW:            input.KeyW,
	rl.KeyX:            input.KeyX,
	rl.KeyY:            input.KeyY,
	rl.KeyZ:            input.KeyZ,
	rl.KeyZero:         input.KeyDigit0,
	rl.KeyOne:          input.KeyDigit1,
	rl.KeyTwo:          input.KeyDigit2,
	rl.KeyThree:        input.KeyDigit3,
	rl.KeyFour:         input.KeyDigit4,
	rl.KeyFive:         input.KeyDigit5,
	rl.KeySix:          input.KeyDigit6,
	rl.KeySeven:        input.KeyDigit7,
	rl.KeyEight:        input.KeyDigit8,
	rl.KeyNine:         input.KeyDigit9,
	rl.KeyF1:           input.KeyF1,
	rl.KeyF2:           input.KeyF2,
	rl.KeyF3:           input.KeyF3,
	rl.KeyF4:           input.KeyF4,
	rl.KeyF5:           input.KeyF5,
	rl.KeyF6:           input.KeyF6,
	rl.KeyF7:           input.KeyF7,
	rl.KeyF8:           input.KeyF8,
	rl.KeyF9:           input.KeyF9,
	rl.KeyF10:          input.KeyF10,
	rl.KeyF11:          input.KeyF11,
	rl.KeyF12:          input.KeyF12,
	rl.KeySpace:        input.KeySpace,
	rl.KeyEnter:        input.KeyEnter,
	rl.KeyEscape:       input.KeyEscape,
	rl.KeyTab:          input.KeyTab,
	rl.KeyBackspace:    input.KeyBackspace,
	rl.KeyInsert:       input.KeyInsert,
	rl.KeyDelete:       input.KeyDelete,
	rl.KeyHome:         input.KeyHome,
	rl.KeyEnd:          input.KeyEnd,
	rl.KeyPageUp:       input.KeyPageUp,
	rl.KeyPageDown:     input.KeyPageDown,
	rl.KeyUp:           input.KeyArrowUp,
	rl.KeyDown:         input.KeyArrowDown,
	rl.KeyLeft:         input.KeyArrowLeft,
	rl.KeyRight:        input.KeyArrowRight,
	rl.KeyLeftShift:    input.KeyShiftLeft,
	rl.KeyRightShift:   input.KeyShiftRight,
	rl.KeyLeftControl:  input.KeyControlLeft,
	rl.KeyRightControl: input.KeyControlRight,
	rl.KeyLeftAlt:      input.KeyAltLeft,
	rl.KeyRightAlt:     input.KeyAltRight,
	rl.KeyLeftSuper:    input.KeyMetaLeft,
	rl.KeyRightSuper:   input.KeyMetaRight,
	rl.KeyMinus:        input.KeyMinus,
	rl.KeyEqual:        input.KeyEqual,
	rl.KeyLeftBracket:  input.KeyBracketLeft,
	rl.KeyRightBracket: input.KeyBracketRight,
	rl.KeyBackSlash:    input.KeyBackslash,
	rl.KeySemicolon:    input.KeySemicolon,
	rl.KeyApostrophe:   input.KeyQuote,
	rl.KeyComma:        input.KeyComma,
	rl.KeyPeriod:       input.KeyPeriod,
	rl.KeySlash:        input.KeySlash,
	rl.KeyGrave:        input.KeyBackquote,
	rl.KeyCapsLock:     input.KeyCapsLock,
	rl.KeyNumLock:      input.KeyNumLock,
	rl.KeyScrollLock:   input.KeyScrollLock,
	rl.KeyPrintScreen:  input.KeyPrintScreen,
	rl.KeyPause:        input.KeyPause,
	rl.KeyKbMenu:       input.KeyContextMenu,
	rl.KeyKp0:          input.KeyNumpad0,
	rl.KeyKp1:          input.KeyNumpad1,
	rl.KeyKp2:          input.KeyNumpad2,
	rl.KeyKp3:          input.KeyNumpad3,
	rl.KeyKp4:          input.KeyNumpad4,
	rl.KeyKp5:          input.KeyNumpad5,
	rl.KeyKp6:          input.KeyNumpad6,
	rl.KeyKp7:          input.KeyNumpad7,
	rl.KeyKp8:          input.KeyNumpad8,
	rl.KeyKp9:          input.KeyNumpad9,
	rl.KeyKpDecimal:    input.KeyNumpadDecimal,
	rl.KeyKpDivide:     input.KeyNumpadDivide,
	rl.KeyKpMultiply:   input.KeyNumpadMultiply,
	rl.KeyKpSubtract:   input.KeyNumpadSubtract,
	rl.KeyKpAdd:        input.KeyNumpadAdd,
	rl.KeyKpEnter:      input.KeyNumpadEnter,
	rl.KeyKpEqual:      input.KeyNumpadEqual,
}

// mouseButtons holds, for every raylib mouse button, the button it is.
var mouseButtons = map[rl.MouseButton]input.MouseButton{
	rl.MouseButtonLeft:   input.MouseButtonLeft,
	rl.MouseButtonRight:  input.MouseButtonRight,
	rl.MouseButtonMiddle: input.MouseButtonMiddle,
	rl.MouseButtonSide:   input.MouseButtonBack,
	rl.MouseButtonExtra:  input.MouseButtonForward,
}
