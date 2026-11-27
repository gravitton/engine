package engine

import (
	"github.com/gravitton/engine/input"
	"github.com/gravitton/engine/random"
	geom "github.com/gravitton/geometry"
)

// Context is what a tick is given. The engine sets Scenes, Timeline and Random; a Context made
// elsewhere has none of them.
type Context struct {
	// Scenes is the stack of scenes, changed after the tick.
	Scenes *Scenes
	// Timeline is the history of the game, changed after the tick.
	Timeline *Timeline
	// Screen is the size of the screen in points, the space of the cursor and of what the scenes draw.
	Screen geom.Size[int]
	// Input is the state of input of the tick, device by device.
	Input input.State
	// Actions are the actions of the tick, read from its input through the bindings of the scenes
	// that tick.
	Actions input.Actions
	// Random is the random source of the simulation, seeded by Config.Seed.
	Random *random.Rand
}
