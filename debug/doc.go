// Package debug holds what a game shows of itself while it is being made: the [Console] of commands
// typed over the game, the [Overlay] of how its frames run and what its [Inspector]s show, the
// [Loop] of its last seconds played over and over, the [Rebuild] that restarts it under new code
// where it stands, and the [Reporter] of bugs, each the replay that plays it again.
//
// Each tool that acts on the game is a scene of its own a game pushes above its play, keeping the
// play drawn and ticking beneath it; it acts in the ticks, as the play does, so a replay of a run
// that used it does what it did. The console, whose commands change the game, snapshots what
// decides them, so a tick run again from the history runs them again; the others keep their state
// outside the snapshot and leave a tick run again alone, as tools rather than parts of the game.
// What reaches outside the game, a build or a file, is done by a FrameWatcher outside the ticks.
package debug
