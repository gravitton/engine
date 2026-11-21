package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/input"
)

const blinkTicks = 30

// title waits for the player to start a game, showing how the last one ended once there is one.
type title struct {
	game   *game
	result string
	ticks  int
}

func (t *title) Tick(context *engine.Context) {
	t.ticks++

	keys, buttons := context.Input.Keys.Pressed, context.Input.Mouse.Buttons.Pressed
	t.game.turnVolume(keys)
	switch {
	case keys.Contains(input.KeyEscape):
		context.Scenes.Pop()
	case keys.Contains(input.KeySpace) || keys.Contains(input.KeyEnter) || buttons.Contains(input.MouseButtonLeft):
		context.Scenes.Replace(newPlay(t.game), engine.KeepNone)
	}
}

func (t *title) Draw(screen *engine.Screen, _ float64) {
	g := t.game
	playfield := g.clear(screen)

	g.centered(screen, playfield, g.heading, "BREAKOUT", 36, draw.RGB(255, 208, 96))
	if t.ticks/blinkTicks%2 == 0 {
		g.centered(screen, playfield, g.font, "PRESS SPACE OR CLICK", 95, draw.Color{})
	}
	if t.result != "" {
		g.centered(screen, playfield, g.font, t.result, 130, draw.RGB(160, 170, 200))
	}
}
