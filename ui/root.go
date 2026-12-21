package ui

import (
	"reflect"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/clock"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/snapshot"
	geom "github.com/gravitton/geometry"
)

const (
	// treeOffset and treePrime are the offset basis and the prime of 64-bit FNV-1a, which hashes
	// the shape of a tree.
	treeOffset = 14695981039346656037
	treePrime  = 1099511628211
	// repeatDelay is how many ticks a key is held before it repeats: 400 ms.
	repeatDelay = clock.TickRate * 2 / 5
	// repeatInterval is how many ticks a key held past the delay repeats after: 50 ms.
	repeatInterval = clock.TickRate / 20
)

// Root is the host of a tree of widgets on the screen: it holds the top widget, laid out over the
// whole screen and acted on by the pointer and the keys of a tick, and drawn as it was last laid
// out. The zero value lays out nothing until Child is set.
type Root struct {
	// Theme is how the widgets look where they have no style of their own.
	Theme Theme
	// Child is the top widget, given the whole screen.
	Child Widget
	// Order is the order of the style everything of the interface is drawn in.
	Order int32
	// Backdrop is the color drawn over the whole screen the tree is laid out over, under the tree
	// at its order, so a modal dims what lies beneath it; the zero color, and a root of no child,
	// draw nothing.
	Backdrop draw.Color
	// Unfocusable is whether the interface takes no focus: the keys move none and Focus gives none,
	// so the root never claims the keyboard; for a HUD over a scene that keeps the keys.
	Unfocusable bool
	// Observe is given every event once the handlers are done with it, so IsStopped tells whether
	// one stopped it. The event is the root's own, filled anew for the next, so it is read during
	// the call alone.
	Observe func(event *Event)

	layout    Layout
	painter   Painter
	event     Event
	hovered   Widget
	pressed   [input.MouseButtonMax + 1]Widget
	focused   Widget
	told      Widget
	held      heldKey
	visited   places
	widgets   snapshot.Group
	shape     uint64
	tree      uint64
	measuring bool
	shaper    snapshot.Stream
	shaping   func(pointer any)
	visiting  func(pointer any)
	walking   func(widget Widget)
	owner     *Root
}

// Tick lays the tree out over the screen of the context and hands the handlers the events of the
// tick: the handler under the cursor is entered and the one it leaves left, and for each mouse
// button, the handler under where it went down is pressed, the one pressed dragged while the cursor
// moves with the button held, released, or the one under the cursor where none was, and the one
// under the cursor clicked where it is the one pressed; the handler under the cursor is scrolled by
// the wheel; and the widget with the focus is handed the keys pressed or repeated and the text
// typed, and loses the focus where it is no longer laid out or takes it no longer. A press whose
// button went up in a tick the root did not see is forgotten.
//
//engine:simulation
func (r *Root) Tick(context *engine.Context) {
	r.layout.reset(&r.Theme)

	if r.Child != nil {
		r.layout.Arrange(r.Child, geom.BoxFromSize(context.Screen.Float()))
	}

	mouse := context.Input.Mouse
	target := r.layout.handlerAt(mouse.Cursor)
	hovered := r.widgetOf(target)

	if hovered != r.hovered {
		r.dispatchTo(r.hovered, Event{Kind: EventLeave, Cursor: mouse.Cursor, context: context})
		r.hovered = hovered
		r.dispatchTo(hovered, Event{Kind: EventEnter, Cursor: mouse.Cursor, context: context})
	}

	pressed := -1
	if !mouse.Pressed.IsEmpty() {
		pressed = r.layout.handlerAt(mouse.PressedAt)
	}

	for _, button := range input.MouseButtons() {
		r.tickButton(context, button, pressed, target)
	}

	if !mouse.Wheel.IsZero() {
		r.dispatch(target, Event{Kind: EventScroll, Cursor: mouse.Cursor, Wheel: mouse.Wheel, context: context})
	}

	if r.Unfocusable || !r.layout.isFocusable(r.focused) || r.layout.indexOf(r.focused) < 0 {
		r.focused = nil
	}

	if !r.Unfocusable {
		r.pressKeys(context)
		r.typeText(context)
	}
	r.tellFocus(context)
	r.event = Event{}
}

