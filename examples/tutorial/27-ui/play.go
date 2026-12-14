package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/ui"
)

// play is where the game would be: a line telling how to return to the title, by Escape or the
// east button of a gamepad.
type play struct {
	root     ui.Root
	bindings *input.Bindings
}

// newPlay returns the screen of play.
func newPlay(game *app) *play {
	return &play{
		root:     ui.Root{Theme: game.theme.Theme, Unfocusable: true, Child: &ui.Anchor{Child: &ui.Label{Text: "The game plays here: Escape returns to the title."}}},
		bindings: backBindings(),
	}
}

func (p *play) Bindings() *input.Bindings {
	return p.bindings
}

//engine:simulation
func (p *play) Tick(context *engine.Context) {
	if context.Actions.Pressed.Contains(back) {
		context.Scenes.Pop()
	}

	p.root.Tick(context)
}

func (p *play) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)
	p.root.Draw(screen)
}
