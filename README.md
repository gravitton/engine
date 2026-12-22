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

- **Replaceable driver** – the game never names the library under it: `main` picks Ebitengine, raylib or the headless driver, and every driver passes the same conformance suite; on Ebitengine the same game runs in a browser too.
- **Fixed-step simulation** – sixty ticks a second at any display rate, drawn between the last two ticks, so a game moves the same and smoothly on every screen.
- **Scenes** – a stack: a pause pushed over the play freezes it and keeps it drawn beneath, every change lands after the tick that asks for it, the scenes told as they enter, exit, pause and resume, and a fade from one to the next is a scene itself.
- **Input per tick** – the keys and mouse buttons held, pressed and released, the cursor and the wheel, and actions read through the bindings of the scenes; a press reaches one tick, however many a frame runs.
- **Seeded randomness** – one random source of the simulation, seeded by the config and drawn in ticks, the same numbers on every run and architecture.
- **Replays** – a run recorded as its input and played back tick for tick from its seed, every tick checked against a hash of the state of the scenes as plain data.
- **Rewind** – the game run backwards and forwards through a history of its last ticks, and moments kept in memory to return to, the stack and the state of the scenes restored as they were.
- **Saves** – a game kept for years by name, in a directory on a desktop and in the local storage of the page in a browser, written field by field under a version and read back the way its version wrote it, so a later build migrates an older save; checked, and the file holding the old save or the new one whole, whatever stops a write.
- **Determinism checked** – the code a tick runs, marked as simulation, vetted for what a replay cannot reproduce: map order, the wall clock, a random source of its own, transcendentals, goroutines and products a multiply-add may fuse.
- **Sprites, shapes, text and a camera** – textures from images, sprites tinted, sorted and batched and played from the frames of a sheet, paths of the shapes of `gravitton/geometry` filled and stroked, text from a font baked once, on the screen, into a texture drawn at a whole zoom, or in a world seen through a camera; drawn over, added or multiplied, sampled sharp or smooth, clipped to a box and desaturated, the same on every driver.
- **Any density** – the screen measured in points, the cursor and the drawing alike, mapped onto the pixels of the display, so a game is as large on a high-density display and its replay plays the same.
- **Sound** – clips decoded from WAV or QOA files, played at a volume, panned or looping, mixed together on the driver's own audio thread.
- **Interface** – menus, panels and HUDs as a tree of plain widgets the game keeps, laid out, hit and focused in the tick, so a replay presses what the game pressed, driven by the mouse, the keys or a gamepad alike and styled by a theme.
- **Assets** – pictures, sounds and any file of the game's own loaded by path from an `fs.FS`, atlases of sprite packers and Aseprite read into sprites and animations, and a file saved while the game runs loaded again between two ticks.
- **Tests on data** – a game stepped in a test with the input it sets, asserting the sprites it asked to draw and the clips it asked to play, not pixels and samples.

The rules behind them are in the [package documentation][link-go-dev-reference].

## Installation

```shell
go get github.com/gravitton/engine
```

```go
import "github.com/gravitton/engine"
```

## Usage

A game is a stack of scenes. The engine ticks the top one sixty times a second and draws it every
display frame, starting from the scene its setup returns, on the driver `main` picks:

```go
type Play struct {
	crate draw.Texture
	x     clock.Interpolated[float64]
}

func (p *Play) Tick(context *engine.Context) {
	x := p.x.Current()
	if context.Input.Keys.Held.Contains(input.KeyArrowRight) {
		x += 4
	}
	p.x.Set(x)
}

func (p *Play) Draw(screen *engine.Screen, alpha float64) {
	x := p.x.At(alpha, geom.Lerp)
	screen.Clear(draw.RGB(24, 24, 40))
	screen.Draw(p.crate.Sprite(), geom.TranslationMatrix(x, 100).Scale(4, 4), draw.Style{})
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
		slog.Error("run", "err", err)
		os.Exit(1)
	}
}
```

`Tick` advances the game by one tick of a fixed duration. `Draw` is given how far the frame is past
the last tick, as a fraction of a tick: drawing between the last two ticks moves the crate smoothly
whatever the rate of the display. `clock.Interpolated` keeps a value at both ticks, set once a
tick, and `Reset` jumps it with nothing drawn between; beside it, `clock` counts spans of ticks, a
`Timer` that ends and a `Ticker` that repeats, each drawn by its progress at the alpha.