// Claim returns the mouse while the cursor of the state is over a handler as the last tick laid the
// tree out, or a button pressed on one is still held, and the keyboard and the gamepads while a
// widget has the focus: what the interface takes from the scenes below the one it is in.
//
//engine:simulation
func (r *Root) Claim(state input.State) input.Set[input.Device] {
	var claim input.Set[input.Device]
	if r.focused != nil {
		claim = claim.Add(input.DeviceKeyboard).Add(input.DeviceGamepad)
	}

	if r.layout.handlerAt(state.Mouse.Cursor) >= 0 || r.isPressing(state.Mouse) {
		claim = claim.Add(input.DeviceMouse)
	}

	return claim
}

// Leave hands the hovered handler a leave, forgets the presses and takes the focus away, as if the
// pointer and the keys left the interface, so it is not drawn hovered, pressed or focused while its
// scene does not tick; a scene calls it as it pauses.
//
//engine:simulation
func (r *Root) Leave(context *engine.Context) {
	r.dispatchTo(r.hovered, Event{Kind: EventLeave, Cursor: context.Input.Mouse.Cursor, context: context})
	r.hovered = nil
	r.pressed = [input.MouseButtonMax + 1]Widget{}
	r.focused = nil
	r.held = heldKey{}

	r.tellFocus(context)
	r.event = Event{}
}

// Focus moves the focus to the widget, from the next tick on, unless the root is unfocusable or the
// widget then takes no focus; nil takes it from every widget. A key held stops repeating.
//
//engine:simulation
func (r *Root) Focus(widget Widget) {
	r.focused = widget
	r.held = heldKey{}
}

// Focused returns the widget with the focus, or nil where none has it.
//
//engine:simulation
func (r *Root) Focused() Widget {
	return r.focused
}

// Bounds returns the bounds the last tick gave the widget, and false where it laid out no such
// widget.
//
//engine:simulation
func (r *Root) Bounds(widget Widget) (geom.Box[float64], bool) {
	index := r.layout.indexOf(widget)
	if index < 0 {
		return geom.Box[float64]{}, false
	}

	return r.layout.entries[index].bounds, true
}

// Draw records the tree onto the target as the last tick laid it out, over the backdrop, each
// widget after the one that holds it, and the focus outline around the widget with the focus above
// them all.
func (r *Root) Draw(target engine.Target) {
	r.painter = Painter{target: target, theme: &r.Theme, order: r.Order}
	if r.Backdrop != (draw.Color{}) && len(r.layout.entries) > 0 {
		engine.FillBox(target, r.layout.entries[0].bounds, draw.Style{Order: r.Order, Tint: r.Backdrop})
	}

	for _, entry := range r.layout.entries {
		if entry.isHidden() {
			continue
		}

		r.painter.clip = entry.clipOf()
		entry.widget.Draw(&r.painter, entry.bounds, r.stateOf(entry.widget))
	}

	if index := r.layout.indexOf(r.focused); index >= 0 && !r.layout.entries[index].isHidden() {
		focus := r.Theme.Focus
		entry := r.layout.entries[index]
		r.painter.clip = entry.clipOf()
		r.painter.NineSlice(focus.Outline, entry.bounds.Outset(geom.PadU(focus.Offset)), r.painter.Style(draw.Color{}))
	}
}

