# Camera

A field of nine by nine boxes in the world, seen through a camera that pans, zooms and turns, and
marks where it is clicked.

New since [breakout](../13-breakout), which draws its playfield onto the screen through one scale
matrix: the boxes are placed in a world larger than the screen, and `draw.Camera` maps the world
onto the screen: every box is drawn through the `engine.View` the scene keeps, made to `Look`
through the camera every frame, `WorldAt` takes the cursor back into the world, `Pan` moves the
world by `mouse.Delta`, how far the cursor moved since the tick before, while the button was down
then, so a drag runs from where the button went down to where it came up, and `ZoomAt` and
`RotateAt` zoom and turn keeping the point under the cursor where it is; the zero camera is where it
starts and where R puts it back. The camera changes in `Tick` and is drawn between its last two
ticks with `Lerp`. A mark is a point of the world, so it stays on its box however the camera moves.

![Camera](https://gravitton.github.io/engine/tutorial/14-camera/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/14-camera/), or run it:

```shell
go -C examples run ./tutorial/14-camera
```

## Input

| Input                       | Action                                          |
|-----------------------------|-------------------------------------------------|
| Right mouse button, dragged | Pans the field                                  |
| Mouse wheel                 | Zooms about the cursor                          |
| Q and E, held               | Turn about the cursor, a quarter turn a second  |
| R                           | Puts the camera back where it started           |
| Left mouse button           | Marks the point of the world under the cursor   |
| Closing the window          | Quits                                           |
