package engine

import "github.com/gravitton/engine/render"

// Scene is what a game runs: a step of the simulation, and its presentation.
type Scene interface {
	// Tick advances the scene by one step, once per display frame.
	Tick(context *Context)
	// Draw records what the scene presents into the list, once per display frame. It changes
	// nothing a later Tick reads.
	Draw(list *render.List)
}
