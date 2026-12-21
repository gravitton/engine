# Shapes

A star, a hexagon, a circle, an ellipse, a sector and a capsule filled and outlined, all but the
circle turning, a track of lines, an arc and Bézier curves and a line through the points clicked
to the cursor, both stroked wide, all seen through a camera a right drag pans and the wheel zooms.

New since [rewind](../17-rewind), whose boxes are all sprites: a shape is drawn as a `draw.Path`,
which the scene keeps and rebuilds every frame after `Reset`, so it allocates nothing once grown.
The star is its points added one by one and closed; the hexagon, the circle, the ellipse, the
sector and the capsule are added whole, each a closed contour of its own, so one path holds all
six, filled with `View.Fill` and outlined with `View.Stroke`. They turn by an angle the scene
steps every tick: the star's points are placed at it, and the others are turned by their own
`Rotate` before they are added. The track is one open contour of a point, an arc, a cubic and a
quadratic Bézier curve and a last point, each piece joined to the end of the one before by a
straight line where it starts elsewhere. The line is the points clicked, in the world under the
camera, and the cursor last, so its last corner turns as the cursor moves. Both are stroked wide
and again thin over themselves to show the path they follow. A `draw.Stroke` gives the width, the
join of the corners and the cap of the ends, which J and C switch. The curves are flattened into
straight pieces for the screen, more of them the closer the camera zooms, so they stay smooth
however close it gets, and every edge fades out over a pixel, so none is jagged. The white guide is
a point wide: zoomed out, it is thinner than a pixel and drawn a pixel wide but fainter, rather
than breaking up.

![Shapes](https://gravitton.github.io/engine/tutorial/18-shapes/screenshot.png)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/18-shapes/), or run it:

```shell
go -C examples run ./tutorial/18-shapes
```

## Input

| Input                       | Action                                                                     |
|-----------------------------|----------------------------------------------------------------------------|
| Left mouse button           | Adds a point to the line                                                   |
| Backspace                   | Takes the last point of the line back                                      |
| Right mouse button, dragged | Pans the view                                                              |
| Wheel                       | Zooms about the cursor                                                     |
| J                           | Switches every corner between a miter, a bevel and a round                 |
| C                           | Switches the ends of the track and the line between butt, square and round |
| Closing the window          | Quits                                                                      |
