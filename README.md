<div align="center" width="100%">

<a href="https://github.com/gravitton">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/gravitton/engine/refs/heads/main/docs/images/logo-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/gravitton/engine/refs/heads/main/docs/images/logo-light.svg">
  <img alt="Gravitton engine" src="https://raw.githubusercontent.com/gravitton/engine/refs/heads/main/docs/images/logo-light.svg" width="300">
</picture>
</a>

[![Latest Stable Version][ico-release]][link-release]
[![Build Status][ico-workflow]][link-workflow]
[![Coverage Status][ico-coverage]][link-coverage]
[![Go Dev Reference][ico-go-dev-reference]][link-go-dev-reference]
[![Go Version][ico-go-version]][link-go]
[![Software License][ico-license]][link-licence]

2D game engine with swappable drivers, deterministic replays and rewind

<hr>

</div>

## Features

- **Replaceable driver** – Ebitengine, raylib or none, picked in `main`; a browser through Ebitengine.
- **Fixed step** – sixty ticks a second at any display rate, drawn smoothly between the last two.
- **Replays** – a run recorded as its input and played back, every tick checked against its state.
- **Rewind** – the game run backwards through its last seconds, or returned to a moment kept.
- **Deterministic** – one seeded random source, and a vet tool for what a replay could not repeat.
- **Drawing** – sprites, animations, shapes and text, batched and blended, the same on every driver.
- **Input** – keyboard, mouse and gamepads read tick by tick, directly or as actions of the game.
- **Sound** – WAV and QOA clips, panned, looped and mixed on buses, placed around a listener.
- **Scenes** – a stack of them: a pause over the play, a menu before it, a fade from one to the next.
- **User interface** – menus, panels and HUDs as trees of widgets, driven by mouse, keys or gamepad.
- **Cameras and targets** – a world panned, zoomed and turned, and textures drawn into.
- **Assets** – files loaded by path and reloaded while the game runs, sprite atlases included.
- **Saves** – versioned and checksummed, in a directory on a desktop or the storage of a browser.
- **Tests on data** – a game stepped in a test, asserting what it asked to draw and play.
- **Debug tools** – a console, an overlay of the frames, and bug reports that play the bug again.
- **Any density** – everything is measured in points, so a game is as large on every display.

The rules behind them are in the [package documentation][link-go-dev-reference].

## Installation

```shell
go get github.com/gravitton/engine
```

```go
import "github.com/gravitton/engine"
```

## Usage