// Snapshot passes visit the key held and how long it has been, and the widgets hovered, pressed,
// focused and told they have the focus, each as where the last tick laid it out, so a restore gives
// them back to the widgets laid out in those places, and none to a widget the last tick did not lay
// out. It then passes every widget of the tree that is a Snapshotter, each before those it holds
// as a Container, in the order they are held. A restore puts their state back only into a tree of
// the same shape: widgets of the same types, holding as many as when captured, which pass values
// laid out as those captured; it leaves every widget of a tree of another shape as it is.
//
//engine:simulation
func (r *Root) Snapshot(visit func(pointer any)) {
	visit(&r.held)

	kept := r.placed()
	r.visited = kept
	visit(&r.visited)
	if r.visited != kept {
		r.place(r.visited)
	}

	shape := r.shapeOf()
	r.shape = shape
	visit(&r.shape)
	r.widgets = snapshot.Group{}
	visit(&r.widgets)
	if r.shape == shape {
		r.visitWidgets(visit)
	}
	visit(&r.widgets)
}

// shapeOf returns the hash of the shape of the tree: the type of every widget, how many it holds,
// and the layout of the values each passes.
//
//engine:simulation
func (r *Root) shapeOf() uint64 {
	r.bind()
	r.shaper, r.tree, r.measuring = snapshot.HashLayout(), treeOffset, true
	r.visitWidgets(r.shaping)
	r.measuring = false

	return r.tree ^ r.shaper.Sum()
}

// visitWidgets passes visit every widget of the tree that is a Snapshotter, each before those it
// holds.
//
//engine:simulation
func (r *Root) visitWidgets(visit func(pointer any)) {
	r.bind()
	if r.Child == nil {
		return
	}

	r.visiting = visit
	r.walk(r.Child)
	r.visiting = nil
}

// bind binds the walk and the stream of the shape to this root, once and again for a copy of
// another, so a visit allocates nothing after the first.
//
//engine:simulation
func (r *Root) bind() {
	if r.owner == r {
		return
	}

	r.owner, r.walking, r.shaping = r, r.walk, r.shaper.Visit
}

// walk passes the widget to the visit of the walk where it is a Snapshotter, then walks every
// widget it holds, mixing the type of the widget and the bounds of what it holds into the shape of
// the tree as it measures it.
//
//engine:simulation
func (r *Root) walk(widget Widget) {
	if r.measuring {
		r.mix(reflect.TypeOf(widget).String())
	}
	if snapshotter, ok := widget.(engine.Snapshotter); ok {
		snapshotter.Snapshot(r.visiting)
	}
	if container, ok := widget.(Container); ok {
		r.mixIfMeasuring("(")
		container.VisitChildren(r.walking)
		r.mixIfMeasuring(")")
	}
}

// mixIfMeasuring mixes the text into the shape of the tree while the walk measures it.
//
//engine:simulation
func (r *Root) mixIfMeasuring(text string) {
	if r.measuring {
		r.mix(text)
	}
}

// mix mixes the bytes of the text into the shape of the tree, by 64-bit FNV-1a, the same on every
// architecture.
//
//engine:simulation
func (r *Root) mix(text string) {
	for i := range len(text) {
		r.tree = (r.tree ^ uint64(text[i])) * treePrime
	}
}

// tickButton hands the handlers the events of the mouse button in the tick, given the index of the
// handler under where a press went down and of the one under the cursor: it forgets a press whose
// button went up while the root did not tick, presses the first, drags the handler pressed while
// the cursor moves with the button held, and releases it, or the second where none was pressed,
// clicking the second where it is the one pressed.
//
//engine:simulation
func (r *Root) tickButton(context *engine.Context, button input.MouseButton, pressed, target int) {
	mouse := context.Input.Mouse

	if !mouse.Held.Contains(button) && !mouse.Pressed.Contains(button) && !mouse.Released.Contains(button) {
		r.pressed[button] = nil
		return
	}

	if mouse.Pressed.Contains(button) {
		r.pressed[button] = r.widgetOf(pressed)
		r.focusPressed(r.pressed[button])
		r.dispatch(pressed, Event{Kind: EventPress, Button: button, Cursor: mouse.PressedAt, context: context})
	}

	if r.isDragged(mouse, button) {
		r.dispatch(r.layout.indexOf(r.pressed[button]), Event{Kind: EventDrag, Button: button, Cursor: mouse.Cursor, context: context})
	}

	if mouse.Released.Contains(button) {
		event := Event{Kind: EventRelease, Button: button, Cursor: mouse.Cursor, context: context}
		r.dispatch(r.releasedOf(button, target), event)

		if r.pressed[button] != nil && r.pressed[button] == r.hovered {
			event.Kind = EventClick
			r.dispatch(target, event)
		}

		r.pressed[button] = nil
	}
}