The errors are those of [`gravitton/errors`][link-errors]: a message the same wherever a kind of
error happens, and what varies, such as the offset of a file that broke, as fields beside it, which
`slog` logs and `log.Fatal` would not print.

### Input

A tick reads the input in `context.Input`, device by device. `Held` is what is down at the tick,
`Pressed` and `Released` what changed since the tick before; a press reaches one tick, the first
after it, however many ticks a frame runs:

```go
keys, mouse := context.Input.Keys, context.Input.Mouse

if keys.Pressed.Contains(input.KeySpace) {
	p.jump()
}
if !keys.Held.IsEmpty() {
	p.wake()
}
if keys.Pressed.ContainsAny(input.KeyEscape, input.KeyP) {
	p.pause()
}
if mouse.Pressed.Contains(input.MouseButtonLeft) {
	p.target = mouse.Cursor
}
if mouse.HeldBefore().Contains(input.MouseButtonRight) {
	p.camera = p.camera.Pan(mouse.Delta)
}
p.turn += keys.Held.Sign(input.KeyQ, input.KeyE)
p.walk(keys.Held.Direction(input.KeyA, input.KeyD, input.KeyW, input.KeyS))
p.zoom += mouse.Wheel.Y
```

A key is named by its place on the keyboard, whatever its layout prints on it. The cursor is in the
points the screen is drawn in; `mouse.Delta` is how far it moved, and the wheel what it scrolled,
since the tick before. `HeldBefore` is what was down at the tick before, so a drag pans from the
tick after the press to the tick of the release; `Sign` is minus one, zero or one by which of two
keys a set holds, and `Direction` the way of four it holds, one of eight or none, opposite keys
canceling, so a diagonal moves as fast as a straight line and a game that moves four ways keeps
the cardinal ones.

A game may name what the player does as actions of its own instead, bound to keys and mouse
buttons. A scene gives its bindings through `Bindings`, and reads the actions of the tick in
`context.Actions`:

```go
const (
	_ input.Action = iota
	Left
	Right
	Jump
	Restart
)

func NewPlay() *Play {
	p := &Play{}
	p.bindings.BindKeys(Left, input.KeyArrowLeft, input.KeyA)
	p.bindings.BindKeys(Right, input.KeyArrowRight, input.KeyD)
	p.bindings.BindKeys(Jump, input.KeySpace)
	p.bindings.BindModifiedKeys(Restart, input.ModifierControl, input.KeyR)

	return p
}

func (p *Play) Bindings() *input.Bindings {
	return &p.bindings
}

func (p *Play) Tick(context *engine.Context) {
	p.x += context.Actions.Held.Sign(Left, Right) * speed
	if p.grounded() && context.Actions.PressedWithin(Jump, 8) {
		p.jump()
	}
	if context.Actions.Pressed.Contains(Restart) {
		p.restart()
	}
}
```

Actions are read as keys are, `Sign` and `HeldBefore` included, and `PressedWithin` keeps a press
for the few ticks a jump pressed just before landing needs. A binding may take modifiers, Shift,
Control, Alt or Meta, held with its key, and while they are held it wins over the bindings of the
key with fewer, so Control with R restarts and never also does what R alone does. The bindings of
every scene that ticks are read, the top scene's first, and a key they bind is hidden from the
scenes below, so a menu over a play that goes on beneath takes its own keys and leaves the play the
rest.

### Drawing

A scene draws by recording onto the screen; nothing is drawn as it is recorded. The screen is
measured in points, which the engine maps onto the pixels of the display, two to a point on most
high-density ones, so a game is as large on any. A sprite is a region of a texture, drawn with its
origin, its center unless it is given another, on the origin of its transform, a matrix of
[`gravitton/geometry`][link-geometry], one point per texel unless the transform scales it. Its style
gives it a tint and an order:

```go
sheet := draw.Sheet{Texture: services.Textures.CreateFromImage(picture), Cell: geom.SzU(16)}
tile := sheet.Sprite(1, 0)

screen.Draw(tile, geom.TranslationMatrix[float64](200, 100), draw.Style{})
screen.Draw(draw.SolidSprite(geom.Sz(60, 60)), geom.TranslationMatrix[float64](200, 100), draw.Style{
	Tint:  draw.RGB(240, 130, 60),
	Order: 1,
})
```

