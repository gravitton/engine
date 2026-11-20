# Examples

Every example is a program of its own, run from the root of the engine on Ebitengine:

```shell
go -C examples run ./tutorial/01-hello
```

Any of them runs on raylib with the `raylib` tag:

```shell
go -C examples run -tags raylib ./tutorial/01-hello
```

## Tutorial

A ladder of small games, each adding one idea to the one before. Read them in order; each is one
`main.go` of a few dozen lines with its test beside it, written with `enginetest`.

1. [hello](tutorial/01-hello) – a window cleared to one color: a game, its setup and a scene.
2. [sprite](tutorial/02-sprite) – a solid box, tinted and turned: a sprite under a transform.
3. [picture](tutorial/03-picture) – the crate from an embedded PNG: a texture and a region of it.
4. [motion](tutorial/04-motion) – a box crossing the screen: ticks, and drawing between them.
5. [keyboard](tutorial/05-keyboard) – a box steered by the arrows: keys held and pressed.
6. [mouse](tutorial/06-mouse) – a box under the cursor: the cursor, the buttons and the wheel.
7. [scenes](tutorial/07-scenes) – a title, a play, a pause and a minimap: the stack of scenes.
8. [camera](tutorial/08-camera) – a field of boxes in the world: a camera that pans, zooms and turns.
9. [collide](tutorial/09-collide) – a ball bouncing off boxes: a contact, its normal and its depth.
10. [random](tutorial/10-random) – boxes scattered at random: a seeded source the scene holds.
11. [text](tutorial/11-text) – a heading, Czech and a count in a TrueType font: faces baked once, measured and drawn as sprites.
12. [sound](tutorial/12-sound) – a knock where the screen is clicked: a WAV clip loaded once, played panned and at a volume.

## Showcase

What the engine draws with the `gravitton` libraries.

- [tilemap](showcase/tilemap) – the map of the libraries on a `grid` of each layout, a scout walking
  the cheapest path to a goal and lighting what it sees.
