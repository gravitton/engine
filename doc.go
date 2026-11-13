// Package engine runs a 2D game above a replaceable driver.
//
// A game is a [Scene]. Once per display frame the engine ticks it and draws it. A [Setup] returns
// the scene from the [Services] of the engine, and [Run] hands the engine to a driver, which owns
// the window and calls it; only package main picks the driver. The game ends when the user asks
// to close the window.
//
// Once the render list of the scene has held the most a frame records, a frame allocates nothing.
package engine