A texture is created in the setup or later and reaches the driver with the next frame. A sheet cuts
it into a grid of cells of one size, a sprite by column and row, and a sprite of any other region is
a `draw.Sprite` of the texture and the box of its texels. `draw.SolidSprite` is plain white, which
its tint colors, and `draw.UnitSprite` one of a single texel, which the matrix of a box draws
filling it, as `engine.FillBox` does; a `draw.Color` is the tint of a style and what the screen is
cleared to alike. The sprites of a frame are sorted by their order, lowest beneath, and drawn in as
few draws as they fit.

A shape is drawn as a path: a game keeps one, adds the values of `gravitton/geometry` to it, each
by the method named for its kind, and fills it, strokes it or both. Points and open kinds, arcs and
Bézier curves among them, go on along one contour, and a closed kind, a circle or an ellipse as
well as a polygon, is a contour of its own; `Reset` keeps the memory, so a path rebuilt every frame
allocates nothing:

```go
outline.Reset()
outline.RegularPolygon(hexagon)
outline.Circle(geom.Circ(geom.Pt(120.0, 0.0), 30.0))
outline.PointXY(0, 0)
outline.Arc(geom.Ac(geom.Pt(40.0, 0.0), 40.0, 0, geom.Pi/2))

screen.Fill(&outline, geom.IdentityMatrix[float64](), draw.Style{Tint: draw.RGB(240, 130, 60)})
screen.Stroke(&outline, draw.Stroke{Width: 4, Join: draw.JoinRound, Cap: draw.CapRound}, geom.IdentityMatrix[float64](), draw.Style{})
```

A stroke is a band of its width centred on the path, in the path's space, so a camera's zoom
scales it; its corners are mitered up to a limit, beveled or rounded, and the ends of an open
contour butt, square or round. A curve is flattened into as many straight pieces as keep it within
a quarter of a pixel of the display, so it stays smooth at any zoom, and every edge fades out over a
pixel, so shapes are antialiased the same on every driver; a shape or a stroke thinner than a pixel
is spread over one and fainter rather than lost.

A map is a grid of [`gravitton/grid`][link-grid]: the matrix of a cell maps the unit square onto
the box of the cell, so a tile drawn under it fills the cell on every layout:

```go
for cell := range level.All() {
	screen.Draw(tile, cell.Matrix().Scale(1.0/16, 1.0/16), draw.Style{})
}
```

The style also says how a sprite or a path lands on what is beneath it: its filter reads the
texels of a sprite drawn larger than its texture by the nearest or blended between them; its effect
changes its colors as they land; its blend draws it over, adds it, as light, or multiplies, as a
shadow; and its clip is a box of the target, in points, it is drawn within, whatever its transform,
the whole target where it has none:

```go
screen.Draw(glow.Sprite(), geom.TranslationMatrix[float64](200, 100).Scale(10, 10), draw.Style{
	Tint:   draw.RGB(255, 0, 0),
	Filter: draw.FilterLinear,
	Effect: draw.Effect{Desaturation: 0.5},
	Blend:  draw.BlendAdd,
	Clip:   draw.ClipTo(geom.Bx(geom.Pt(100, 50), geom.Pt(300, 150))),
})
```

### Targets

A target is what a scene draws onto: the screen, or a texture created to be drawn into, such as
pixel art drawn at its own size and then onto the screen at a whole zoom, every texel a square. The
scene keeps a canvas and aims it at such a texture in every frame it draws into it, recorded onto as
the screen is, in its texels, and the texture is then drawn as any texture's sprite:

```go
pixels := services.Textures.CreateTarget(geom.Sz(320, 180))

s.canvas.Aim(screen, pixels)
s.canvas.Clear(draw.RGB(24, 24, 40))
s.canvas.Draw(hero, geom.TranslationMatrix[float64](160, 90), draw.Style{})

screen.Draw(pixels.Sprite(), geom.TranslationMatrix[float64](640, 360).Scale(4, 4), draw.Style{})
```

What a frame draws into its canvases lands before what it draws on the screen, so the screen shows
the picture of the same frame. A target keeps what it was drawn into until it is cleared, and a
canvas is seen through a camera as the screen is. A canvas or a view kept from an earlier frame and
not aimed again panics as it draws, so one never draws into another frame's target.

