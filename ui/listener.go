package ui

import geom "github.com/gravitton/geometry"

// Listener is one child given the bounds of the listener, whose events, and the presses, releases
// and clicks its child leaves to it, are handed to a function.
type Listener struct {
	// Child is the widget listened over.
	Child Widget
	// OnEvent is called with every event reaching the listener.
	OnEvent func(event *Event)
}

// Measure returns the size the child asks for.
//
//engine:simulation
func (l *Listener) Measure(layout *Layout, available geom.Size[float64]) geom.Size[float64] {
	if l.Child == nil {
		return geom.Size[float64]{}
	}

	return layout.Measure(l.Child, available)
}

// Arrange places the child over the bounds of the listener.
//
//engine:simulation
func (l *Listener) Arrange(layout *Layout, bounds geom.Box[float64]) {
	if l.Child == nil {
		return
	}

	layout.Arrange(l.Child, bounds)
}

// VisitChildren passes visit the child, where there is one.
//
//engine:simulation
func (l *Listener) VisitChildren(visit func(widget Widget)) {
	if l.Child != nil {
		visit(l.Child)
	}
}

// Draw records nothing: a listener is only where its child is.
func (l *Listener) Draw(*Painter, geom.Box[float64], State) {
}

// Handle calls OnEvent with the event, where it is set.
//
//engine:simulation
func (l *Listener) Handle(event *Event) {
	if l.OnEvent != nil {
		l.OnEvent(event)
	}
}
