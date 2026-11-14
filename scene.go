package engine

import "github.com/gravitton/engine/render"

// Scene is what a game runs: a simulation advanced in ticks of a fixed duration, and its
// presentation.
type Scene interface {
	// Tick advances the simulation by one tick, while the scene is the top scene.
	Tick(context *Context)
	// Draw records what the scene presents into the list, once per display frame while it is the
	// top scene or one the scenes above it keep drawn. The top scene is given alpha, the fraction
	// of a tick past its last tick in [0, 1), to interpolate between the state of its last two
	// ticks; a scene below it is given 1, its last state, since it does not tick. It changes
	// nothing a later Tick reads.
	Draw(list *render.List, alpha float64)
}