### Camera

A camera maps the world onto the screen: its center to the middle, zoomed and turned about it. The
sprites of the world are drawn through a view the scene keeps and makes look through it every
frame, the rest straight onto the screen, and the cursor is taken back into the world through
`WorldAt`:

```go
camera := draw.Camera{Center: level.Bounds().Center(), Zoom: 2}
s.world.Look(screen, camera)
s.world.Draw(tile, cell.Matrix().Scale(1.0/16, 1.0/16), draw.Style{})

clicked := level.IndexAt(camera.WorldAt(context.Screen, context.Input.Mouse.Cursor))
```

A change takes a point of the world, as `ZoomAround` a pivot, or of the screen with the `At` forms,
as `ZoomAt` the cursor. `Lerp` draws the camera between two ticks.

### Text

Text is drawn with a font baked in the setup with the runes it will draw from a `text.Typeface`, a
TrueType or OpenType file parsed once through [`golang.org/x/image/font`][link-x-image] and baked at
each size it is drawn at, or with the basic font, a fixed face of the printable ASCII runes that
needs no file. Its glyphs are drawn as sprites, onto the screen or through a camera into the world,
the point of the text's box an anchor names on the origin of the transform: a corner, the middle of
an edge, or the center for `geom.DirectionNone`, as `geom.Box.Anchor` names them, so a score sits at
a margin and a title on the middle of the screen:

```go
typeface, err := text.TypefaceFromBytes(ttf)
font := typeface.Font(18, 1, services.Textures, text.ASCII)

font.Draw(screen, "Score: "+strconv.Itoa(points), geom.TopLeft, geom.TranslationMatrix[float64](12, 12), draw.Style{Order: 1})
font.Draw(screen, "Paused", geom.DirectionNone, geom.TranslationMatrix(screen.Bounds().Center().XY()), draw.Style{Order: 1})
```

A rune the font was not baked with draws nothing; `text.ASCII` is the printable runes of ASCII, to
add the letters of a language to. `Measure` gives the size of the text as `Draw` lays it out, and
`LineHeight` the distance between two lines. `Draw` leaves an annotation of the text beside its glyphs,
and `Texts` returns the texts the font annotated among the commands of a frame, as it was given them,
so a test asserts the words rather than the glyphs:

```go
assert.Equal(t, slices.Collect(font.Texts(g.Annotations(), g.Commands())), []string{"Score: 3"})
```

### Animation

An animation is a strip of frames, sprites of regions of one sheet shown one after another for a
number of ticks each, added in the setup to the table of the game. A scene keeps a player, plain
data counted in ticks, ticks it every tick and asks it to play the animation of what its sprite
does, which starts it over only when it changes:

```go
walk := animations.Add(animation.Strip{Frames: steps, Loop: true})

hero = hero.Tick().Play(walk)

screen.Draw(animations.Sprite(hero), transform, draw.Style{})
```

A strip that does not loop stays on its last frame, and `IsDone` reports when it has shown it whole.

### Interface

An interface is a tree of widgets, plain structs the scene keeps, under a `ui.Root` it ticks and
draws. The root lays the tree out over the screen in the tick, hands the clicks, the keys and the
text typed to the widgets, and draws them as the last tick laid them out:

```go
type menu struct {
	root ui.Root
	play ui.Button
}

func newMenu(theme ui.Theme) *menu {
	m := &menu{play: ui.Button{Text: "Play", OnClick: func(event *ui.Event) {
		event.Context().Scenes.Push(newPlay(), engine.KeepNone)
	}}}
	m.root = ui.Root{Theme: theme, Child: &ui.Anchor{Child: &m.play}}

	return m
}

func (m *menu) Tick(context *engine.Context) {
	m.root.Tick(context)
}

func (m *menu) Draw(screen *engine.Screen, _ float64) {
	m.root.Draw(screen)
}
```

Tab, the arrows and the directional pad of a gamepad move the focus between the controls, and
Enter, Space or the south button presses the one with it. A menu over a play going on beneath is
a `Claimer` returning `Root.Claim`, the mouse over its widgets and the keys while one has the
focus, so the play keeps the rest.

A theme is derived from a font and a few colors, every style of it a flat box drawn once, which a
game restyles where it likes:

