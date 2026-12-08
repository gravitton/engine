// Package animation plays the frames of a sprite: a [Strip] is the frames of an animation, sprites
// shown one after another for a number of ticks each, and a [Player] is where a sprite is in its
// animation, counted in ticks so it replays with the simulation.
//
// [Animations] is the table of the strips of a game, built once, in the setup: it holds the frames,
// and Animations.Add returns the [Animation] that names a strip in it. A Player is plain data, kept
// in the state of a scene and visited by a snapshot, and names its animation by that handle.
//
// Animations.Add panics with [ErrNoFrame] for a strip of no frame and with [ErrShortFrame] for one
// with a frame of less than a tick. Animations.Sprite and Animations.IsDone panic with
// [ErrUnknownAnimation] for an animation the table does not hold.
package animation
