# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project adheres to [Semantic Versioning](http://semver.org/spec/v2.0.0.html).


## [Unreleased](https://github.com/gravitton/engine/commits/main)
### Added
- `driver`, the contract between the engine and the driver that owns the window: `Driver`, `Handler`, `Config`, `Input` with the time since the previous frame, the size of the screen, the keys and mouse buttons held, the cursor, the wheel and the close request, `Frame` with the textures to create and their pixels (`TextureID`, `TextureCreate`, `Upload`), screen clears and runs of triangles of one texture (`Vertex` with its texel, `Draw`, `Span`), and `ErrQuit`
- `input`, the values of input: `Key` with `Keys` and `ParseKey`, `MouseButton` with `MouseButtons` and `ParseMouseButton`, both with text marshalling and a none at zero, a fixed-size `Set` of keys or buttons, and `State`, the input of a tick by device: the keys and the mouse buttons each as `Buttons` held, pressed and released since the previous tick, and the `Mouse` with its cursor and the wheel scrolled since the previous tick
- `driver/headless`, a driver with no window whose frames run when a test asks, each a sixtieth of a second from `New`
- `driver/ebitengine`, the driver over Ebitengine at the pixel density of the display, measuring the time between frames and reporting the keys and mouse buttons held, the cursor and the wheel, and drawing the textures of the engine, as a nested module
- `draw.Texture` with `Sprite`, `draw.Sprite`, a region of a texture, and `Solid`, one of plain white, drawn centred on their transform, `Style` with an order and a `Tint` from `TintNRGBA`, read back by `NRGBA`, and `Command`, one recorded draw with its layer
- `engine.Run`, `engine.New`, `Setup`, `Services` with the `Textures` a game creates from images through `CreateFromImage`, `Scene`, `Context` with the screen and the input of the tick, a press and a scroll seen by the first tick of a frame alone and kept over a frame that runs none, `Canvas` with `Clear` and `Sprite`, `Config` with a `Recorder` given every frame's `Drawing`, `Recording`, which keeps the last, and `ErrNoScene`: a stack of scenes started from the scene of a setup, its top ticked sixty times a second whatever the display rate, at most four ticks a frame, and drawn once per display frame between its last two ticks, each scene above the one below it whatever their orders, sorted by order within it, and batched into the driver's frame, a draw for each run of one texture, above the scenes it keeps drawn at their last, changed after the tick through `Scenes` with `Push`, `Pop` and `Replace`, and `SceneFlags` with `KeepNone`, `KeepBelowDrawn` and `KeepBelowTicking`, the scenes kept ticking ticked bottom first and drawn between their last two ticks too
- `examples/hello`, a window cleared to one color, and `examples/scenes`, a title, a crate drawn from a picture, steered with the arrow keys, dragged with the mouse and nudged with the wheel, a pause Escape or a right click toggles that freezes it, and a banner it moves on beneath, on a stack
