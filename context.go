package engine

// Context is what a tick is given. The engine sets Scenes; a Context made elsewhere has none.
type Context struct {
	// Scenes is the stack of scenes, changed after the tick.
	Scenes *Scenes
}
