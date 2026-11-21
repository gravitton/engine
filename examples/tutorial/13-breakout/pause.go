package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// pause stands over the play, frozen and dimmed beneath it, until the player goes back to it or
// ends the game.
type pause struct {
	play *play
}

func (p pause) Tick(context *engine.Context) {
	keys := context.Input.Keys.Pressed
	switch {
	case keys.Contains(input.KeyEscape) || keys.Contains(input.KeyP):
		context.Scenes.Pop()
	case keys.Contains(input.KeyQ):
		context.Scenes.Pop()
		p.play.end(context, "GAME ENDED")
	}
}

func (p pause) Draw(screen *engine.Screen, _ float64) {
	g := p.play.game
	playfield := g.fit(screen.Size()).Cast[float32]()

	screen.Sprite(draw.SolidSprite(geom.SzU(1)), playfield.Multiply(field.Matrix().Cast[float32]()), draw.Style{Tint: draw.NRGBA(0, 0, 0, 160), Order: orderShade})
	g.centered(screen, playfield, g.font, "PAUSED", 70, draw.Color{})
	g.centered(screen, playfield, g.font, "ESC TO RESUME - Q TO END THE GAME", 95, draw.RGB(160, 170, 200))
}
