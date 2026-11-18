# Camera

A field of nine by nine boxes in the world, seen through a camera that pans, zooms and turns, and
marks where it is clicked.

New since [scenes](../07-scenes): the boxes are placed in the world rather than on the screen, and
`draw.Camera` maps the world onto the screen: every box is drawn on `canvas.Viewport` of it,
`WorldAt` takes the cursor back into the world, `Pan` moves the world by how far the dragged
cursor moved, and `ZoomAt` and `RotateAt` zoom and turn keeping the point under the cursor where it
is; the zero camera is where it starts and where R puts it back. The camera changes in `Tick` and
is drawn between its last two ticks with `Lerp`. A mark is a point of the world, so it stays on its
box however the camera moves.

## Run

```shell
go -C examples run ./tutorial/08-camera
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
