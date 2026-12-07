// Package animation plays the frames of a sprite: an [Animation] is a [Strip] of frames, sprites
// shown one after another for a number of ticks each, and a [Player] is where a sprite is in its
// animation, counted in ticks so it replays with the simulation.
//
// A Player is plain data, kept in the state of a scene and visited by a snapshot. It names its
// animation by a handle into [Animations], the table of the strips of a game, which holds the
// frames and is built once, in the setup.
//
// Animations.Add panics with [ErrNoFrame] for a strip of no frame and with [ErrShortFrame] for one
// with a frame of less than a tick. Animations.Sprite and Animations.IsDone panic with
// [ErrUnknownAnimation] for an animation the table does not hold.
package animation
