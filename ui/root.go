package ui

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// Root is the host of a tree of widgets on the screen: it holds the top widget, laid out over the
// whole screen and acted on by the pointer of a tick, and drawn as it was last laid out. The zero
// value lays out nothing until Child is set.
type Root struct {
	// Theme is how the widgets look where they have no style of their own.
	Theme Theme
	// Child is the top widget, given the whole screen.
	Child Widget
	// Order is the order of the style everything of the interface is drawn in.
	Order int32
	// Observe is given every event once the handlers are done with it, so IsStopped tells whether
	// one stopped it; nil observes nothing. The event is the root's own, filled anew for the next,
	// so it is read during the call alone.
	Observe func(event *Event)

	layout  Layout
	painter Painter
	event   Event
	hovered Widget
	pressed [input.MouseButtonMax + 1]Widget
}

// Tick lays the tree out over the screen of the context and hands the handlers the events of the
// pointer in the tick: the handler under the cursor is entered and the one it leaves left, and for
// each mouse button, the handler under where it went down is pressed, the one pressed dragged while
// the cursor moves with the button held, released, or the one under the cursor where none was, and
// the one under the cursor clicked where it is the one pressed. A press whose button went up in a
// tick the root did not see is forgotten.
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
}

// Claim returns the mouse while the cursor of the state is over a handler as the last tick laid the
// tree out, or a button pressed on one is still held, and nothing otherwise: what the interface
// takes from the scenes below the one it is in.
//
//engine:simulation
func (r *Root) Claim(state input.State) input.Set[input.Device] {
	if r.layout.handlerAt(state.Mouse.Cursor) >= 0 || r.isPressing(state.Mouse) {
		return input.SetOf(input.DeviceMouse)
	}

	return input.Set[input.Device]{}
}

// Leave hands the hovered handler a leave and forgets the presses, as if the pointer left the
// interface, so it is not drawn hovered or pressed while its scene does not tick; a scene calls it
// as it pauses.
//
//engine:simulation
func (r *Root) Leave(context *engine.Context) {
	r.dispatchTo(r.hovered, Event{Kind: EventLeave, Cursor: context.Input.Mouse.Cursor, context: context})
	r.hovered = nil
	r.pressed = [input.MouseButtonMax + 1]Widget{}
}

// Hovered returns the handler the pointer was over at the last tick, or nil where it was over none.
func (r *Root) Hovered() Widget {
	return r.hovered
}

// Bounds returns the bounds the last tick gave the widget, and false where it laid out no such
// widget.
func (r *Root) Bounds(widget Widget) (geom.Box[float64], bool) {
	index := r.layout.indexOf(widget)
	if index < 0 {
		return geom.Box[float64]{}, false
	}

	return r.layout.entries[index].bounds, true
}

// Draw records the tree onto the target as the last tick laid it out, each widget after the one
// that holds it.
func (r *Root) Draw(target engine.Target) {
	r.painter = Painter{target: target, theme: &r.Theme, order: r.Order}

	for _, entry := range r.layout.entries {
		entry.widget.Draw(&r.painter, entry.bounds, r.stateOf(entry.widget))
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

// widgetOf returns the widget of the entry at the index, or nil for -1.
//
//engine:simulation
func (r *Root) widgetOf(index int) Widget {
	if index < 0 {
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

// stateOf returns the state the pointer leaves the widget in.
func (r *Root) stateOf(widget Widget) State {
	if widget != r.hovered {
		return 0
	}
	if widget == r.pressed[input.MouseButtonLeft] {
		return StateHovered | StatePressed
	}

	return StateHovered
}
