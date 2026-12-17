//engine:simulation

package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
)

// pause is a menu above the play, dimmed and drawn beneath it and standing still: to go on, by its
// button, Escape or the east button of a gamepad, to change the settings, and to leave the run for
// the title.
type pause struct {
	game     *game
	root     ui.Root
	bindings *input.Bindings
	dim      ui.Panel
	name     ui.Label
	resume   ui.Button
	settings ui.Button
	leave    ui.Button
}

// newPause returns the pause of the game.
func newPause(g *game) *pause {
	p := &pause{game: g, bindings: backBindings()}
	p.resume = ui.Button{Text: "Resume", OnClick: p.resumeGame}
	p.settings = ui.Button{Text: "Settings", OnClick: p.openSettings}
	p.leave = ui.Button{Text: "Title", OnClick: p.leaveGame}
	p.name = ui.Label{Text: "Paused"}
	p.dim = ui.Panel{Child: &ui.Anchor{Child: &ui.Panel{Child: &ui.Column{
		Children: []ui.Widget{&p.name, &p.resume, &p.settings, &p.leave},
		Spacing:  spacing,
		Align:    ui.AlignFill,
	}}}}
	p.root = ui.Root{Child: &p.dim}

	return p
}

// Enter gives the focus to the resume button, so the keys and a gamepad start at it.
func (p *pause) Enter(*engine.Context) error {
	p.root.Focus(&p.resume)

	return nil
}

// Pause lets go of the pointer and the focus as the settings go above the pause.
func (p *pause) Pause(context *engine.Context) {
	p.root.Leave(context)
}

// Resume gives the focus back to the resume button.
func (p *pause) Resume(*engine.Context) {
	p.root.Focus(&p.resume)
}

func (p *pause) Bindings() *input.Bindings {
	return p.bindings
}

// Tick leaves the pause on its action, and lays it out in the theme loaded last and handles its
// input.
func (p *pause) Tick(context *engine.Context) {
	if context.Actions.Pressed.Contains(back) {
		context.Scenes.Pop()
	}

	look := p.game.theme.Get(p.game.assets)
	p.root.Theme, p.dim.Style, p.name.Style = look.Theme, &look.dim, &look.title
	p.root.Tick(context)
}

func (p *pause) Draw(screen *engine.Screen, _ float64) {
	p.root.Draw(screen)
}

func (p *pause) resumeGame(event *ui.Event) {
	event.Context().Scenes.Pop()
}

func (p *pause) openSettings(event *ui.Event) {
	event.Context().Scenes.Push(p.game.settings, engine.KeepNone)
}

// leaveGame leaves the run, the play and its tools with it, for the title alone.
func (p *pause) leaveGame(event *ui.Event) {
	event.Context().Scenes.Reset(p.game.title.after(""))
}