```go
theme := ui.FlatTheme(services.Textures, ui.FlatThemeOptions{
	Font:       text.BasicFont(services.Textures),
	Text:       draw.RGB(230, 232, 240),
	Disabled:   draw.RGB(110, 116, 136),
	Background: draw.RGB(22, 26, 40),
	Surface:    draw.RGB(52, 60, 84),
	Field:      draw.RGB(18, 20, 32),
	Border:     draw.RGB(72, 82, 112),
	Accent:     draw.RGB(120, 150, 230),
	Width:      1,
	Radius:     6,
})
```

### Sound

A clip is sound decoded into a buffer from a WAV file, or a QOA file a fifth of its size kept
encoded and decoded as it plays, loaded once through the audio of the services and played from a
tick, from its start, at a volume in decibels and panned between the channels:

```go
knockSound, err := audio.DecodeWAV(bytes.NewReader(knockWAV))
knock := services.Audio.Load(knockSound)
music, err := services.Audio.LoadEncoded(musicQOA)
tune := services.Audio.Play(music, audio.Playback{Volume: -9, Loop: true, Bus: musicBus})

p.audio.Play(knock, audio.Playback{Volume: -6, Pan: -0.5})
p.audio.SetBusVolume(musicBus, -6)
p.audio.Stop(tune)
```

`Play` returns the voice a clip plays in, and `Stop` ends it, a looping tune as well as a short
knock. A playback names the bus it plays on, the zero bus unless it names another, and
`SetBusVolume` turns a bus louder or quieter, so a slider of the settings moves the music apart from
the effects; `SetVolume` turns the whole mix. Both change the clips playing and those played later.
The engine mixes every clip playing into the stereo stream of the driver, which pulls it on a thread
of its own; the audio is the one part of the engine safe for concurrent use. On a driver without
audio, or on a machine with no audio device, the game plays silent, and `IsHeard` says so, for a
menu to show.

A listener places a sound in the world: panned by how far across from it the sound lies, quieter
with the distance and dropped past its hearing. `Volume` turns the share a slider shows into the
volume it is heard at, the same bits on every machine, so a tick sets a bus by it:

```go
listener := audio.Listener{At: p.ship, Spread: 200, Hearing: 600, Fading: 18}
if placed, heard := listener.Place(rock, audio.Playback{Volume: -6}); heard {
	p.audio.Play(crash, placed)
}
p.audio.SetBusVolume(musicBus, audio.Volume(p.profile.music))
```

### Assets

The files of a game are an `fs.FS` in its config, embedded in the program or a directory on disk,
loaded by path through the assets of the services: a picture into a texture, a sound into a clip,
and any other file through a decoder of the game's own into a value its handle gives:

```go
crate, err := services.Assets.Texture("crate.png")
knock, err := services.Assets.Clip("knock.wav")
level, err := services.Assets.Load("level.txt", parseLevel)

rows := p.level.Get(p.assets)
```

`atlas.Parse` reads the JSON a packer of sprites writes beside its picture, or Aseprite beside a
sheet: a sprite by the name of its frame, and the strip of an animation by its tag, each frame shown
for the time the editor gave it. With `HotReload` in the config, a file saved while the game runs is
loaded again between two ticks: a texture takes the new pixels, a clip the new sound, and a handle
the new value from the next tick. A value loaded again is recorded with a replay, the bytes of its
files before the tick it lands in, so the replay loads it again at that tick. A file that fails to
load again keeps what it had.

### Scenes

A scene changes the stack through `context.Scenes`; `Push`, `Pop`, `Replace`, `ReplaceBelow`, the
scene below the top replaced while the top stays, and `Reset`, every scene removed and one alone in
their place, land after the tick that asks for them:

```go
if context.Input.Keys.Pressed.Contains(input.KeyEscape) {
	context.Scenes.Push(&Pause{}, engine.KeepBelowDrawn)
}
```

A scene pushed with `KeepBelowDrawn` keeps the scene below drawn beneath it, whatever their
orders, and one pushed with `KeepBelowTicking` keeps it ticking, before itself; a scene below that
does not tick stands still at its last tick. The game ends when the user closes the window or the
last scene is popped.