// isPressing reports whether a button pressed on a handler is still held.
//
//engine:simulation
func (r *Root) isPressing(mouse input.Mouse) bool {
	for _, button := range input.MouseButtons() {
		if r.pressed[button] != nil && mouse.Held.Contains(button) {
			return true
		}
	}

	return false
}

// isDragged reports whether the cursor moved while the button pressed on a handler in a tick before
// is held.
//
//engine:simulation
func (r *Root) isDragged(mouse input.Mouse, button input.MouseButton) bool {
	return r.pressed[button] != nil && mouse.Held.Contains(button) && !mouse.Pressed.Contains(button) && !mouse.Delta.IsZero()
}

// releasedOf returns the index of the entry the release of the button goes to: the handler pressed,
// -1 where it is no longer laid out, or the target where none was.
//
//engine:simulation
func (r *Root) releasedOf(button input.MouseButton, target int) int {
	if r.pressed[button] == nil {
		return target
	}

	return r.layout.indexOf(r.pressed[button])
}

// focusPressed moves the focus to the widget pressed where a press focuses it, and takes it from
// every widget otherwise; a key held stops repeating.
//
//engine:simulation
func (r *Root) focusPressed(pressed Widget) {
	r.held = heldKey{}

	if focusing, ok := pressed.(PressFocusable); ok && focusing.IsPressFocusable() && r.layout.isFocusable(pressed) {
		r.focused = pressed
		return
	}

	r.focused = nil
}

// typeText hands the widget with the focus the text typed in the tick.
//
//engine:simulation
func (r *Root) typeText(context *engine.Context) {
	if r.focused == nil || context.Input.Text.IsEmpty() {
		return
	}

	event := Event{Kind: EventText, Text: context.Input.Text, Cursor: context.Input.Mouse.Cursor, context: context}
	r.dispatch(r.layout.indexOf(r.focused), event)
}

// pressKeys hands the widget with the focus each key pressed in the tick, and each button of a
// gamepad as the key it stands for, and moves the focus by those it does not stop: Tab to the next
// widget that takes it, back with Shift, and an arrow or the directional pad to the nearest that
// way. With no focus, a key that moves it gives it to the first. The last of them pressed that is
// no modifier repeats while it is held, after a delay.
//
//engine:simulation
func (r *Root) pressKeys(context *engine.Context) {
	keys := context.Input.Keys
	shifted := keys.Held.ContainsAny(input.KeyShiftLeft, input.KeyShiftRight)

	r.repeatKey(context, shifted)

	if !keys.Pressed.IsEmpty() {
		for _, key := range input.Keys() {
			if !keys.Pressed.Contains(key) {
				continue
			}

			if !key.IsModifier() {
				r.held = heldKey{key: key}
			}
			r.pressKey(context, key, shifted, false)
		}
	}

	for index, gamepad := range context.Input.Gamepads {
		for _, button := range gamepadKeys {
			if gamepad.Pressed.Contains(button.button) {
				r.held = heldKey{key: button.key, gamepad: index, button: button.button}
				r.pressKey(context, button.key, false, false)
			}
		}
		for _, push := range pushKeys {
			if gamepad.Pushes.Pressed.Contains(push.push) {
				r.held = heldKey{key: push.key, gamepad: index, push: push.push}
				r.pressKey(context, push.key, false, false)
			}
		}
	}
}

