//engine:simulation

package input

import (
	"math/bits"
	"slices"

	"github.com/gravitton/errors"
	geom "github.com/gravitton/geometry"
)

// modifierCount is the number of modifiers.
const modifierCount = 4

// Bindings is one context of input: the keys, mouse buttons, gamepad buttons and pushes of sticks
// that make each action, alone or with modifiers. A source may make several actions, and an action
// be made by several sources. Its zero value binds nothing.
type Bindings struct {
	keys    sourceBindings[Key]
	mouse   sourceBindings[MouseButton]
	gamepad sourceBindings[GamepadButton]
	pushes  sourceBindings[Push]
}

// BindKeys binds the keys to the action: the action is held while any of them is held.
func (b *Bindings) BindKeys(action Action, keys ...Key) {
	b.keys.bind(action, modifierNone, keys)
}

// BindModifiedKeys binds the keys with the modifiers to the action: the action is held while any
// of the keys is held with every one of the modifiers. Of the bindings of a key whose modifiers are
// all held, only those with the most modifiers make their actions, so with Shift held, a key bound
// alone and with Shift makes only the action bound with Shift. The bindings hide the keys of the
// modifiers as they hide the keys bound. It panics for an unknown modifier.
func (b *Bindings) BindModifiedKeys(action Action, modifiers Modifiers, keys ...Key) {
	b.keys.bind(action, modifiers, keys)
	b.keys.hide(modifiers.keys())
}

// BindMouse binds the mouse buttons to the action: the action is held while any of them is
// held.
func (b *Bindings) BindMouse(action Action, buttons ...MouseButton) {
	b.mouse.bind(action, modifierNone, buttons)
}

// BindModifiedMouse binds the mouse buttons with the modifiers to the action, as
// BindModifiedKeys binds keys: the action is held while any of the buttons is held with every one
// of the modifiers, and only the bindings of a button with the most modifiers held make their
// actions. It panics for an unknown modifier.
func (b *Bindings) BindModifiedMouse(action Action, modifiers Modifiers, buttons ...MouseButton) {
	b.mouse.bind(action, modifiers, buttons)
	b.keys.hide(modifiers.keys())
}

// BindGamepad binds the buttons of every gamepad to the action: the action is held while any
// of them is held on any gamepad.
func (b *Bindings) BindGamepad(action Action, buttons ...GamepadButton) {
	b.gamepad.bind(action, modifierNone, buttons)
}

// BindStick binds the stick of every gamepad pushed toward the direction to the action: the action
// is held while the stick lies past half way toward it on any gamepad, and pressed as it crosses
// there. DirectionNone binds nothing. It panics with ErrUnknownStick for a stick that is none of
// the sticks.
func (b *Bindings) BindStick(action Action, stick Stick, direction geom.Direction) {
	push := PushOf(stick, direction)
	if push == 0 {
		return
	}

	b.pushes.bind(action, modifierNone, []Push{push})
}

// read adds to the reading the actions the bindings make of the state, and returns the state the
// contexts below are left: the state without every source the bindings bind. The modifiers are
// those held in the state as the bindings are given it.
func (b *Bindings) read(r reading, state State) (reading, State) {
	if b == nil {
		return r, state
	}

	modifiers := modifierAll.held(state.Keys.Held)
	state.Keys = b.keys.read(&r, state.Keys, modifiers)
	state.Mouse.Buttons = b.mouse.read(&r, state.Mouse.Buttons, modifiers)
	for i := range state.Gamepads {
		state.Gamepads[i].Buttons = b.gamepad.read(&r, state.Gamepads[i].Buttons, modifiers)
		state.Gamepads[i].Pushes = b.pushes.read(&r, state.Gamepads[i].Pushes, modifiers)
	}

	return r, state
}

// Modifiers is a set of modifiers, such as ModifierShift|ModifierControl, each held while either
// its left or its right key is held. The zero value is none.
type Modifiers uint8

