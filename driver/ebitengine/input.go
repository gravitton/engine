package ebitengine

import (
	"github.com/gravitton/engine/driver"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
	"github.com/hajimehoshi/ebiten/v2"
)

// sampler reads what Ebitengine reports of the devices and the window into the input of a frame.
type sampler struct{}

// sample sets the keys and mouse buttons held, the cursor, the wheel and whether the window is
// being closed.
func (s sampler) sample(report *driver.Input) {
	report.Keys = s.held(keys, ebiten.IsKeyPressed)
	report.MouseButtons = s.held(mouseButtons, ebiten.IsMouseButtonPressed)
	report.Cursor = geom.Pt(ebiten.CursorPositionF())
	report.Wheel = geom.Vec(ebiten.Wheel())
	report.Close = ebiten.IsWindowBeingClosed()
}

// held returns the buttons of the table whose Ebitengine button pressed reports held.
func (s sampler) held[K comparable, E ~uint8](table map[K]E, pressed func(K) bool) input.Set[E] {
	var set input.Set[E]
	for button, element := range table {
		if pressed(button) {
			set = set.Add(element)
		}
	}

	return set
}

// keys holds, for every Ebitengine key, the key at its position, which Ebitengine names the same.
var keys = map[ebiten.Key]input.Key{
	ebiten.KeyA:              input.KeyA,
	ebiten.KeyB:              input.KeyB,
	ebiten.KeyC:              input.KeyC,
	ebiten.KeyD:              input.KeyD,
	ebiten.KeyE:              input.KeyE,
	ebiten.KeyF:              input.KeyF,
	ebiten.KeyG:              input.KeyG,
	ebiten.KeyH:              input.KeyH,
	ebiten.KeyI:              input.KeyI,
	ebiten.KeyJ:              input.KeyJ,
	ebiten.KeyK:              input.KeyK,
	ebiten.KeyL:              input.KeyL,
	ebiten.KeyM:              input.KeyM,
	ebiten.KeyN:              input.KeyN,
	ebiten.KeyO:              input.KeyO,
	ebiten.KeyP:              input.KeyP,
	ebiten.KeyQ:              input.KeyQ,
	ebiten.KeyR:              input.KeyR,
	ebiten.KeyS:              input.KeyS,
	ebiten.KeyT:              input.KeyT,
	ebiten.KeyU:              input.KeyU,
	ebiten.KeyV:              input.KeyV,
	ebiten.KeyW:              input.KeyW,
	ebiten.KeyX:              input.KeyX,
	ebiten.KeyY:              input.KeyY,
	ebiten.KeyZ:              input.KeyZ,
	ebiten.KeyDigit0:         input.KeyDigit0,
	ebiten.KeyDigit1:         input.KeyDigit1,
	ebiten.KeyDigit2:         input.KeyDigit2,
	ebiten.KeyDigit3:         input.KeyDigit3,
	ebiten.KeyDigit4:         input.KeyDigit4,
	ebiten.KeyDigit5:         input.KeyDigit5,
	ebiten.KeyDigit6:         input.KeyDigit6,
	ebiten.KeyDigit7:         input.KeyDigit7,
	ebiten.KeyDigit8:         input.KeyDigit8,
	ebiten.KeyDigit9:         input.KeyDigit9,
	ebiten.KeyF1:             input.KeyF1,
	ebiten.KeyF2:             input.KeyF2,
	ebiten.KeyF3:             input.KeyF3,
	ebiten.KeyF4:             input.KeyF4,
	ebiten.KeyF5:             input.KeyF5,
	ebiten.KeyF6:             input.KeyF6,
	ebiten.KeyF7:             input.KeyF7,
	ebiten.KeyF8:             input.KeyF8,
	ebiten.KeyF9:             input.KeyF9,
	ebiten.KeyF10:            input.KeyF10,
	ebiten.KeyF11:            input.KeyF11,
	ebiten.KeyF12:            input.KeyF12,
	ebiten.KeySpace:          input.KeySpace,
	ebiten.KeyEnter:          input.KeyEnter,
	ebiten.KeyEscape:         input.KeyEscape,
	ebiten.KeyTab:            input.KeyTab,
	ebiten.KeyBackspace:      input.KeyBackspace,
	ebiten.KeyInsert:         input.KeyInsert,
	ebiten.KeyDelete:         input.KeyDelete,
	ebiten.KeyHome:           input.KeyHome,
	ebiten.KeyEnd:            input.KeyEnd,
	ebiten.KeyPageUp:         input.KeyPageUp,
	ebiten.KeyPageDown:       input.KeyPageDown,
	ebiten.KeyArrowUp:        input.KeyArrowUp,
	ebiten.KeyArrowDown:      input.KeyArrowDown,
	ebiten.KeyArrowLeft:      input.KeyArrowLeft,
	ebiten.KeyArrowRight:     input.KeyArrowRight,
	ebiten.KeyShiftLeft:      input.KeyShiftLeft,
	ebiten.KeyShiftRight:     input.KeyShiftRight,
	ebiten.KeyControlLeft:    input.KeyControlLeft,
	ebiten.KeyControlRight:   input.KeyControlRight,
	ebiten.KeyAltLeft:        input.KeyAltLeft,
	ebiten.KeyAltRight:       input.KeyAltRight,
	ebiten.KeyMetaLeft:       input.KeyMetaLeft,
	ebiten.KeyMetaRight:      input.KeyMetaRight,
	ebiten.KeyMinus:          input.KeyMinus,
	ebiten.KeyEqual:          input.KeyEqual,
	ebiten.KeyBracketLeft:    input.KeyBracketLeft,
	ebiten.KeyBracketRight:   input.KeyBracketRight,
	ebiten.KeyBackslash:      input.KeyBackslash,
	ebiten.KeySemicolon:      input.KeySemicolon,
	ebiten.KeyQuote:          input.KeyQuote,
	ebiten.KeyComma:          input.KeyComma,
	ebiten.KeyPeriod:         input.KeyPeriod,
	ebiten.KeySlash:          input.KeySlash,
	ebiten.KeyBackquote:      input.KeyBackquote,
	ebiten.KeyCapsLock:       input.KeyCapsLock,
	ebiten.KeyNumLock:        input.KeyNumLock,
	ebiten.KeyScrollLock:     input.KeyScrollLock,
	ebiten.KeyPrintScreen:    input.KeyPrintScreen,
	ebiten.KeyPause:          input.KeyPause,
	ebiten.KeyContextMenu:    input.KeyContextMenu,
	ebiten.KeyNumpad0:        input.KeyNumpad0,
	ebiten.KeyNumpad1:        input.KeyNumpad1,
	ebiten.KeyNumpad2:        input.KeyNumpad2,
	ebiten.KeyNumpad3:        input.KeyNumpad3,
	ebiten.KeyNumpad4:        input.KeyNumpad4,
	ebiten.KeyNumpad5:        input.KeyNumpad5,
	ebiten.KeyNumpad6:        input.KeyNumpad6,
	ebiten.KeyNumpad7:        input.KeyNumpad7,
	ebiten.KeyNumpad8:        input.KeyNumpad8,
	ebiten.KeyNumpad9:        input.KeyNumpad9,
	ebiten.KeyNumpadDecimal:  input.KeyNumpadDecimal,
	ebiten.KeyNumpadDivide:   input.KeyNumpadDivide,
	ebiten.KeyNumpadMultiply: input.KeyNumpadMultiply,
	ebiten.KeyNumpadSubtract: input.KeyNumpadSubtract,
	ebiten.KeyNumpadAdd:      input.KeyNumpadAdd,
	ebiten.KeyNumpadEnter:    input.KeyNumpadEnter,
	ebiten.KeyNumpadEqual:    input.KeyNumpadEqual,
}

// mouseButtons holds, for every Ebitengine mouse button, the button it is.
var mouseButtons = map[ebiten.MouseButton]input.MouseButton{
	ebiten.MouseButtonLeft:   input.MouseButtonLeft,
	ebiten.MouseButtonRight:  input.MouseButtonRight,
	ebiten.MouseButtonMiddle: input.MouseButtonMiddle,
	ebiten.MouseButton3:      input.MouseButtonBack,
	ebiten.MouseButton4:      input.MouseButtonForward,
}
