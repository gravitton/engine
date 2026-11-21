package engine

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