A scene is told as the stack changes through the methods it has: `Enter` as it is pushed, before
its first tick, `Exit` as it leaves, `Pause` as a scene is pushed above it and `Resume` as that one
is popped. The first scene enters on the first tick, with the screen and the random source, and
every scene exits as the game ends:

```go
func (p *Play) Enter(context *engine.Context) error {
	p.scatter(context.Random)

	return nil
}
```

A transition is a scene of its own. A `scene.Fade` pushed with `KeepBelowDrawn` fades the screen
to a color, puts the next scene in place of the one below through `ReplaceBelow` and fades back in:

```go
context.Scenes.Push(&scene.Fade{Next: newPlay(), Ticks: 20, Color: black}, engine.KeepBelowDrawn)
```

### Randomness

The `Seed` of the config seeds `context.Random`, the one random source of the simulation, so a
tick draws the same numbers on every run:

```go
lean := context.Random.Range(-maxLean, maxLean)
```

### Replays

A run is its seed and its input. `Config.RecordTo` records a run: the input and the screen of every
tick, and the hash of the state it left. `Config.PlayFrom` plays one back on a game of its own, from
its seed, each tick given the input it was recorded with, and a tick that leaves another state
ends the game with `engine.ErrDiverged`, the tick as a field. A scene that is a `Snapshotter`
passes its state to the hash, value by value, plain data, slices and strings of it, through the
visitor its `Snapshot` is given, as the snapshot of an `ecs` world or a `container` takes:

```go
func (p *Play) Snapshot(visit func(pointer any)) {
	visit(&p.ship)
	visit(&p.rocks)
}
```

A replay is bound to the build that recorded it. It holds a hash of how the state it started from is
laid out, the types visited and their fields, and one of state laid out otherwise is refused with
`engine.ErrOtherLayout` before its first tick, rather than diverging at it. A replay is written to a
file by `WriteFile` and read back by `ReadFile`, as a save is, behind a checksum, and in a test
`enginetest.CheckReplay` records a run, plays it back and names any value of the scene it ends
holding otherwise.

### Rewind

`Config.History` keeps the input of the last ticks and a capture every so many, and
`context.Timeline` moves along them: a `Step` back in every tick runs the game backwards, a step forward runs it again
along the ticks gone back from, and a step of zero holds it still, the ticks ahead kept until a
tick that asks for no step goes on live and drops them. A game keeps captures of its own, a quick
save in memory:

```go
if actions.Pressed.Contains(save) {
	context.Timeline.Capture(&p.saved)
}
if actions.Pressed.Contains(load) {
	context.Timeline.Restore(&p.saved)
}
```

A capture holds the scenes on the stack and what each `Snapshotter` passes its visitor, and a
restore puts them back after the tick that asks, the changes of the tick dropped and every sound
played since stopped. A run that rewinds replays as it ran, and in a test `enginetest.CheckRewind`
restores a capture, runs the same steps again and names any value of the scene no snapshot holds.

What several scenes share, a profile the title lists and the play changes, is tracked once in the
setup and passed before the stack, so each scene passes its own fields alone:

```go
services.Shared.Track(profile)
```

### Saves

A save is what a game keeps between runs, written field by field so it outlives the layout of the
state it came from, never the memory a capture holds. `save.NewEncoder` writes the fields under
the version of the save, and `WriteFile` writes beside the file, syncs to the disk and moves the
save over it, so the file holds the old save or the new one whole, whatever stops the write:

```go
e := save.NewEncoder(2)
e.Uint(uint64(len(p.boxes)))
for _, b := range p.boxes {
	e.Float(b.X)
	e.Float(b.Y)
	e.Uint(uint64(b.color))
}
err := e.WriteFile(path)
```

A game keeps its saves by name where `Config.Saves` places them: a directory under the user's
configuration directory on a desktop, and keys of the local storage of the page in a browser. A
name is lower-case letters, digits, hyphens and underscores, the same file or key on every
platform, and any other is refused with `engine.ErrInvalidSaveName`.

```go
config := engine.Config{Title: "Boxes", Saves: "studio/boxes"}
```

A tick never writes a save itself, since it may run again: it asks the `Saves` of its context,
and the engine keeps the save after the tick, off the loop, logging a write that fails:

```go
context.Saves.Write("boxes", e)
```

