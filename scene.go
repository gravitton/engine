package engine

import (
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/snapshot"
)

// Scene is what a game runs: a simulation advanced in ticks of a fixed duration, and its
// presentation.
type Scene interface {
	// Tick advances the simulation by one tick, while the scene is the top scene or one the scenes
	// above it keep ticking, after the scenes it keeps ticking below it.
	Tick(context *Context)
	// Draw records what the scene presents onto the screen, once per display frame while it is the
	// top scene or one the scenes above it keep drawn. A scene that ticks is given alpha, the
	// fraction of a tick past its last tick in [0, 1), to interpolate between the state of its
	// last two ticks; one that does not is given 1, its last state, so it stands still, and is
	// given 1 until it ticks again once it does, so it never steps back. It changes nothing a
	// later Tick reads.
	Draw(screen *Screen, alpha float64)
}

// Binder is a scene that reads its input through actions.
type Binder interface {
	// Bindings returns the context of input of the scene, asked once when it is pushed and kept,
	// so a change to it is read from the next tick. The actions of a tick are read through the
	// contexts of the scenes that tick, the top scene's first, each hiding the sources it binds
	// from the scenes below it. Nil binds nothing.
	Bindings() *input.Bindings
}

// Snapshotter is a scene whose state is hashed after every tick of a run recorded or played back,
// so a tick played back that leaves another state than it left when recorded is caught at once.
type Snapshotter interface {
	// Snapshot passes the stream every value of the scene a tick may change, in the same order
	// every time. A value it leaves out is not checked.
	Snapshot(stream *snapshot.Stream)
}
