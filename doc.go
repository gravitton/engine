// Package engine runs a 2D game above a replaceable driver.
//
// A game is a stack of [Scene]s. The simulation runs in ticks of a fixed duration, sixty a second,
// whatever the rate of the display: each display frame runs the ticks the time since the last one
// owes, each ticking the top scene after the scenes it keeps ticking below it and applying the
// changes of the stack they queued on [Scenes], and then draws the scenes from the lowest one the
// top keeps drawn, those that tick interpolated between their last two ticks. After a hitch a
// frame runs at most four ticks and drops the time beyond them, so the game slows down instead of
// stalling to catch up. A [Setup] returns the first scene from the [Services] of the engine, and
// [Run] hands the engine to a driver, which owns the window and calls it; only package main picks
// the driver. The game ends when the user asks to close the window or its last scene is popped.
// A scene keeps a value it draws between its ticks in an [Interpolated], set once a tick and drawn
// at the alpha of the frame.
//
// A tick reads the input in the Input of its [Context], device by device: the keys and mouse
// buttons held, and those pressed and released since the previous tick, where the cursor is on the
// screen, and how far the wheel scrolled since the previous tick. Of several ticks a frame runs,
// only the first sees a button pressed or released and the wheel scrolled, and a frame that runs
// no tick keeps them for the next one, so a press is seen once and no scroll is lost.
//
// A game creates its textures from images through the [Textures] of its [Services], in its setup or
// later; what it creates reaches the driver with the next display frame.
//
// A scene draws by recording onto the [Canvas]: clears of the screen and sprites, placed on the
// screen by a transform or, through the [Viewport] of a camera, in the world. Nothing is drawn as
// it is recorded. The sprites of a frame are sorted by the scene that drew them, a scene above
// every scene below it, then by the order of their style, lowest first, then by the order they
// were recorded in.
//
// Scenes.Push and Scenes.Replace panic with [ErrNoScene] for a nil scene, and Viewport.Sprite with
// [ErrNoCanvas] for the zero viewport.
//
// What the scenes drew in a frame is read back as plain data through a [Recorder] of the [Config],
// so a test asserts what was asked to be drawn rather than the triangles it became.
//
// Once the stack, its queue and the canvas have held the most a frame needs, a frame
// allocates nothing.
//
// Nothing here is safe for concurrent use: the driver calls the engine on the main goroutine, and
// the scenes, their canvas and the services are used on it alone.
package engine