// repeatKey presses the key held again, as a repeat, where it has been held for the delay and then
// for each interval after it, and forgets it once it is let go.
//
//engine:simulation
func (r *Root) repeatKey(context *engine.Context, shifted bool) {
	if !r.held.isHeld(context.Input) {
		r.held = heldKey{}
		return
	}

	if r.held.tick() {
		r.pressKey(context, r.held.key, shifted, true)
	}
}

// pressKey hands the widget with the focus the key, pressed or repeated, and moves the focus by it
// where the widget does not stop it.
//
//engine:simulation
func (r *Root) pressKey(context *engine.Context, key input.Key, shifted, repeat bool) {
	if r.focused != nil {
		event := Event{Kind: EventKey, Key: key, Repeat: repeat, Cursor: context.Input.Mouse.Cursor, context: context}
		r.dispatch(r.layout.indexOf(r.focused), event)

		if r.event.stopped {
			return
		}
	}

	r.navigate(key, shifted)
}

// navigate moves the focus by the key, backward through Tab with the shift.
//
//engine:simulation
func (r *Root) navigate(key input.Key, shifted bool) {
	switch key {
	case input.KeyTab:
		r.focused = r.layout.focusableAfter(r.focused, shifted)
	case input.KeyArrowUp:
		r.focused = r.layout.focusableToward(r.focused, geom.Vec(0.0, -1))
	case input.KeyArrowDown:
		r.focused = r.layout.focusableToward(r.focused, geom.Vec(0.0, 1))
	case input.KeyArrowLeft:
		r.focused = r.layout.focusableToward(r.focused, geom.Vec(-1.0, 0))
	case input.KeyArrowRight:
		r.focused = r.layout.focusableToward(r.focused, geom.Vec(1.0, 0))
	}
}

// tellFocus hands the widget told it has the focus a blur and the one with it a focus, where the
// focus moved since it was last told.
//
//engine:simulation
func (r *Root) tellFocus(context *engine.Context) {
	if r.focused == r.told {
		return
	}

	cursor := context.Input.Mouse.Cursor

	r.dispatchTo(r.told, Event{Kind: EventBlur, Cursor: cursor, context: context})
	r.told = r.focused
	r.dispatchTo(r.focused, Event{Kind: EventFocus, Cursor: cursor, context: context})
}

// placed returns where the last tick laid out the widgets hovered, pressed, focused and told they
// have the focus.
//
//engine:simulation
func (r *Root) placed() places {
	found := places{
		hovered: r.layout.indexOf(r.hovered),
		focused: r.layout.indexOf(r.focused),
		told:    r.layout.indexOf(r.told),
	}
	for button, widget := range r.pressed {
		found.pressed[button] = r.layout.indexOf(widget)
	}

	return found
}

// place makes the widgets the last tick laid out in the places those hovered, pressed, focused and
// told they have the focus.
//
//engine:simulation
func (r *Root) place(found places) {
	r.hovered = r.widgetOf(found.hovered)
	r.focused = r.widgetOf(found.focused)
	r.told = r.widgetOf(found.told)
	for button, index := range found.pressed {
		r.pressed[button] = r.widgetOf(index)
	}
}

// widgetOf returns the widget of the entry at the index, or nil for -1 and for an index past the
// entries.
//
//engine:simulation
func (r *Root) widgetOf(index int) Widget {
	if index < 0 || index >= len(r.layout.entries) {
		return nil
	}

	return r.layout.entries[index].widget
}

// dispatchTo hands the event to the widget alone, where it is one.
//
//engine:simulation
func (r *Root) dispatchTo(widget Widget, event Event) {
	if widget == nil {
		return
	}

	r.event = event
	r.event.Target = widget
	r.event.theme = &r.Theme
	if index := r.layout.indexOf(widget); index >= 0 {
		r.event.Bounds = r.layout.entries[index].bounds
	}

	if handler, ok := widget.(Handler); ok {
		handler.Handle(&r.event)
	}

	r.observe(&r.event)
}

