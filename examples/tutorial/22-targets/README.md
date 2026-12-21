# Targets

A tile painted by dragging the mouse across it on the left, and copies of it on the right, each
tinted, scaled and turning its own way.

New: a scene draws onto more than the screen. `Textures.CreateTarget` creates a texture to draw
into, and the `engine.Canvas` the scene keeps, aimed at it every frame, records onto it as the
screen is recorded onto. The screen starts every frame empty, but a target keeps its pixels until it
is cleared, so each stroke is painted into the tile once and the scene forgets it: a frame draws the
tile and its copies as sprites alone, however much has been painted. A canvas draws only in the
frame it was aimed in, so a tick keeps the strokes of the drag and `Draw` paints them and lets them
go. What a frame draws into a canvas lands before what it draws on the screen, so every copy shows
this frame's paint. The strokes are white, so the tint of each copy is its color.

![Targets](https://gravitton.github.io/engine/tutorial/22-targets/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/22-targets/), or run it:

```shell
go -C examples run ./tutorial/22-targets
```

## Input

| Input                  | Action          |
|------------------------|-----------------|
| Left drag on the tile  | Paints          |
| Backspace              | Clears the tile |
| Closing the window     | Quits           |
