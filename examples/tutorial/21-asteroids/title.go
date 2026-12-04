package main

import (
	"fmt"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/scene"
	"github.com/gravitton/engine/snapshot"
	geom "github.com/gravitton/geometry"
)

const (
	titleScale = 6
	titleBlink = 30
)

// title waits for the player to start a game, fading into it, and shows how the last one ended
// once there is one, and the best score once one is kept.
type title struct {
	game   *game
	result string
	ticks  int
}

//engine:simulation
func (t *title) Snapshot(stream *snapshot.Stream) {
	stream.Value(&t.ticks)
}

//engine:simulation
func (t *title) Tick(context *engine.Context) {
	t.ticks++

	keys, buttons := context.Input.Keys.Pressed, context.Input.Mouse.Buttons.Pressed
	switch {
	case keys.Contains(input.KeyEscape):
		context.Scenes.Pop()
	case keys.ContainsAny(input.KeySpace, input.KeyEnter) || buttons.Contains(input.MouseButtonLeft):
		context.Scenes.Push(&scene.Fade{Next: newPlay(t.game), Ticks: fadeTicks, Color: black}, engine.KeepBelowDrawn)
	}
}

func (t *title) Draw(screen *engine.Screen, _ float64) {
	screen.Clear(background)
	middle := screen.Bounds().Center()

	t.game.centered(screen, "ASTEROIDS", middle.Add(geom.Vec(0.0, -70)), titleScale, white)
	if t.ticks/titleBlink%2 == 0 {
		t.game.centered(screen, "PRESS SPACE OR CLICK", middle.Add(geom.Vec(0.0, 20)), 2, gold)
	}
	if t.result != "" {
		t.game.centered(screen, t.result, middle.Add(geom.Vec(0.0, 70)), 2, muted)
	}
	if t.game.best > 0 {
		t.game.centered(screen, fmt.Sprintf("BEST %d", t.game.best), middle.Add(geom.Vec(0.0, 100)), 2, muted)
	}
}
