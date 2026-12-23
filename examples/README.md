# Examples

Every example plays [in the browser](https://gravitton.github.io/engine/), built by CI from the
code of `main`. Each is a program of its own, run from the root of the engine on Ebitengine:

```shell
go -C examples run ./tutorial/01-hello
```

Any of them runs on raylib with the `raylib` tag:

```shell
go -C examples run -tags raylib ./tutorial/01-hello
```

## Tutorial

A ladder of small games, each adding one idea to the one before. Read them in order; each is one
`main.go`, a few dozen lines at first and a hundred or so later, with its test beside it, written
with `enginetest`. A step marked
**game** adds no idea of its own but puts steps above it to work in one complete game, a few
hundred lines in files split by subject, its README showing which steps it uses and where.

1. [hello](tutorial/01-hello) – a window cleared to one color: a game, its setup and a scene.
2. [sprite](tutorial/02-sprite) – a solid box, tinted and turned: a sprite under a transform.
3. [picture](tutorial/03-picture) – the crate from an embedded PNG: a texture and a region of it.
4. [keyboard](tutorial/04-keyboard) – a box steered by the arrows: state changed in ticks, keys
   held and pressed.
5. [mouse](tutorial/05-mouse) – a box under the cursor: the cursor, the buttons and the wheel.
6. [random](tutorial/06-random) – boxes scattered at random: a seeded source the engine holds.
7. [text](tutorial/07-text) – a heading, Czech and a count in a TrueType font: faces baked once,
   measured and drawn as sprites.
8. **[snake](tutorial/08-snake)** · **game** – a snake steered round a board of cells, growing by
   the apples it eats until it crashes, and another game on Space; the board a `grid` asked of the
   cell ahead.
9. [motion](tutorial/09-motion) – a box crossing the screen: drawing between the ticks, smooth on
   a screen of any rate.
10. [scenes](tutorial/10-scenes) – a title fading into a play, a pause and a minimap: the stack of
    scenes.
11. [collide](tutorial/11-collide) – a ball bouncing off boxes: a contact, its normal and its
    depth.
12. [sound](tutorial/12-sound) – a knock where the screen is clicked over a tune that loops: WAV
    and QOA clips played panned and at a volume, looped, stopped, and the tune turned up and
    down on a bus of its own.
13. **[breakout](tutorial/13-breakout)** · **game** – a wall of bricks cleared with a ball off a
    paddle, three waves of it, won, lost and started again; the ball swept so it never passes a
    brick.
14. [camera](tutorial/14-camera) – a field of boxes in the world: a camera that pans, zooms and
    turns.
15. [actions](tutorial/15-actions) – a box run and jumped by keys and mouse buttons at once, under
    a menu that takes its own: actions through bindings, contexts that hide what they bind, a
    buffered jump.
16. [replay](tutorial/16-replay) – boxes drifting from one seed and one steered among them, a run
    written to a file and played back from it: the input of every tick recorded, a scene's state
    as plain data, and every tick played back checked against the state it left.
17. [rewind](tutorial/17-rewind) – a row of dominoes toppled to ring a bell, its fall run backwards
    and forwards through its last ten seconds to set it again, and moments kept in slots to return
    to: a history of captures, and captures a game keeps.
18. [shapes](tutorial/18-shapes) – a row of turning shapes filled and outlined, a track of lines,
    an arc and Bézier curves and a line clicked out to the cursor, both stroked wide, through a
    camera panned and zoomed: a path rebuilt every frame, its curves smooth at any zoom, its
    corners mitered, beveled or rounded and its ends butt, square or round.
19. [crowd](tutorial/19-crowd) – a field of circles kept apart where they meet, and bursts of more
    at the center: a spatial hash for the pairs that may touch, and a collision of circles for
    those that do.
20. [saves](tutorial/20-saves) – a board of boxes placed and deleted by clicks, saved and
    loaded: a game kept in a file field by field under a version, a save of an older version read
    and an unknown one refused.
21. **[asteroids](tutorial/21-asteroids)** · **game** – a ship among rocks drifting in a world
    larger than the screen, shooting them apart and collecting the crystals they leave: a world
    wrapped at its edges, seen through a camera that follows the ship across them.
22. [targets](tutorial/22-targets) – a tile painted by dragging the mouse and its copies tinted,
    scaled and turning: a texture drawn into that keeps its pixels, drawn as sprites.
23. [effects](tutorial/23-effects) – three lights mixing over a stage, toward white added and toward
    black multiplied, cut at its edges and faded to gray: blends, filters, clips and effects.
24. [animation](tutorial/24-animation) – a walker standing, walking and waving: the frames of a
    sheet played in ticks, the animation switched by what the walker does.
25. [assets](tutorial/25-assets) – a campfire between a crate and a barrel, blazing up as a click
    throws a log on: pictures, sounds and atlases loaded from files, and a file changed while it
    runs shown at once.
26. [ecs](tutorial/26-ecs) – fireworks: rockets rising and bursting into rings of sparks that fall
    and burn out: entities of components, systems that range queries of them, and entities ended
    and made while ranged.
27. [ui](tutorial/27-ui) – the menu of a game, to play, to step the difficulty and to quit: widgets
    laid out in a tree, driven by the mouse, the keys or a gamepad and drawn in a flat theme.
28. [debug](tutorial/28-debug) – a box of bouncing balls under the debug tools: a console of
    commands, an overlay of the frames and the balls, a loop of the last seconds, bug reports, and a
    rebuild that goes on where the game stood.
29. **[platformer](tutorial/29-platformer)** · **game** – a hero run and jumped across three dark
    caves, shooting slimes and collecting coins on the way to the flag, under a title, a pause and
    settings: a level of solid tiles a body stands on, runs into and falls between, drawn at its
    pixel size and lit.

## Showcase

What the engine draws with the `gravitton` libraries.

- [geometry](showcase/geometry) – one shape of every kind of `gravitton/geometry` in a field, a ray
  reflected off them, balls bouncing among them, a diamond clipped by them and a pellet swept
  against them.
- [grid](showcase/grid) – the map of the libraries on a `gravitton/grid` of each layout, a scout
  walking the cheapest path to a goal and lighting what it sees, among trees and hills drawn back
  to front.
- [ui](showcase/ui) – the widgets of `ui` on pages switched by tabs and restyled by palettes, in a
  panel that claims the mouse from the field ticking beneath it.

## Pictures

The picture in the README of every example is drawn by its `TestDemo` on the headless driver, from
a scripted run: a looping screencast of a game, a showcase or a step whose idea moves, and a
screenshot of a step one frame shows whole. The pictures are not kept in the repository: CI draws
them as it builds the site and publishes each beside its game, where the README shows it from. The
tests skip unless `DEMO` is set; with it, they write the pictures beside each example:

```shell
DEMO=1 go -C examples test -run TestDemo ./...
```
