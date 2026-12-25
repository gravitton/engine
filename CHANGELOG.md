# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project follows [Semantic Versioning](http://semver.org/spec/v2.0.0.html) with one deliberate exception:

**a breaking change may ship in a minor release.** Breaking changes are avoided where the cost is reasonable, but a
Go major version changes the import path for every user, and for a package with a small user base that is often the
more expensive of the two. A breaking change opens its entry with **breaking**, and a release summarized by theme
opens with a **Breaking** group. Renames land as a rename; no deprecated alias is kept.


## [Unreleased](https://github.com/gravitton/engine/compare/v0.2.0...main)

## [v0.2.0](https://github.com/gravitton/engine/compare/v0.1.0...v0.2.0) (2026-12-25)

### Added
- `clock.Done`, a timer already done, and `Timer.Left`, the ticks a timer has still to count
- `Saves.Delete`, a save deleted after the tick that asks for it, in the order of the writes, from the files of a desktop and the local storage of a browser
- `clock.Seconds`, the seconds of the ticks counted at the alpha of a draw, for what a scene draws moving by its time
- `debug.Console.Show` and `Hide`, a console shown and hidden from code as its toggle does
- `enginetest.Game.Settle`, frames run until a fade is over and the scene it left has ticked, through `Engine.IsSettled` and `Settler`, a scene that goes on to another by itself, as `scene.Fade` is
- `text.Font.DrawAt`, a text drawn with its anchor on a point, where `Draw` takes a transform
- `text.Typeface.OutlinedFont`, a font baked with an outline around every glyph, and `Font.DrawOutlined`, a text drawn over its outlines in a color that fades with it
- `FillBar` records a bar over a box, the part of it filled over a track, outside of a `ui` layout
- `draw.Corners`, a set of the corners of a box, with `Path.ChamferedCorners` and `ui.FlatBoxOptions.Corners`, a box with the corners of the set cut or rounded and the others square
- `ui.FlatThemeOptions` takes a `Chamfer`, which cuts the corners of every box of the theme in place of the radius, and the `Corners` it cuts
- `audio.Playback.FadeIn` and `Audio.FadeOut` fade a clip in as it starts and out as it is stopped, over a duration, so one music passes into another
- `input.State.Unfocused` is whether the window has lost the focus, reported by the drivers in `driver.Input.Unfocused` and recorded with the input of a tick, for a game that pauses then; recordings made before play as focused
- `Window.SetCursorHidden` hides the cursor over the window, by a driver with `Features.CursorHidden`, for a game that aims by something of its own
- `text.DisplayScale` bakes a font of a typeface at the density of the display, and again as the window moves to another, measured the same on each; `Textures.Bake` calls a function of the game for the same, letting go of the textures it made before
- `ui.Popup` stands a widget above the rest of a root, beside a box and within the screen, outside of every scroll, for a tooltip or a card, which the pointer passes through where asked
- `ui.Root.Arrange` lays a root out with no tick, for an interface that only shows, built by the draw that draws it
- `audio/synth` makes effects and loops of music from tones: a wave that glides, an envelope, a low-pass filter, a pan and an echo, given as a buffer to load, so a game has sound before it has a sound file

### Changed
- **breaking** `Saves.ReadVersion` answers the new `SaveFailed` for a save it could not read, where it answered `SaveUnreadable`, now of what is not a save alone, so a game tells a damaged save it may replace from one that may still be whole
- `Saves.Write` given no encoder panics with the new `ErrNoEncoder` where it is asked, in place of ending the game off its loop
- `ui.Toward`, and the focus an arrow moves, weigh the distance across one and a half times the distance along, not twice, so on a lattice of hexes an arrow goes to a neighbour, not over it to the hex two rows ahead
- `enginetest.CheckRewind` and `CheckReplay` leave the services of the engine, the voices of `Audio` among them, and the tools of `debug` out of the comparison, so they check a scene that plays sounds or keeps a console
- A mix that would pass full is turned down by a limiter and recovers over three tenths of a second, in place of its peaks cut flat; a mix within the range sounds as before
- **breaking** `ui.Root.Draw` takes the alpha of the frame after the target, which a widget reads from `ui.Painter.Alpha` to move between ticks; a scene passes the alpha its own `Draw` is given
- **breaking** `text.Typeface.Font` of a zero scale, which baked a texel a point, bakes at the density of the display; `ui.FlatBox` is rasterized at that density too, so the boxes of a menu are as sharp as its text
- Require `geometry` v1.28.0

### Fixed
- The line of a `debug.Console` is drawn with no outline of the focus, whatever the theme it is given outlines
- `enginetest.CheckRewind` passes a scene that keeps a `ui.Root`, whose snapshot left behind what it walked with
- The border of a `ui.NineSlice`, such as a `ui.FlatBox`, is whole and as wide all along where its bounds end within a pixel, as those of a button of a font with a line height of half a point do

## [v0.1.0](https://github.com/gravitton/engine/commits/v0.1.0) (2026-12-23)

The first release: a 2D game engine above a replaceable driver. A game is a stack of scenes ticked sixty times a second and drawn between the last two ticks, on Ebitengine, on raylib, in a browser or with no window at all.
A run is its seed and its input, so it is recorded, played back and checked tick by tick, run backwards, and tested on what it asked to draw and play.

Every entry is in [docs/releases/v0.1.0.md](docs/releases/v0.1.0.md).

### Added
- `engine.Run` and `engine.New`, with `Config`, `Setup` and `Services`, and `Scene`, `Context` and `Scenes`, the stack of scenes and what a tick is given
- `Screen`, `Canvas` and `View`, what a scene draws onto, with `draw`, its textures, sprites, styles, paths, strokes, colors and camera
- `text`, `animation`, `atlas` and `ui`, the fonts, the animations, the sprites of a packer or Aseprite and the user interface of a game
- `input`, the keys, mouse buttons and gamepads of a tick, and the actions of a game bound to them
- `Audio` and `audio`, clips of WAV and QOA files mixed on buses and placed around a listener
- `Assets`, files loaded by path and loaded again as they change
- `Replay`, `Timeline` and `Hash`, with `snapshot` and `random`, a run recorded, played back, rewound and checked
- `Saves` and `save`, saves kept by name, written field by field under a version
- `clock` and `scene`, timers, tickers, easings and interpolated values, and the fade between two scenes
- `debug`, a console, an overlay of the frames, a loop of the history, a rebuild and bug reports
- `enginetest`, a game run in a test without a window
- `driver`, the contract of a driver, with `driver/headless`, `driver/drivertest` and the modules `driver/ebitengine` and `driver/raylib`
- `analysis`, a module of the passes `enginevet` runs over code marked as simulation
- `examples`, a tutorial of 29 steps and three showcases, each played in the browser
