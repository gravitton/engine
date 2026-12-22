package debug

import (
	"math"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/input"
)

// Loop plays the history of the game over and over while it loops, from the oldest tick kept to the
// newest and round again, each tick run again on the input it was given: the last seconds before a
// bug, seen again and again while the code that causes it is edited and the game rebuilt. It is a
// scene a game pushes above its play and its other tools, keeping them drawn and ticking beneath,
// so its toggle key reaches it whatever they take, and the play goes on live from where the loop
// stood once it stops. While it loops, every scene beneath it shows the history, a tool as it stood
// then, and what is pressed or typed into them is undone with the tick; a rebuild plays the run
// again and loops on under the new code. It needs a history, Config.History; with none it plays
// nothing. Its zero value is stopped and toggled by F5.
type Loop struct {
	// Toggle is the key that starts and stops the loop; KeyNone takes F5.
	Toggle input.Key

	looping bool
}

// IsLooping reports whether the loop plays the history.
func (l *Loop) IsLooping() bool {
	return l.looping
}

// Tick starts or stops the loop where its toggle is pressed, and steps the history a tick forward
// while it loops, back to the oldest tick kept from the newest; a tick run again is left alone,
// since it ran live.
//
//engine:simulation
func (l *Loop) Tick(context *engine.Context) {
	if context.Timeline.IsRerun() {
		return
	}
	if context.Input.Keys.Pressed.Contains(l.toggle()) {
		l.looping = !l.looping
	}
	if !l.looping {
		return
	}

	timeline := context.Timeline
	if timeline.Cursor() == timeline.Len()-1 {
		timeline.Step(math.MinInt)
		return
	}

	timeline.Step(1)
}

// Draw records nothing: the play draws the history as it stands.
func (l *Loop) Draw(*engine.Screen, float64) {
}

// toggle returns the key that starts and stops the loop.
//
//engine:simulation
func (l *Loop) toggle() input.Key {
	if l.Toggle.IsNone() {
		return input.KeyF5
	}

	return l.Toggle
}
