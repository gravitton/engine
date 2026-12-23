package engine

import (
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/random"
	geom "github.com/gravitton/geometry"
)

// Context is what a tick is given. A tick changes the state of its scenes and asks the engine for
// everything else, since a tick may run again, from a checkpoint or to check a snapshot: the stack,
// the timeline and the changes of the saves are queued and applied after the tick, a sound is
// numbered in it, and a texture or an asset is never loaded in it. The engine sets Scenes,
// Timeline, Saves and Random; a Context made elsewhere has none of them.
type Context struct {
	// Scenes is the stack of scenes, changed after the tick.
	Scenes *Scenes
	// Timeline is the history of the game, changed after the tick.
	Timeline *Timeline
	// Saves writes and deletes the saves the tick asks for, after it.
	Saves *Saves
	// Screen is the size of the screen in points, the space of the cursor and of what the scenes
	// draw.
	Screen geom.Size[int]
	// Input is the state of input of the tick, device by device, without the devices the scenes
	// ticking above the scene claimed.
	Input input.State
	// Actions are the actions of the scene at the tick, read from its input through its own
	// bindings, without what the scenes ticking above it bind or claim.
	Actions input.Actions
	// Random is the random source of the simulation, seeded by Config.Seed.
	Random *random.Rand
}
