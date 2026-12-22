//engine:simulation

package ui

import (
	"strconv"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// Event is what the pointer, the keys or the text typed did to a handler in a tick, handed to its
// target and then to each handler holding it, until one stops it, but for an enter, a leave, a
// focus or a blur, handed to its target alone.
type Event struct {
	// Kind is what happened to the target.
	Kind EventKind
	// Target is the handler the event is about, the first handed it: the one entered, left,
	// pressed or clicked, the one released, which is the one pressed where there was one, and the
	// one with the focus for a key or a text.
	Target Widget
	// Bounds are the bounds the tick gave the target, or the zero box for one no longer laid out.
	Bounds geom.Box[float64]

	// Cursor is where the pointer is, or where the button went down for a press.
	Cursor geom.Point[float64]
	// Button is the mouse button pressed, dragged, released or clicked; MouseButtonNone for any
	// other.
	Button input.MouseButton
	// Wheel is how far the wheel scrolled for a scroll event, in notches, with positive Y scrolling
	// up; nothing for any other.
	Wheel geom.Vector[float64]

	// Key is the key pressed for a key event; KeyNone for any other.
	Key input.Key
	// Repeat is whether a key event repeats a key held past a delay rather than pressed, which
	// activates nothing; false for any other.
	Repeat bool
	// Text is the text typed for a text event; no text for any other.
	Text input.Text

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

// isActivation reports whether the event activates its target: a click of the left button, or
// Enter, Numpad Enter or Space pressed, not repeated, while the target has the focus.
func (e *Event) isActivation() bool {
	switch e.Kind {
	case EventClick:
		return e.Button == input.MouseButtonLeft
	case EventKey:
		if e.Repeat {
			return false
		}

		return e.Key == input.KeyEnter || e.Key == input.KeyNumpadEnter || e.Key == input.KeySpace
	default:
		return false
	}
}

// EventKind is what happened to a handler: what the pointer, the keys or the focus did.
type EventKind uint8

const (
	// EventEnter is the event of the pointer moving over the target, handed to it alone.
	EventEnter EventKind = iota
	// EventLeave is the event of the pointer moving off the target, handed to it alone.
	EventLeave
	// EventPress is the event of a button going down over the target.
	EventPress
	// EventRelease is the event of a button going up, handed to the target it went down over, or
	// to the one under the cursor where it went down over none.
	EventRelease
	// EventClick is the event of a button going up over the target it went down over.
	EventClick
	// EventDrag is the event of the cursor moving while a button pressed on the target in a tick
	// before is held, handed to it wherever the cursor is.
	EventDrag
	// EventScroll is the event of the wheel scrolled while the pointer is over the target.
	EventScroll
	// EventFocus is the event of the target taking the focus, handed to it alone.
	EventFocus
	// EventBlur is the event of the target losing the focus, handed to it alone.
	EventBlur
	// EventKey is the event of a key pressed while the target has the focus.
	EventKey
	// EventText is the event of the text typed while the target has the focus.
	EventText
)

// String returns the name of the kind without its Event prefix, such as "Press", and the type with
// the number for a value that is none of the constants, such as "EventKind(99)".
func (k EventKind) String() string {
	switch k {
	case EventEnter:
		return "Enter"
	case EventLeave:
		return "Leave"
	case EventPress:
		return "Press"
	case EventRelease:
		return "Release"
	case EventClick:
		return "Click"
	case EventDrag:
		return "Drag"
	case EventScroll:
		return "Scroll"
	case EventFocus:
		return "Focus"
	case EventBlur:
		return "Blur"
	case EventKey:
		return "Key"
	case EventText:
		return "Text"
	default:
		return "EventKind(" + strconv.Itoa(int(k)) + ")"
	}
}
