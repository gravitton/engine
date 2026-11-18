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

A 2D game engine above a replaceable driver

<hr>

</div>

## Features

- **Replaceable driver** – the game never names the library under it; only `main` picks Ebitengine or raylib, or a headless driver in tests.
- **Conformance suite** – every driver is held to the same pixels: a suite draws the rules of the contract, reads the screen back and checks them.
- **Plain data across the seam** – one input in and one frame out per display frame, so a frame is inspected as data, not pixels.
- **Fixed-step simulation** – the game ticks sixty times a second at any display rate and is drawn between its last two ticks, so it moves the same and smoothly on every screen.
- **A stack of scenes** – a pause pushed over the play freezes it and keeps it drawn beneath, a banner lets it run on; every change lands after the tick that asks for it.
- **Input per tick** – the keys and mouse buttons held, pressed and released, the cursor and the wheel, a key named by its place on the keyboard whatever its layout; a press reaches one tick, however many a frame runs.
- **Textures** – a picture becomes a texture in one call, and a sprite is a region of it, drawn texel for texel or scaled.
- **Camera** – the world drawn through one value, panned, and zoomed and turned about a point, with the cursor taken back into the world.
- **Sorted, batched drawing** – sprites are recorded in any order, sorted by their layer and order, and drawn in as few draws as they fit.
- **Recorded frames** – what the scenes asked to draw is read back as plain data, so a test asserts a sprite and its transform, not pixels.

The rules behind them are in the [package documentation][link-go-dev-reference].

## Installation

```shell
go get github.com/gravitton/engine
```

```go
import "github.com/gravitton/engine"
```

## Usage

A game is a stack of scenes: the engine ticks the top one sixty times a second and draws it every
display frame, starting from the scene its setup returns, run by the driver `main` picks:

```go
type Play struct {
	crate       draw.Texture
	previous, x float64
}

func (p *Play) Tick(context *engine.Context) {
	p.previous = p.x
	if context.Input.Keys.Held.Contains(input.KeyArrowRight) {
		p.x += 4
	}
	if context.Input.Mouse.Buttons.Held.Contains(input.MouseButtonLeft) {
		p.x = context.Input.Mouse.Cursor.X
	}
	if context.Input.Keys.Pressed.Contains(input.KeyEscape) {
		context.Scenes.Push(&Pause{}, engine.KeepBelowDrawn)
	}
}

func (p *Play) Draw(canvas *engine.Canvas, alpha float64) {
	x := geom.Lerp(p.previous, p.x, alpha)
	canvas.Clear(color.NRGBA{R: 24, G: 24, B: 40, A: 255})
	canvas.Sprite(p.crate.Sprite(), geom.TranslationMatrix(float32(x), 100).Scale(4, 4), draw.Style{})
}

//go:embed assets/crate.png
var cratePNG []byte

func setup(services engine.Services) (engine.Scene, error) {
	picture, err := png.Decode(bytes.NewReader(cratePNG))
	if err != nil {
		return nil, err
	}

	return &Play{crate: services.Textures.CreateFromImage(picture)}, nil
}

func main() {
	if err := engine.Run(engine.Config{Title: "Play"}, setup, ebitengine.New()); err != nil {
		log.Fatal(err)
	}
}
```

A tick reads the input in `context.Input`, device by device: the keys and the mouse buttons held,
and those pressed and released since the previous tick, the cursor in the pixels the canvas draws
in, and the wheel scrolled since the previous tick. A press reaches one tick, the first after it,
however many ticks a frame runs.

A texture is created from an image through the services, in the setup or later, and reaches the
driver with the next frame. A sprite is a region of it, drawn one pixel per texel unless its
transform scales it, and `draw.Solid` is a sprite of plain white that its tint colors.

`Draw` is given how far the frame is past the last tick, as a fraction of a tick: drawing between
the last two ticks moves the crate smoothly whatever the rate of the display.

A scene changes the stack through `context.Scenes`: `Push`, `Pop` and `Replace` land after the tick
that asks for them. A scene pushed with `KeepBelowDrawn` keeps the scene below drawn beneath it,
whatever their orders, and one pushed with `KeepBelowTicking` keeps it ticking, before itself; a
scene below that does not tick stands still at its last tick. The game ends when the user closes
the window or the last scene is popped.

A map is a grid of [`gravitton/grid`][link-grid]: the matrix of a cell maps the unit square onto
the box of the cell, so a tile of the cell's shape drawn under it fills the cell on every layout:

```go
for cell := range level.All() {
	canvas.Sprite(tile, cell.Matrix().Cast[float32]().Scale(1.0/16, 1.0/16), draw.Style{})
}
```

A camera maps the world onto the screen: its center to the middle, zoomed and turned about it.
The sprites of the world are drawn through the canvas seen through it, the rest straight onto the
screen, and the cursor is taken back into the world through `WorldAt`. A change takes points of the
world, `ZoomAround` a pivot, or of the screen with the `At` forms, `ZoomAt` the cursor, and `Lerp`
draws the camera between two ticks:

```go
camera := draw.Camera{Center: level.Bounds().Center(), Zoom: 2}
world := canvas.Viewport(camera)
world.Sprite(tile, cell.Matrix().Cast[float32]().Scale(1.0/16, 1.0/16), draw.Style{})

clicked := level.IndexAt(camera.WorldAt(context.Screen, context.Input.Mouse.Cursor))
```

Each driver over a library is its own module, so a game never depends on a library it does not
run on:

```shell
go get github.com/gravitton/engine/driver/ebitengine
```

```shell
go get github.com/gravitton/engine/driver/raylib
```

### Tests

`enginetest` runs a game in a test on a headless driver, a sixtieth of a second a frame, with the
input the test sets, and reads back what the scenes drew in the last frame, so a test asserts what
was asked to be drawn rather than the triangles it became:

```go
func TestPlay(t *testing.T) {
	g := enginetest.Start(t, config, setup)
	g.Press(input.KeyArrowRight)
	g.Click(input.MouseButtonLeft, geom.Pt(200.0, 100.0))

	g.Step(10)
	crate := g.CommandsOfOrder(orderCrate)[0]
	if enginetest.Center(crate) != geom.Pt[float32](240, 100) {
		t.Error("the crate is not where it was clicked")
	}
}
```

The engine runs the same way on `driver/headless` alone, with a `Recording` in its config, where a
test needs the frames the driver is given.

A driver is checked against the contract by the conformance suite, run from its `TestMain` on the
main goroutine and reported from a test:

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

The [examples](examples) teach the engine a step at a time, each a program of its own with its
test.

Full reference: [pkg.go.dev][link-go-dev-reference].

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

[link-grid]:                https://github.com/gravitton/grid