const (
	// ModifierShift is held by KeyShiftLeft or KeyShiftRight.
	ModifierShift Modifiers = 1 << iota
	// ModifierControl is held by KeyControlLeft or KeyControlRight.
	ModifierControl
	// ModifierAlt is held by KeyAltLeft or KeyAltRight.
	ModifierAlt
	// ModifierMeta is held by KeyMetaLeft or KeyMetaRight.
	ModifierMeta
)

const (
	// modifierNone is no modifier.
	modifierNone Modifiers = 0
	// modifierAll is every modifier.
	modifierAll = ModifierShift | ModifierControl | ModifierAlt | ModifierMeta
)

// modifierKeys are the left and right keys of each modifier, in the order of its bit.
var modifierKeys = [modifierCount][2]Key{
	{KeyShiftLeft, KeyShiftRight},
	{KeyControlLeft, KeyControlRight},
	{KeyAltLeft, KeyAltRight},
	{KeyMetaLeft, KeyMetaRight},
}

// count returns the number of the modifiers. It panics for an unknown modifier.
func (m Modifiers) count() int {
	if m&^modifierAll != 0 {
		panic(errors.Wrap(ErrUnknownModifier).WithField("modifiers", uint8(m)))
	}

	return bits.OnesCount8(uint8(m))
}

// keys returns the keys of the modifiers, the left and the right of each.
func (m Modifiers) keys() Set[Key] {
	var keys Set[Key]
	for i, pair := range modifierKeys {
		if m.includes(1 << i) {
			keys = keys.Add(pair[0]).Add(pair[1])
		}
	}

	return keys
}

// held returns the modifiers of these that one of the keys holds.
func (m Modifiers) held(keys Set[Key]) Modifiers {
	var held Modifiers
	for i, pair := range modifierKeys {
		if m.includes(1<<i) && keys.ContainsAny(pair[0], pair[1]) {
			held |= 1 << i
		}
	}

	return held
}

// includes reports whether every one of the given modifiers is one of these.
func (m Modifiers) includes(modifiers Modifiers) bool {
	return m&modifiers == modifiers
}

// reading is what the contexts read so far make of a tick: the actions held and those whose source
// was pressed.
type reading struct {
	held    Set[Action]
	pressed Set[Action]
}

// sourceBindings is the bindings of one kind of source.
type sourceBindings[E ~uint8] struct {
	// levels are the bindings by the number of modifiers they take, each in the order bound.
	levels [modifierCount + 1][]binding[E]
	// sources are the sources bound, to any action, and the keys of their modifiers.
	sources Set[E]
}

// bind binds each source with the modifiers to the action.
func (s *sourceBindings[E]) bind(action Action, modifiers Modifiers, sources []E) {
	level := modifiers.count()
	for _, source := range sources {
		s.levels[level] = append(s.levels[level], binding[E]{action: action, source: source, modifiers: modifiers})
		s.sources = s.sources.Add(source)
	}
}

// hide adds the sources to those the bindings hide.
func (s *sourceBindings[E]) hide(sources Set[E]) {
	s.sources = s.sources.Union(sources)
}

// read adds to the reading the actions the sources make of the buttons with the modifiers held,
// and returns the buttons without the sources bound. The levels are read from the most modifiers
// down, and a source whose modifiers are held at one level makes no action at the levels below.
func (s sourceBindings[E]) read(r *reading, buttons Buttons[E], held Modifiers) Buttons[E] {
	var matched Set[E]
	for _, level := range slices.Backward(s.levels[:]) {
		var matching Set[E]
		for _, b := range level {
			if !held.includes(b.modifiers) || matched.Contains(b.source) {
				continue
			}
			matching = matching.Add(b.source)
			if buttons.Held.Contains(b.source) {
				r.held = r.held.Add(b.action)
			}
			if buttons.Pressed.Contains(b.source) {
				r.pressed = r.pressed.Add(b.action)
			}
		}
		matched = matched.Union(matching)
	}

	return buttons.without(s.sources)
}

// binding is one source bound with its modifiers to an action.
type binding[E ~uint8] struct {
	action    Action
	source    E
	modifiers Modifiers
}