The setup reads a save back through the `Saves` of its services, never a tick, which a replay
would run again with whatever is kept by then. `ReadVersion` says what is kept under a name by
the version the game writes: none, a save it could not read, one newer, which it gives no decoder
of, one older or one current. The decoder reads the fields in the same order, its `Version`
telling which fields the save holds, so a game reads every version it ever wrote. A field read
past the end returns zero, so the game reads every field and checks `Err` once:

```go
d, status, err := services.Saves.ReadVersion("boxes", 2)
switch status {
case engine.SaveNone:
	return nil
case engine.SaveUnreadable:
	return err
case engine.SaveNewer:
	return errors.New("boxes: a save of a newer version")
case engine.SaveOlder, engine.SaveCurrent:
}
boxes := make([]box, d.Uint())
for i := range boxes {
	boxes[i].X, boxes[i].Y = d.Float(), d.Float()
	if d.Version() >= 2 {
		boxes[i].color = d.Uint()
	}
}
return d.Err()
```

A part of the game that may come and go writes its fields in a section of its own, after the
others: `Encoder.Section` starts it under a name, and `Decoder.Section` finds it, skipping those
before it, a section the save does not hold reading zero, so a game adds or drops one without a
new version:

```go
e.Section("settings")
e.Bool(p.sound)

sound := d.Section("settings").Bool()
```

### Determinism

A replay reproduces a run only while its ticks follow rules no compiler checks: no range over a
map, no wall clock, no files or network, no random source but the context's, no transcendental of
`math`, no goroutine, and every product rounded before it is added. The `determinism` passes of the `analysis` module
check them, in a module of its own so the engine gains no dependency for it, over the code marked
as simulation: the directive in a doc comment marks its function, and above the package clause the
whole file.

```go
// Tick moves the ship and the rocks.
//
//engine:simulation
func (p *Play) Tick(context *engine.Context) {
```

A game adds its command as a tool of its module:

```shell
go get -tool github.com/gravitton/engine/analysis/cmd/enginevet
```

and runs it alone, or as the tool of `go vet`:

```shell
go tool enginevet ./...
```

### Drivers

Each driver over a library is its own module, so a game never depends on a library it does not
run on:

```shell
go get github.com/gravitton/engine/driver/ebitengine
```

```shell
go get github.com/gravitton/engine/driver/raylib
```

A driver written elsewhere implements the `driver` package alone and is checked against it by the
conformance suite, run from its `TestMain` on the main goroutine and reported from a test:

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

### Tests

`enginetest` runs a game in a test on the headless driver, a sixtieth of a second a frame, with the
input the test sets, and reads back what the scenes drew and played in the last frame:

```go
func TestPlay(t *testing.T) {
	g := enginetest.Start(t, engine.Config{}, setup)
	g.Hold(input.KeyArrowRight, 10)

	crate := g.Commands()[0]
	if enginetest.Center(crate) != geom.Pt[float32](40, 100) {
		t.Error("the crate did not move four points a tick")
	}
}
```

`g.Plays()` gives the clips the frame played with their playback, so a test asserts a sound was
asked for rather than the samples it became, and `g.IsEnded()` reports that the game ended, its
last scene popped or its window asked to close. `g.Capture()` runs a frame and returns the pixels
the headless driver drew it as, where the picture itself matters. The engine runs the same way on
`driver/headless` alone, with a `LastFrame` in its config, where a test needs the frames the driver
is given.

The [examples](examples) teach the engine a step at a time, each a program of its own with its
test, and every one plays [in the browser](https://gravitton.github.io/engine/).

### Packages

Each arrow points from a group of packages to one it builds on:

```mermaid
flowchart TD
    layers["<b>Layers</b><br/>scene, text, atlas, ui, debug, enginetest"]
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

The engine is the core a game builds on, and the layers add to it through its public API alone,
`enginetest` running a game on the headless driver. The simulation packages hold what a tick
keeps and draws from, for the simulation of any game. The I/O packages hold what a game draws,
reads and plays, and are the only ones the driver contract and the drivers import besides it, so a
driver needs nothing of the engine; only `main` names one. A test checks every import of the
module against these arrows.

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

[link-errors]:              https://github.com/gravitton/errors
[link-geometry]:            https://github.com/gravitton/geometry
[link-grid]:                https://github.com/gravitton/grid
[link-x-image]:             https://pkg.go.dev/golang.org/x/image/font
