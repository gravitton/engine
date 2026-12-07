//engine:simulation

package main

import (
	"github.com/gravitton/engine"
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/scene"
	"github.com/gravitton/engine/snapshot"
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

func (t *title) Snapshot(stream *snapshot.Stream) {
	stream.Value(&t.ticks)
}

func (t *title) Tick(context *engine.Context) {
	t.ticks++

	keys, buttons := context.Input.Keys.Pressed, context.Input.Mouse.Pressed
	switch {
	case keys.Contains(input.KeyEscape):
		context.Scenes.Pop()
	case keys.ContainsAny(input.KeySpace, input.KeyEnter) || buttons.Contains(input.MouseButtonLeft):
		context.Scenes.Push(&scene.Fade{Next: newPlay(t.game), Ticks: fadeTicks, Color: black}, engine.KeepBelowDrawn)
	}
}
