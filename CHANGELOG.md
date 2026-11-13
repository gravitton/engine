# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project adheres to [Semantic Versioning](http://semver.org/spec/v2.0.0.html).


## [Unreleased](https://github.com/gravitton/engine/commits/main)
### Added
- `driver`, the contract between the engine and the driver that owns the window: `Driver`, `Handler`, `Config`, `Input` with the close request, `Frame` with screen clears, and `ErrQuit`
- `driver/headless`, a driver with no window whose frames run when a test asks
- `driver/ebitengine`, the driver over Ebitengine at the pixel density of the display, as a nested module
- `render.List` with `Clear`, and `render.Renderer`, which moves what the list recorded into the driver's frame
- `engine.Run`, `engine.New`, `Config`, `Setup`, `Services`, `Scene`, `Context` and `ErrNoScene`: the scene of a setup, ticked and drawn once per display frame until the window is closed
- `examples/hello`, a window cleared to one color
