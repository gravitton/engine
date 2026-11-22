package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
)

// pause stands over the play, frozen and dimmed beneath it and its mix lowered, until the player
// goes back to it or ends the game.
type pause struct {
	play *play
}

// Enter lowers the mix.
func (p pause) Enter(*engine.Context) error {
	p.play.game.lower(pauseLower)

	return nil
}

// Exit brings the mix back.
func (p pause) Exit(*engine.Context) {
	p.play.game.lower(0)
}

func (p pause) Tick(context *engine.Context) {
	keys := context.Input.Keys.Pressed
	switch {
	case keys.Contains(input.KeyEscape) || keys.Contains(input.KeyP):
		context.Scenes.Pop()
	case keys.Contains(input.KeyQ):
		p.play.end(context, "GAME ENDED")
	}
}

func (p pause) Draw(screen *engine.Screen, _ float64) {
	g := p.play.game
	playfield := g.fit(screen.Size())

	screen.Sprite(unit, playfield.Multiply(field.Matrix()), draw.Style{Tint: shade, Order: orderShade})
	g.centered(screen, playfield, g.font, "PAUSED", 70, white)
	g.centered(screen, playfield, g.font, "ESC TO RESUME - Q TO END THE GAME", 95, muted)
}
