// Package engine runs a 2D game above a replaceable driver.
//
// A game is a stack of [Scene]s. Once per display frame the engine ticks the top scene, applies
// the changes of the stack it queued on [Scenes], and draws the scenes from the lowest one the
// top keeps drawn. A [Setup] returns the first scene from the [Services] of the engine, and [Run]
// hands the engine to a driver, which owns the window and calls it; only package main picks the
// driver. The game ends when the user asks to close the window or its last scene is popped.
//
// Scenes.Push and Scenes.Replace panic with [ErrNoScene] for a nil scene.
//
// Once the stack, its queue and the render list have held the most a frame needs, a frame
// allocates nothing.
package engine
