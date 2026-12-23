package engine

import (
	"github.com/gravitton/engine/input"
)

// Scene is what a game runs: a simulation advanced in ticks of a fixed duration, and its
// presentation. A scene may also be an Enterer, an Exiter, a Pauser, a Resumer, a Binder, a
// Claimer and a Snapshotter, which are asked once, when it is pushed, and a Settler.
type Scene interface {
	// Tick advances the simulation by one tick, while the scene is the top scene or one the scenes
	// above it keep ticking, after the scenes it keeps ticking below it. It changes the state of
	// the scene and asks its Context for everything else.
	Tick(context *Context)
	// Draw records what the scene presents onto the screen, once per display frame while it is the
	// top scene or one the scenes above it keep drawn. A scene that ticks is given alpha, the
	// fraction of a tick past its last tick in [0, 1), to interpolate between the state of its
	// last two ticks; one that does not is given 1, its last state, so it stands still, and is
	// given 1 until it ticks again once it does, so it never steps back. It changes nothing a
	// later Tick reads, but may use up what the ticks queued for it to draw.
	Draw(screen *Screen, alpha float64)
}

// Enterer is a scene told when it goes on the stack.
type Enterer interface {
	// Enter is called once when the scene is pushed, before its first tick and before it is asked
	// for its bindings. An error ends the game with it, the scene never on the stack. Where a
	// history runs the tick of the push again, the same scene is entered again, so Enter sets its
	// state anew rather than adding to what it holds.
	Enter(context *Context) error
}

// Exiter is a scene told when it leaves the stack.
type Exiter interface {
	// Exit is called once when the scene leaves the stack, by a pop, a replace, a reset or the end
	// of the game, after it is off the stack.
	Exit(context *Context)
}

// Pauser is a scene told when another goes on the stack above it.
type Pauser interface {
	// Pause is called when a scene is pushed above this one, before that scene enters, whatever
	// the flags it is pushed with.
	Pause(context *Context)
}

// Resumer is a scene told when it is the top scene again.
type Resumer interface {
	// Resume is called when the scene above this one is popped, after that scene exits; a reset
	// resumes nothing.
	Resume(context *Context)
}

// Claimer is a scene that takes devices of input from the scenes ticking below it, a HUD or a panel
// over a scene it keeps ticking.
type Claimer interface {
	// Claim returns the devices the scene takes for the tick, asked top down before the ticks with
	// the state of input the scenes above it leave. The scenes below are given the state without
	// them, in their Context.Input and through their bindings.
	Claim(state input.State) input.Set[input.Device]
}

// Settler is a scene that goes on to another by itself, as a transition does.
type Settler interface {
	// IsSettled reports whether the scene is done going on to another, asked between frames by
	// Engine.IsSettled.
	IsSettled() bool
}

// Binder is a scene that reads its input through actions.
type Binder interface {
	// Bindings returns the bindings of the scene, asked once when it is pushed and kept, so a
	// change to them is read from the next tick. The actions of a tick are read through the
	// bindings of the scenes that tick, the top scene's first, each hiding the sources it binds
	// from the scenes below it. Nil binds nothing.
	Bindings() *input.Bindings
}

// Snapshotter is a scene whose state the engine visits: hashed after every tick of a run recorded
// or played back, so a tick played back that leaves another state than it left when recorded is
// caught at once, kept in a capture, and written back as a capture is restored.
type Snapshotter interface {
	// Snapshot passes visit a pointer to every value of the scene a tick may change, in the same
	// order every time, and the engine reads or writes each: a value it leaves out is neither
	// checked, captured nor restored.
	Snapshot(visit func(pointer any))
}
