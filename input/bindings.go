//engine:simulation

package input

// Bindings is one context of input: the keys and mouse buttons that make each action. A source may
// make several actions, and an action be made by several sources. Its zero value binds nothing.
type Bindings struct {
	keys         sourceBindings[Key]
	mouseButtons sourceBindings[MouseButton]
}

// BindKeys binds the keys to the action: the action is held while any of them is held.
func (b *Bindings) BindKeys(action Action, keys ...Key) {
	b.keys.bind(action, keys)
}

// BindMouseButtons binds the mouse buttons to the action: the action is held while any of them is
// held.
func (b *Bindings) BindMouseButtons(action Action, buttons ...MouseButton) {
	b.mouseButtons.bind(action, buttons)
}

// read adds to the reading the actions the bindings make of the state, and returns the state the
// contexts below are left: the state without every source the bindings bind.
func (b *Bindings) read(r reading, state State) (reading, State) {
	state.Keys = b.keys.read(&r, state.Keys)
	state.Mouse.Buttons = b.mouseButtons.read(&r, state.Mouse.Buttons)

	return r, state
}

// reading is what the contexts read so far make of a tick: the actions held and those whose source
// was pressed.
type reading struct {
	held    Set[Action]
	pressed Set[Action]
}

// sourceBindings is the bindings of one kind of source.
type sourceBindings[E ~uint8] struct {
	// bindings are the sources bound to each action, in the order bound.
	bindings []binding[E]
	// sources are the sources bound, to any action.
	sources Set[E]
}

// bind binds each source to the action.
func (s *sourceBindings[E]) bind(action Action, sources []E) {
	for _, source := range sources {
		s.bindings = append(s.bindings, binding[E]{action: action, source: source})
		s.sources = s.sources.Add(source)
	}
}

// read adds to the reading the actions the sources make of the buttons, and returns the buttons
// without the sources bound.
func (s sourceBindings[E]) read(r *reading, buttons Buttons[E]) Buttons[E] {
	for _, b := range s.bindings {
		if buttons.Held.Contains(b.source) {
			r.held = r.held.Add(b.action)
		}
		if buttons.Pressed.Contains(b.source) {
			r.pressed = r.pressed.Add(b.action)
		}
	}

	return buttons.without(s.sources)
}

// binding is one source bound to an action.
type binding[E ~uint8] struct {
	action Action
	source E
}
