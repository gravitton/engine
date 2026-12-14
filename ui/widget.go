package ui

import geom "github.com/gravitton/geometry"

// Widget is a part of the tree of an interface: what it asks for and what it draws. A widget may
// also be an Arranger and a Handler.
type Widget interface {
	// Measure returns the size the widget asks for within the available size.
	Measure(layout *Layout, available geom.Size[float64]) geom.Size[float64]
	// Draw records the widget within its bounds, as it looks in the state.
	Draw(painter *Painter, bounds geom.Box[float64], state State)
}

// Arranger is a widget of children, which it places within its own bounds.
type Arranger interface {
	// Arrange gives each child its bounds through the layout, within the bounds of the widget.
	Arrange(layout *Layout, bounds geom.Box[float64])
}

// Handler is a widget the pointer hits: the events of the pointer over it are handed to it, and
// then, but for an enter or a leave, to each handler holding it, until one stops them.
type Handler interface {
	// Handle acts on the event, within the tick it happens in. The event is read during the call
	// alone.
	Handle(event *Event)
}

// Focusable is a handler the keys can give the focus to, which is handed the keys pressed while it
// has it. A widget that is no Handler takes no focus.
type Focusable interface {
	// IsFocusable reports whether the widget takes the focus now, false for one disabled.
	IsFocusable() bool
}

// PressFocusable is a focusable widget a press gives the focus to, as a text field takes it to be
// typed into; a press takes the focus from every other widget.
type PressFocusable interface {
	// FocusesOnPress reports whether a press gives the widget the focus.
	FocusesOnPress() bool
}
