package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/ui"
)

// popup is a question above the screen it is pushed over, dimmed and drawn beneath it, answered by
// its yes and no buttons.
type popup struct {
	root      ui.Root
	yes       ui.Button
	no        ui.Button
	confirmed func(context *engine.Context)
}

// newPopup returns the popup of the question, which calls confirmed once it is closed by yes.
func newPopup(theme *theme, question string, confirmed func(context *engine.Context)) *popup {
	p := &popup{confirmed: confirmed}
	p.yes = ui.Button{Text: "Yes", OnClick: p.confirm}
	p.no = ui.Button{Text: "No", OnClick: p.close}
	p.root = ui.Root{Theme: theme.Theme, Child: &ui.Panel{Style: &theme.dim, Child: &ui.Anchor{Child: &ui.Panel{Child: &ui.Column{
		Children: []ui.Widget{
			&ui.Label{Text: question},
			&ui.Row{Children: []ui.Widget{&p.yes, &p.no}, Spacing: spacing},
		},
		Spacing: spacing,
	}}}}}

	return p
}

// Enter gives the focus to no, the answer that changes nothing.
//
//engine:simulation
func (p *popup) Enter(*engine.Context) error {
	p.root.Focus(&p.no)

	return nil
}

//engine:simulation
func (p *popup) Tick(context *engine.Context) {
	p.root.Tick(context)
}

func (p *popup) Draw(screen *engine.Screen, _ float64) {
	p.root.Draw(screen)
}

//engine:simulation
func (p *popup) confirm(event *ui.Event) {
	p.close(event)
	p.confirmed(event.Context())
}

//engine:simulation
func (p *popup) close(event *ui.Event) {
	event.Context().Scenes.Pop()
}
