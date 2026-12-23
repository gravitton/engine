// Package engine runs a 2D game above a replaceable driver.
//
// A game is a stack of [Scene]s. The simulation runs in ticks of a fixed duration, [clock.TickRate]
// a second, whatever the rate of the display: each display frame runs the ticks the time since the
// last one owes, each ticking the top scene after the scenes it keeps ticking below it and applying
// the changes of the stack they queued on [Scenes], and then draws the scenes from the lowest one
// the top keeps drawn, those that tick interpolated between their last two ticks. After a hitch a
// frame runs at most four ticks and drops the time beyond them, so the game slows down instead of
// stalling to catch up. A [Setup] returns the first scene from the [Services] of the engine, the
// features of the driver among them, which a tick never reads, and [Run] hands the engine to a
// driver, which owns the window and calls it; only package main picks the driver. The game ends
// when the user asks to close the window or its last scene is popped. A scene keeps a value it
// draws between its ticks in a [clock.Interpolated], set once a tick and drawn at the alpha of the
// frame.
//
// A scene is told of the changes of the stack that concern it through the interfaces it may
// implement, as they are applied: an [Enterer] enters as it is pushed, before its first tick, and
// an [Exiter] exits as it leaves; a [Pauser] is paused as a scene is pushed above it, and a
// [Resumer] resumed as that scene is popped. The first scene enters at the start of the first tick,
// so it is given the screen and the random source, and every scene on the stack exits as the game
// ends. What a scene does as it is told belongs to the tick that applied the change.
//
// A tick reads the input in the Input of its [Context], device by device: the keys and mouse
// buttons held, and those pressed and released since the previous tick, where the cursor is on the
// screen, and how far it moved and the wheel scrolled since the previous tick. Of several ticks a
// frame runs, only the first sees a button pressed or released, the cursor moved and the wheel
// scrolled, and a frame that runs no tick keeps them for the next one, so a press is seen once and
// no move or scroll is lost.
//
// A tick also reads the Actions of its [Context]: what the player does, named by the scene and read
// from the input of the tick through its own bindings, so every scene numbers its actions as it
// likes. A scene that is a [Binder] gives its bindings when it is pushed; the top scene reads first
// and hides the keys and buttons it binds from the scenes it keeps ticking below it, so a menu over
// a play that goes on beneath takes the keys it binds and leaves the play the rest. A scene that
// does not tick reads no actions, and reads one held as it ticks again held but not pressed.
//
// A tick draws its random numbers from the Random of its [Context], the one random source of the
// simulation, seeded by the Seed of the [Config], so one seed draws the same numbers on every run
// and on every architecture.
//
// The simulation of a game is its seed and its input. A run is recorded into the [Replay] of
// Config.RecordTo: the seed and the length of the history, the input and the screen of every tick,
// the hash of the state it left, the random source, the state its scenes share, the actions and
// every scene that is a [Snapshotter], which passes its state to a visitor, and the files the
// values of the assets were made of before it. Config.PlayFrom plays a run back on a game of its
// own from the seed and with the history, each tick given the input it was recorded with and the
// game ended after the last; a tick that leaves another state ends the frame with [ErrDiverged].
//
// A tick goes back in time through the [Timeline] of its [Context]. A [Capture] holds the state a
// tick left, the scenes on the stack, what the state shared and every Snapshotter pass the visitor
// and the last voice played, and a restore puts it back after the tick that asks, the changes the
// tick queued on the stack dropped, no scene told and every voice played since stopped; the actions
// follow the input and are not restored. Config.History keeps the input of the last ticks and a
// capture every so many, which Step moves along; a game keeps captures of its own besides. A run
// that rewinds replays as it ran. A restore into scenes that visit other values than they captured
// ends the frame with snapshot.ErrMismatch.
//
// A tick changes the state of its scenes and asks the engine for everything else, since a tick may
// run again: the stack and the timeline change after it, a sound is numbered in it, and a save it
// asks the [Saves] of its [Context] to keep is written after it, off the loop. A texture is never
// created, an asset loaded nor a save read in a tick, a scene's Enter, Exit, Pause and Resume
// included.
//
// A game creates its textures from images, and the targets it draws into, through the [Textures] of
// its [Services], in its setup or between two ticks; what it creates reaches the driver with the
// next display frame.
//
// The screen is measured in points, the device-independent pixels the size of the window is given
// in: the size of the screen, the cursor and what the scenes draw are in points, which the engine
// maps onto the pixels of the display at the scale its driver reports, so a game looks as large on
// a display of any density, and a replay plays the same on every one.
//
// A scene draws by recording onto the [Screen]: clears, sprites and paths it fills and strokes,
// placed on the screen by a transform or, through the [View] of a camera, in the world, and onto
// the [Canvas] of a target, measured in its texels, which keeps what it was drawn into from frame
// to frame and is drawn as a sprite of its texture. A scene keeps its views and canvases, and aims
// each anew in every frame it draws through it. Everything drawn into the canvases of a frame lands
// before what is drawn on the screen, each canvas in the order it was first aimed at.
// Nothing is drawn as it is recorded, and the screen keeps a copy of every path, so a scene reuses
// its own at once. A curve of a path is flattened within a quarter of a pixel of the display,
// however its transform stretches it, and its edges fade out over a pixel, so a shape is drawn
// smooth the same on every driver. What a frame draws is sorted by the scene that drew it, a scene
// above every scene below it, then by the order of its style, lowest first, then by the order it
// was recorded in. A draw of the driver spans at most 65 536 vertices, and a path too large for one
// goes on into the next. The style of a sprite or a path also says how it lands on its target:
// drawn over it, added to it or multiplying it, a sprite reading its texels by the nearest or
// blended between them, within a box of the target, and its colors desaturated.
//
// A game sounds through the [Audio] of its [Services]: it loads decoded sound as clips, or a QOA
// file kept encoded and decoded as it plays, in its setup or later, and plays them, each from its
// start on a bus of its playback, mixed into the stereo stream of a driver with audio as the driver
// pulls it, each bus at a volume of its own. A play is numbered as it is asked, in the tick, so the
// voice a scene keeps to stop it is the same in every run. On a driver without audio a game plays
// silent.
//
// Scenes.Push, Scenes.Replace, Scenes.ReplaceBelow and Scenes.Reset panic with [ErrNoScene] for a
// nil scene, Saves.Write with [ErrNoEncoder] for no encoder, the methods of a View that never
// looked and of a Canvas never aimed with [ErrNoScreen], and of one of an earlier frame with
// [ErrPastFrame], Screen.Stroke, Canvas.Stroke and View.Stroke with [ErrUnknownJoin] and
// [ErrUnknownCap] for a stroke of no join or no cap, the methods of Screen, Canvas and View that
// record a sprite or a path with [ErrUnknownBlend] and [ErrUnknownFilter] for a style of no blend
// or no filter, Canvas.Aim with [ErrNotTarget] for a texture that is not a target, Canvas.Draw and
// View.Draw of a canvas with [ErrOwnTexture] for a sprite of the texture of the canvas,
// Textures.CreateTarget with [ErrEmptyTarget] for a size of no area, the methods of Textures that
// create, those of Assets that load, the methods of Audio that load, Audio.IsHeard, Saves.Read,
// Saves.ReadVersion and Watchers.Add with [ErrInTick] asked from a tick, Asset.Get with
// [ErrUnknownAsset] for an asset the assets did not load, Shared.Track with [ErrNotInSetup] asked
// once the setup has returned, [Hash] with snapshot.ErrNotPointer and snapshot.ErrNotPlain for a
// value passed that is no pointer or no plain data, Audio.Load with [ErrNoFormat] for a buffer of
// no format it loads, Audio.Play with [ErrInDraw] asked from a draw or a frame watcher and with
// [ErrUnknownClip] for a clip it did not load, and Audio.Play and Audio.SetBusVolume with
// [ErrUnknownBus] for a bus beyond the buses.
//
// What the scenes drew and played in a frame, and how the frame ran, is read back as plain data by
// the [FrameWatcher]s added to the [Watchers] of the services, so a test asserts what was asked to
// be drawn and played rather than the triangles and samples it became, and the debug tools watch
// beside it.
//
// Once the stack, its queue, the screen, its views and canvases and its copies of paths, the clips
// played and the history have held the most a frame needs, a frame allocates nothing, and mixing
// never does. A recording grows by the hash of every tick it records and by a run of input where
// the input changes; playing it back allocates nothing.
//
// Only Audio is safe for concurrent use, since the driver mixes it on a goroutine of its own. The
// rest is not: the driver calls the engine on the main goroutine, and the scenes, their screen and
// the textures are used on it alone.
package engine
