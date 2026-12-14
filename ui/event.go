//engine:simulation

package ui

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// Event is what the pointer did to a handler in a tick, handed to its target and then to each
// handler holding it, until one stops it, but for an enter or a leave, handed to its target alone.
type Event struct {
	// Kind is what the pointer did.
	Kind EventKind
	// Target is the handler the event is about, the first handed it: the one entered, left,
	// pressed or clicked, and the one released, which is the one pressed where there was one.
	Target Widget
	// Button is the mouse button pressed, dragged, released or clicked; MouseButtonNone for an
	// enter or a leave.
	Button input.MouseButton
	// Cursor is where the pointer is, or where the button went down for a press.
	Cursor geom.Point[float64]
	// Bounds are the bounds the tick gave the target, or the zero box for one no longer laid out.
	Bounds geom.Box[float64]

	context *engine.Context
	theme   *Theme
	stopped bool
}

// Context returns the context of the tick the event happens in.
func (e *Event) Context() *engine.Context {
	return e.context
}

// Theme returns the theme of the root.
func (e *Event) Theme() *Theme {
	return e.theme
}

// Stop keeps the event from the handlers holding the one handling it.
func (e *Event) Stop() {
	e.stopped = true
}

// IsStopped reports whether a handler stopped the event.
func (e *Event) IsStopped() bool {
	return e.stopped
}

// EventKind is what the pointer did to a handler.
type EventKind uint8

const (
	// EventEnter is the event of the pointer moving over the target, handed to it alone.
	EventEnter EventKind = iota
	// EventLeave is the event of the pointer moving off the target, handed to it alone.
	EventLeave
	// EventPress is the event of a button going down over the target.
	EventPress
	// EventDrag is the event of the cursor moving while a button pressed on the target in a tick
	// before is held, handed to it wherever the cursor is.
	EventDrag
	// EventRelease is the event of a button going up, handed to the target it went down over, or
	// to the one under the cursor where it went down over none.
	EventRelease
	// EventClick is the event of a button going up over the target it went down over.
	EventClick
)

// String returns the name of the kind.
func (k EventKind) String() string {
	switch k {
	case EventEnter:
		return "enter"
	case EventLeave:
		return "leave"
	case EventPress:
		return "press"
	case EventDrag:
		return "drag"
	case EventRelease:
		return "release"
	case EventClick:
		return "click"
	default:
		return "unknown"
	}
}
