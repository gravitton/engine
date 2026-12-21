# Sprite

One box in the middle of the screen, turned an eighth of a turn.

New: `Screen.Draw` records a draw of a sprite under a transform. `draw.SolidSprite` is a sprite of
plain white of a size, which the `Tint` of its style colors, a `draw.Color` as the one the screen is
cleared to; the transform moves it to the middle of the screen, the center of `Screen.Bounds`, and
turns it about its own center.

![Sprite](https://gravitton.github.io/engine/tutorial/02-sprite/screenshot.png)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/02-sprite/), or run it:

```shell
go -C examples run ./tutorial/02-sprite
```

## Input

| Input              | Action |
|--------------------|--------|
| Closing the window | Quits  |
