package engine

import (
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

// Context is what a tick is given. The engine sets Scenes; a Context made elsewhere has none.
type Context struct {
	// Scenes is the stack of scenes, changed after the tick.
	Scenes *Scenes
	// Screen is the size of the screen in pixels, the space of the cursor and of what the scenes draw.
	Screen geom.Size[int]
	// Input is the state of input of the tick, device by device.
	Input input.State
	// Actions are the actions of the tick, read from its input through the bindings of the scenes
	// that tick.
	Actions input.Actions
}