A game runs on a driver, which opens the window, reads the input and plays the sound. Each driver is
a module of its own; this one is over [Ebitengine](https://ebitengine.org):

```shell
go get github.com/gravitton/engine/driver/ebitengine
```

A box steered by the arrows is a whole game:

```go
package main

import (
	"log/slog"
	"os"

	"github.com/gravitton/engine"
	"github.com/gravitton/engine/clock"
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/engine/driver/ebitengine"
	"github.com/gravitton/engine/input"
	geom "github.com/gravitton/geometry"
)

type play struct {
	x clock.Interpolated[float64]
}

func (p *play) Tick(context *engine.Context) {
	step := context.Input.Keys.Held.Sign(input.KeyArrowLeft, input.KeyArrowRight)
	p.x.Set(p.x.Current() + 4*step)
}

func (p *play) Draw(screen *engine.Screen, alpha float64) {
	x := p.x.At(alpha, geom.Lerp)
	screen.Clear(draw.RGB(24, 24, 40))
	screen.Draw(draw.SolidSprite(geom.Sz(60, 60)), geom.TranslationMatrix(320+x, 180), draw.Style{})
}

func setup(services engine.Services) (engine.Scene, error) {
	return &play{}, nil
}

func main() {
	if err := engine.Run(engine.Config{Title: "Play"}, setup, ebitengine.New()); err != nil {
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}
```

The setup loads what the game needs and returns its first scene. `Tick` advances the scene by a
sixtieth of a second, whatever the display. `Draw` runs once a display frame, and `alpha` says how
far that frame is between the last two ticks. `clock.Interpolated` keeps a value at both of them, so
the box moves smoothly at any rate. Points, vectors, matrices and shapes are those of
[`gravitton/geometry`][link-geometry].

The [examples](examples#readme) teach the engine from here: a tutorial of small games, one idea
each, with whole games along the way, from [snake](examples/tutorial/08-snake#readme) and
[breakout](examples/tutorial/13-breakout#readme) to
[asteroids](examples/tutorial/21-asteroids#readme) and a
[platformer](examples/tutorial/29-platformer#readme). Every one of them [plays in the
browser](https://gravitton.github.io/engine/). The sections below name the steps that teach them.

Tutorial: [hello](examples/tutorial/01-hello#readme), [motion](examples/tutorial/09-motion#readme).

### Scenes

A game is a stack of scenes. The top one ticks and is drawn; it says as it is pushed whether the
scene below stays drawn, or keeps ticking too. A change lands after the tick that asks for it:

```go
if context.Input.Keys.Pressed.Contains(input.KeyEscape) {
	context.Scenes.Push(&pause{}, engine.KeepBelowDrawn)
}
```

`Pop`, `Replace` and `Reset` change the stack too, and popping the last scene ends the game. A scene
with an `Enter`, `Exit`, `Pause` or `Resume` method is told as that happens to it. A transition is a
scene as well, such as the fade of the `scene` package:

```go
fade := &scene.Fade{Next: newPlay(), Ticks: 20, Color: draw.RGB(0, 0, 0)}
context.Scenes.Push(fade, engine.KeepBelowDrawn)
```

Tutorial: [scenes](examples/tutorial/10-scenes#readme).

### Input

`Held` is what is down at the tick, `Pressed` and `Released` what changed since the tick before. A
press reaches exactly one tick, however many a frame runs:

```go
keys, mouse := context.Input.Keys, context.Input.Mouse

if keys.Pressed.Contains(input.KeySpace) {
	p.jump()
}
if mouse.Pressed.Contains(input.MouseButtonLeft) {
	p.target = mouse.Cursor
}
p.zoom += mouse.Wheel.Y
p.walk(keys.Held.Direction(input.KeyA, input.KeyD, input.KeyW, input.KeyS))
p.aim = context.Input.Gamepads[0].Stick(input.StickRight)
```

A key is named by its place on the keyboard, whatever its layout prints on it.

A game may name what the player does instead, and bind each action to keys, mouse buttons and
gamepads:

```go
const (
	_ input.Action = iota
	left
	right
	jump
)

func newPlay() *play {
	p := &play{}
	p.bindings.BindKeys(left, input.KeyArrowLeft, input.KeyA)
	p.bindings.BindKeys(right, input.KeyArrowRight, input.KeyD)
	p.bindings.BindKeys(jump, input.KeySpace)
	p.bindings.BindGamepad(jump, input.GamepadButtonSouth)

	return p
}

func (p *play) Bindings() *input.Bindings {
	return &p.bindings
}

func (p *play) Tick(context *engine.Context) {
	p.x += 4 * context.Actions.Held.Sign(left, right)
	if p.grounded() && context.Actions.PressedWithin(jump, 8) {
		p.jump()
	}
}
```

`PressedWithin` still sees a jump pressed a few ticks before landing. What a scene binds is hidden
from the scenes below it, so a menu over a running game takes its own keys and leaves the rest.

Tutorial: [keyboard](examples/tutorial/04-keyboard#readme),
[mouse](examples/tutorial/05-mouse#readme), [actions](examples/tutorial/15-actions#readme).

### Drawing

A sprite is a region of a texture. It is drawn with its center on the origin of a transform, in
points, in the order of its style and then in the order recorded:

```go
sheet := draw.Sheet{Texture: services.Textures.CreateFromImage(picture), Cell: geom.SzU(16)}
hero := sheet.Sprite(1, 0)

screen.Draw(hero, geom.TranslationMatrix(200.0, 100.0).Scale(4, 4), draw.Style{Order: 1})
```

The style also tints the sprite, and says how it lands on what is beneath it:

```go
screen.Draw(glow.Sprite(), geom.TranslationMatrix(200.0, 100.0).Scale(10, 10), draw.Style{
	Tint:   draw.RGB(255, 0, 0),
	Filter: draw.FilterLinear,                   // smooth where it is enlarged
	Blend:  draw.BlendAdd,                       // as light
	Effect: draw.Effect{Desaturation: 0.5},      // half way to gray
	Clip:   draw.ClipTo(geom.BoxFromSize(room)), // nothing outside the box
})
```

A shape is drawn as a path, filled or stroked. A scene keeps the path and rebuilds it, which
allocates nothing:

```go
s.path.Reset()
s.path.Circle(geom.Circ(geom.Pt(120.0, 100.0), 42.0))
s.path.Capsule(geom.Cap(geom.Pt(200.0, 114.0), geom.Pt(256.0, 86.0), 18.0))

identity := geom.IdentityMatrix[float64]()
screen.Fill(&s.path, identity, draw.Style{Tint: orange})
screen.Stroke(&s.path, draw.Stroke{Width: 6, Join: draw.JoinRound}, identity, draw.Style{Tint: blue})
```

Edges are antialiased and curves stay smooth at any zoom, the same on every driver.

<p align="center">
<a href="https://gravitton.github.io/engine/tutorial/18-shapes/">
<img alt="A star, a hexagon, a circle, an ellipse, a sector and a capsule filled and outlined, above a wide track of lines, an arc and Bézier curves and a line of straight pieces, their joins and ends round" src="https://gravitton.github.io/engine/tutorial/18-shapes/screenshot.png" width="640">
</a>
<br>
<sub>The shapes step of the tutorial. Every picture here is one of an example, and opens it in the browser.</sub>
</p>

Tutorial: [sprite](examples/tutorial/02-sprite#readme),
[picture](examples/tutorial/03-picture#readme), [shapes](examples/tutorial/18-shapes#readme),
[effects](examples/tutorial/23-effects#readme).

### Targets

A texture can be drawn into, and then drawn as any other: pixel art at its own size put on the
screen at a whole zoom, or a picture that keeps what was painted on it. A scene aims its canvas at
the texture in every frame it draws into it:

```go
pixels := services.Textures.CreateTarget(geom.Sz(320, 180))

s.canvas.Aim(screen, pixels)
s.canvas.Clear(draw.RGB(24, 24, 40))
s.canvas.Draw(hero, geom.TranslationMatrix(160.0, 90.0), draw.Style{})

screen.Draw(pixels.Sprite(), geom.TranslationMatrix(640.0, 360.0).Scale(4, 4), draw.Style{})
```

A target keeps its pixels until it is cleared.

<p align="center">
<a href="https://gravitton.github.io/engine/tutorial/22-targets/">
<img alt="Strokes painted into a small texture shown enlarged on the left, and six copies of it on the right, each tinted, scaled and turning its own way" src="https://gravitton.github.io/engine/tutorial/22-targets/screencast.gif" width="640">
</a>
</p>

Tutorial: [targets](examples/tutorial/22-targets#readme).

### Camera

A camera maps the world onto the screen: where it looks, how close and how turned. A scene draws the
world through a view, and the rest straight onto the screen:

```go
s.camera = s.camera.ZoomAt(context.Screen, mouse.Cursor, geom.Pow(1.25, mouse.Wheel.Y))
clicked := s.camera.WorldAt(context.Screen, mouse.Cursor)
```

```go
s.view.Look(screen, s.camera)
s.view.Draw(hero, geom.TranslationMatrix(s.position.XY()), draw.Style{})
```

<p align="center">
<a href="https://gravitton.github.io/engine/tutorial/14-camera/">
<img alt="A field of orange and blue boxes panned, zoomed and turned under a camera, a mark staying on the point of the world it was clicked at" src="https://gravitton.github.io/engine/tutorial/14-camera/screencast.gif" width="640">
</a>
</p>

Tutorial: [camera](examples/tutorial/14-camera#readme).

### Text

A typeface is a TrueType or OpenType file, baked into a font at a size with the letters the game
will draw. `text.BasicFont` needs no file. The point of the text named by an anchor is drawn on the
point given, `geom.DirectionNone` being its center; `Draw` places it through a transform instead:

```go
typeface, err := text.TypefaceFromBytes(ttf)
if err != nil {
	return nil, err
}
font := typeface.Font(18, 1, services.Textures, text.ASCII+"ěščřžýáíé")

font.DrawAt(screen, "Score: "+strconv.Itoa(points), geom.TopLeft, geom.Pt(12.0, 12.0), draw.Style{Order: 1})
font.DrawAt(screen, "Paused", geom.DirectionNone, screen.Bounds().Center(), draw.Style{Order: 1})
```

A text over a busy picture reads better outlined. The outline is baked with the letters, as wide as
asked, and fades with the text:

```go
bold := typeface.OutlinedFont(40, 1, 2, services.Textures, text.ASCII)
bold.DrawOutlined(screen, "x12", geom.Bottom, point, draw.Style{Tint: gold}, draw.RGB(0, 0, 0))
```

Tutorial: [text](examples/tutorial/07-text#readme).

### Animation

An animation is a strip of sprites, each shown for a number of ticks. A scene keeps a player and
asks it every tick for the animation it wants, which starts over only when it changes:

```go
walk := s.animations.Add(animation.Strip{Frames: steps, Loop: true})

s.player = s.player.Tick().Play(walk)

screen.Draw(s.animations.Sprite(s.player), transform, draw.Style{})
```

For motion of the game's own, `clock` has timers, tickers and easings that count ticks.

Tutorial: [animation](examples/tutorial/24-animation#readme).

### User interface

A user interface is a tree of widgets the scene keeps, under a root it ticks and draws:

```go
func newMenu(theme ui.Theme) *menu {
	m := &menu{}
	m.play = ui.Button{Text: "Play", OnClick: func(event *ui.Event) {
		event.Context().Scenes.Push(newPlay(), engine.KeepNone)
	}}
	m.quit = ui.Button{Text: "Quit", OnClick: func(event *ui.Event) {
		event.Context().Scenes.Pop()
	}}
	m.root = ui.Root{Theme: theme, Child: &ui.Anchor{Child: &ui.Panel{Child: &ui.Column{
		Children: []ui.Widget{&m.play, &m.quit},
		Spacing:  10,
	}}}}

	return m
}

func (m *menu) Tick(context *engine.Context) {
	m.root.Tick(context)
}

func (m *menu) Draw(screen *engine.Screen, alpha float64) {
	m.root.Draw(screen, alpha)
}
```

The mouse, the keyboard and a gamepad all drive it. `ui.FlatTheme` makes a theme from a font and a
few colors, and a widget may take a style of its own.

<p align="center">
<a href="https://gravitton.github.io/engine/tutorial/27-ui/">
<img alt="The menu of a game in a rounded panel, its buttons to play, to step the difficulty and to quit, the focus moving between them" src="https://gravitton.github.io/engine/tutorial/27-ui/screencast.gif" width="640">
</a>
</p>

Tutorial: [ui](examples/tutorial/27-ui#readme), and every widget in the
[ui showcase](examples/showcase/ui#readme).

### Sound

A clip is decoded from a WAV file, or kept encoded as QOA, a fifth of the size, and decoded as it
plays. It plays at a volume in decibels, on a bus whose volume is set apart:

```go
music, err := services.Audio.LoadEncoded(musicQOA)
if err != nil {
	return nil, err
}
tune := services.Audio.Play(music, audio.Playback{Volume: -9, Loop: true, Bus: musicBus})

services.Audio.SetBusVolume(musicBus, audio.Volume(0.5)) // a slider half way
services.Audio.FadeOut(tune, time.Second)               // and the next one rises by its Playback.FadeIn
```

A listener pans a sound by where it is in the world, and fades it with the distance:

```go
listener := audio.Listener{At: p.ship, Spread: 200, Hearing: 600, Fading: 18}
if placed, heard := listener.Place(rock, audio.Playback{Volume: -6}); heard {
	p.audio.Play(p.crash, placed)
}
```

A game without a sound file makes its effects and its music from tones, as `audio/synth` mixes them:

```go
hit := services.Audio.Load(synth.Effect(
	synth.Tone{From: 180, To: 40, Length: 0.3, Attack: 0.002, Level: 0.6},
	synth.Tone{Shape: synth.ShapeNoise, Length: 0.1, Attack: 0.001, Level: 0.2, Cutoff: 2000},
).Extend(0.4).Echo(0.1, 0.3).Buffer())
```

Tutorial: [sound](examples/tutorial/12-sound#readme).

### Assets

The files of a game are the `fs.FS` of `Config.Files`, embedded in the program or a directory. They
load by path, a file of the game's own through a function that decodes it:

```go
crate, err := services.Assets.Texture("crate.png")
knock, err := services.Assets.Clip("knock.wav")
level, err := services.Assets.Load("level.txt", parseLevel)
```

`Load` gives a handle, whose `Get` returns the value. With `Config.HotReload`, a file saved while
the game runs is shown at once. `atlas.Parse` reads the sprites and animations of a sheet exported
from Aseprite or packed by TexturePacker.

Tutorial: [assets](examples/tutorial/25-assets#readme).

### Replays

A run is its seed and its input, so recording those records the game. `context.Random` is the one
random source of a tick, seeded by `Config.Seed`:

```go
var replay engine.Replay

engine.Run(engine.Config{Seed: 7, RecordTo: &replay}, setup, ebitengine.New())
engine.Run(engine.Config{PlayFrom: &replay}, setup, ebitengine.New())
```

A scene passes its state to the engine as plain data, and every tick played back is checked against
the state it left when recorded. The first that differs ends the game with `engine.ErrDiverged`:

```go
func (p *play) Snapshot(visit func(pointer any)) {
	visit(&p.ship)
	visit(&p.rocks)
}
```

`WriteFile` and `ReadFile` keep a replay in a file. It belongs to the build that recorded it: one of
state laid out otherwise is refused.

Tutorial: [random](examples/tutorial/06-random#readme),
[replay](examples/tutorial/16-replay#readme).

### Rewind

With a `Config.History`, the last seconds of the game can be run backwards and forwards. What is
restored is what the scenes pass their `Snapshot`:

```go
if actions.Held.Contains(back) {
	context.Timeline.Step(-1)
}
```

A game keeps moments of its own as well, however old, such as a quick save in memory:

```go
if actions.Pressed.Contains(keep) {
	context.Timeline.Capture(&p.kept)
}
if actions.Pressed.Contains(restore) {
	context.Timeline.Restore(&p.kept)
}
```

<p align="center">
<a href="https://gravitton.github.io/engine/tutorial/17-rewind/">
<img alt="A row of dominoes toppled until it rings a bell, then run backwards until the dominoes stand again, a bar along the bottom showing where the game stands in its history" src="https://gravitton.github.io/engine/tutorial/17-rewind/screencast.gif" width="640">
</a>
</p>

Tutorial: [rewind](examples/tutorial/17-rewind#readme).

### Saves

A save is written field by field under a version, so a later build still reads it. `Config.Saves`
says where the saves are kept, a directory on a desktop or the local storage of a browser:

```go
e := save.NewEncoder(2)
e.Text(p.name)
e.Uint(p.coins) // since version 2
context.Saves.Write("profile", e)
```

The setup reads it back in the same order, and checks for an error once, after the last field:

```go
d, status, err := services.Saves.ReadVersion("profile", 2)
switch status {
case engine.SaveNone:
	return nil // a new game
case engine.SaveFailed, engine.SaveUnreadable:
	return err
case engine.SaveNewer:
	return errNewerSave
case engine.SaveOlder, engine.SaveCurrent:
}

p.name = d.Text()
if d.Version() >= 2 {
	p.coins = d.Uint()
}

return d.Err()
```

The write happens after the tick and is whole or not at all, so a crash never leaves half a save.
`context.Saves.Delete("profile")` deletes one the same way, in the order asked.

Tutorial: [saves](examples/tutorial/20-saves#readme).

### Determinism

A replay plays back only what its ticks do the same every time: no wall clock, no range over a map,
no random source but the context's. `enginevet` finds what breaks that, in the code marked as
simulation:

```go
//engine:simulation
func (p *play) Tick(context *engine.Context) {
```

It is a tool a game adds to its module:

```shell
go get -tool github.com/gravitton/engine/analysis/cmd/enginevet
```

```shell
go tool enginevet ./...
```

### Debugging

The tools of the `debug` package are scenes pushed over the play, which goes on beneath them: a
console of the game's own commands, an overlay of the frames, a loop of the last seconds and a
reporter that writes a bug as the replay that plays it again. A rebuild restarts the game under new
code where it stood:

```go
console := &debug.Console{Theme: theme}
console.Register("spawn", func(context *engine.Context, arguments []string) string {
	p.spawn(context.Random)

	return "spawned"
})
context.Scenes.Push(console, engine.KeepBelowTicking)
```

An error carries what varies as fields beside a fixed message, as those of
[`gravitton/errors`][link-errors] do. `slog` prints them, `log.Fatal` does not.

Tutorial: [debug](examples/tutorial/28-debug#readme).

### Tests

`enginetest` runs a game without a window, with the input the test sets, and gives back what it
asked to draw and play:

```go
func TestPlay(t *testing.T) {
	g := enginetest.Start(t, engine.Config{}, setup)
	g.Hold(input.KeyArrowRight, 10)

	box := g.Commands()[0]
	if enginetest.Center(box) != geom.Pt[float32](360, 180) {
		t.Error("the box did not move four points a tick")
	}
}
```

`Texts` gives the words drawn, `Plays` the clips played and `Capture` the pixels. `CheckReplay`
plays a run back and `CheckRewind` restores one, each naming the value of a scene that ends
otherwise. Every example has its test beside it.

### Drivers

The engine comes with three, and only `main` changes from one to another:

- **[Ebitengine](https://ebitengine.org)** – [`driver/ebitengine`](driver/ebitengine#readme), run by
  `ebitengine.New()`: the desktop and the browser, pure Go on Windows and macOS.
- **[raylib](https://www.raylib.com)** – [`driver/raylib`](driver/raylib#readme), run by
  `raylib.New()`: the desktop, built from C through cgo, or loaded as a shared library without it.
- **Headless** – `driver/headless`, run by `headless.New()`: no window, for tests and tools.

The first two are modules of their own, each added by its `go get`:

```shell
go get github.com/gravitton/engine/driver/ebitengine
go get github.com/gravitton/engine/driver/raylib
```

A driver written elsewhere implements the `driver` package, and is checked by the same suite as
these, `driver/drivertest`:

```go
var outcome = drivertest.Pending()

func TestMain(m *testing.M) {
	outcome = drivertest.Run(mydriver.New())
	os.Exit(m.Run())
}

func TestDriver(t *testing.T) {
	outcome.Report(t)
}
```

### Packages

Each arrow points from a group of packages to one it builds on:

```mermaid
flowchart TD
    layers["<b>Layers</b><br/>scene, text, atlas, ui, debug, audio/synth, enginetest"]
    engine["<b>Engine</b><br/>the root and its internals"]
    simulation["<b>Simulation</b><br/>snapshot, random, save, animation, clock"]
    driver["<b>Driver</b><br/>the contract"]
    drivers["<b>Drivers</b><br/>headless, ebitengine, raylib"]
    io["<b>I/O</b><br/>draw, input, audio"]

    layers --> engine
    layers --> drivers
    engine --> simulation
    engine --> driver
    engine --> io
    simulation --> io
    drivers --> driver
    driver --> io
    drivers --> io

    classDef shared stroke-width: 3px
    class io shared
```

A game builds on the engine and takes the layers it wants. Only `main` names a driver, and a driver
needs nothing of the engine but its contract and the I/O packages.

Full reference: [pkg.go.dev][link-go-dev-reference].

## Out of scope

What a game needs beside its loop is in the libraries the engine is used with, each of them usable
without it:

- **Collisions** – [`gravitton/geometry`][link-geometry]: contacts, sweeps and raycasts of shapes,
  and [`gravitton/spatial`][link-spatial] for the pairs that may touch. There is no solver of rigid
  bodies. Tutorial: [collide](examples/tutorial/11-collide#readme),
  [crowd](examples/tutorial/19-crowd#readme).
- **Maps** – [`gravitton/grid`][link-grid]: square, isometric and hexagonal grids of tiles, with
  pathfinding, line of sight and field of view. Showcase: [grid](examples/showcase/grid#readme).
- **Entities** – [`gravitton/ecs`][link-ecs]: entities of components and the queries that range
  them. Tutorial: [ecs](examples/tutorial/26-ecs#readme).

A scene's `Snapshot` passes a grid or a world of entities on whole, so it replays and rewinds too.

## Credits

- [Tomáš Novotný](https://github.com/tomas-novotny)
- [All Contributors][link-contributors]

## License

The MIT License (MIT). Please see [License File][link-licence] for more information.


[ico-license]:              https://img.shields.io/github/license/gravitton/engine.svg?style=flat-square&color=lightgrey
[ico-workflow]:             https://img.shields.io/github/actions/workflow/status/gravitton/engine/main.yml?branch=main&style=flat-square
[ico-release]:              https://img.shields.io/github/v/release/gravitton/engine?style=flat-square&color=e8883a
[ico-go-version]:           https://img.shields.io/github/go-mod/go-version/gravitton/engine?style=flat-square&color=007d9c
[ico-go-dev-reference]:     https://img.shields.io/badge/go.dev-reference-007d9c?style=flat-square
[ico-coverage]:             https://img.shields.io/coverallsCoverage/github/gravitton/engine?style=flat-square

[link-release]:             https://github.com/gravitton/engine/releases
[link-go]:                  https://go.dev/doc/devel/release
[link-contributors]:        https://github.com/gravitton/engine/contributors
[link-licence]:             ./LICENSE.md
[link-workflow]:            https://github.com/gravitton/engine/actions
[link-go-dev-reference]:    https://pkg.go.dev/github.com/gravitton/engine
[link-coverage]:            https://coveralls.io/github/gravitton/engine

[link-ecs]:                 https://github.com/gravitton/ecs
[link-errors]:              https://github.com/gravitton/errors
[link-geometry]:            https://github.com/gravitton/geometry
[link-grid]:                https://github.com/gravitton/grid
[link-spatial]:             https://github.com/gravitton/spatial
