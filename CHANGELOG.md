# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project adheres to [Semantic Versioning](http://semver.org/spec/v2.0.0.html).


## [Unreleased](https://github.com/gravitton/engine/commits/main)
### Added
- `driver`, the contract between the engine and the driver that owns the window: `Driver`, `Handler`, `Config`, `Input` with the time since the previous frame, the size of the window and the close request, `Frame` with screen clears and runs of triangles (`Vertex`, `Draw`, `Span`), and `ErrQuit`
- `driver/headless`, a driver with no window whose frames run when a test asks, each a sixtieth of a second from `New`
- `driver/ebitengine`, the driver over Ebitengine at the pixel density of the display, measuring the time between frames, as a nested module
- `draw.Sprite` and `Solid`, drawn centred on their transform, `Style` with an order and a `Tint` from `TintNRGBA`, read back by `NRGBA`, and `Command`, one recorded draw with its layer
- `engine.Run`, `engine.New`, `Setup`, `Services`, `Scene`, `Context`, `Canvas` with `Clear` and `Sprite`, `Config` with a `Recorder` given every frame's `Drawing`, `Recording`, which keeps the last, and `ErrNoScene`: a stack of scenes started from the scene of a setup, its top ticked sixty times a second whatever the display rate, at most four ticks a frame, and drawn once per display frame between its last two ticks, each scene above the one below it whatever their orders, sorted by order within it, and batched into the driver's frame, above the scenes it keeps drawn at their last, changed after the tick through `Scenes` with `Push`, `Pop` and `Replace`, and `SceneFlags` with `KeepNone`, `KeepBelowDrawn` and `KeepBelowTicking`, the scenes kept ticking ticked bottom first and drawn between their last two ticks too
- `examples/hello`, a window cleared to one color, and `examples/scenes`, a title, a sliding box, a pause that freezes it and a banner it slides on beneath, on a stack