// dispatch hands the event to the handler of the entry at the index, and then to each handler
// holding it until one stops it, where the index is not -1.
//
//engine:simulation
func (r *Root) dispatch(index int, event Event) {
	if index < 0 {
		return
	}

	r.event = event
	r.event.Target = r.layout.entries[index].widget
	r.event.theme = &r.Theme
	r.event.Bounds = r.layout.entries[index].bounds

	for i := index; i >= 0 && !r.event.stopped; i = r.layout.entries[i].parent {
		if handler, ok := r.layout.entries[i].widget.(Handler); ok {
			handler.Handle(&r.event)
		}
	}

	r.observe(&r.event)
}

// observe hands the event to Observe, where it is set.
//
//engine:simulation
func (r *Root) observe(event *Event) {
	if r.Observe != nil {
		r.Observe(event)
	}
}

// stateOf returns the state the pointer and the focus leave the widget in.
func (r *Root) stateOf(widget Widget) State {
	var state State
	if widget == r.focused {
		state |= StateFocused
	}

	if widget != r.hovered {
		return state
	}

	if widget == r.pressed[input.MouseButtonLeft] {
		return state | StateHovered | StatePressed
	}

	return state | StateHovered
}

// gamepadKey is a button of a gamepad and the key the interface takes it for.
type gamepadKey struct {
	button input.GamepadButton
	key    input.Key
}

// gamepadKeys are the buttons of a gamepad the interface takes for keys: the directional pad for
// the arrows, and the south button for Enter.
var gamepadKeys = [...]gamepadKey{
	{input.GamepadButtonDpadUp, input.KeyArrowUp},
	{input.GamepadButtonDpadDown, input.KeyArrowDown},
	{input.GamepadButtonDpadLeft, input.KeyArrowLeft},
	{input.GamepadButtonDpadRight, input.KeyArrowRight},
	{input.GamepadButtonSouth, input.KeyEnter},
}

// pushKey is a push of a stick and the key the interface takes it for.
type pushKey struct {
	push input.Push
	key  input.Key
}

// pushKeys are the pushes of a stick the interface takes for keys: the left stick toward the four
// sides for the arrows.
var pushKeys = [...]pushKey{
	{input.PushOf(input.StickLeft, geom.DirectionUp), input.KeyArrowUp},
	{input.PushOf(input.StickLeft, geom.DirectionDown), input.KeyArrowDown},
	{input.PushOf(input.StickLeft, geom.DirectionLeft), input.KeyArrowLeft},
	{input.PushOf(input.StickLeft, geom.DirectionRight), input.KeyArrowRight},
}

// places are where the last tick laid out the widgets the root keeps, each the index of its entry,
// or -1 for none.
type places struct {
	hovered int
	pressed [input.MouseButtonMax + 1]int
	focused int
	told    int
}

// heldKey is the key the root repeats while it is held, pressed on the keyboard or standing for a
// button or a push of a gamepad, and how many ticks it has been held since it was pressed. The zero
// value holds no key.
type heldKey struct {
	key     input.Key
	gamepad int
	button  input.GamepadButton
	push    input.Push
	ticks   int
}

// isHeld reports whether the key is still held in the state, on its gamepad where it stands for a
// button.
//
//engine:simulation
func (h *heldKey) isHeld(state input.State) bool {
	if !h.button.IsNone() {
		return state.Gamepads[h.gamepad].Held.Contains(h.button)
	}
	if h.push != 0 {
		return state.Gamepads[h.gamepad].Pushes.Held.Contains(h.push)
	}

	return state.Keys.Held.Contains(h.key)
}

// tick counts one more tick held, and reports whether the key repeats in it.
//
//engine:simulation
func (h *heldKey) tick() bool {
	h.ticks++

	return h.ticks >= repeatDelay && (h.ticks-repeatDelay)%repeatInterval == 0
}
