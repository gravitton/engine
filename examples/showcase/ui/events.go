package main

import (
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
	geom "github.com/gravitton/geometry"
)

// logLines is how many events the log keeps.
const logLines = 40

// eventLog is the presses, releases and clicks the interface saw, the latest first.
type eventLog struct {
	lines [logLines]ui.Label
}

// observe puts the event at the top of the log where it is a press, a release or a click.
//
//engine:simulation
func (l *eventLog) observe(event *ui.Event) {
	if event.Kind != ui.EventPress && event.Kind != ui.EventRelease && event.Kind != ui.EventClick {
		return
	}

	for i := len(l.lines) - 1; i > 0; i-- {
		l.lines[i].Text = l.lines[i-1].Text
	}
	l.lines[0].Text = l.describe(event)
}

// describe returns what the event was, and whether a handler stopped it.
//
//engine:simulation
func (l *eventLog) describe(event *ui.Event) string {
	if event.IsStopped() {
		return event.Kind.String() + " " + event.Button.String() + ", stopped"
	}

	return event.Kind.String() + " " + event.Button.String()
}

// events returns the page of the events: a button, a disabled one and a box a listener hears with
// every mouse button, beside the log of what they were handed.
func (s *showcase) events() ui.Widget {
	lines := &ui.Column{Align: ui.AlignStart}
	for i := range s.log.lines {
		s.log.lines[i] = ui.Label{Text: "-", Style: &s.theme.muted}
		lines.Children = append(lines.Children, &s.log.lines[i])
	}

	s.listened = ui.Listener{Child: s.chip("any button", &s.theme.tall), OnEvent: func(event *ui.Event) {
		if event.Kind == ui.EventClick && event.Button != input.MouseButtonLeft {
			event.Stop()
		}
	}}

	return &ui.Row{
		Children: []ui.Widget{
			s.card("handlers", &ui.Column{
				Children: []ui.Widget{
					&ui.Button{Text: "Stops its left clicks"},
					&ui.Button{Text: "Disabled, stops none", Disabled: true},
					&s.listened,
				},
				Spacing: spacing,
				Align:   ui.AlignStart,
			}),
			s.card("what the root observed", &ui.Scroll{Child: lines, Size: geom.Sz(260.0, 190)}),
		},
		Spacing: spacing,
		Align:   ui.AlignStart,
	}
}
