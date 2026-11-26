# Shapes

A star filled and outlined and a wide line bent at the cursor, their corners mitered or beveled and
the ends of the line butt or square.

New since [rewind](../17-rewind), whose boxes are all sprites: a shape is drawn as a `draw.Path`,
which the scene keeps and rebuilds every frame after `Reset`, so it allocates nothing once grown.
The star is its points added one by one and closed, filled with `screen.Fill` and outlined with
`screen.Stroke`; the line is three points left open, stroked wide and again thin over itself to
show the path it follows. A `draw.Stroke` gives the width, the join of the corners and the cap of
the ends, which J and C switch.

## Run

```shell
go -C examples run ./tutorial/18-shapes
```

## Input

| Input              | Action                                                |
|--------------------|-------------------------------------------------------|
| Cursor             | Bends the line                                        |
| J                  | Switches every corner between a miter and a bevel     |
| C                  | Switches the ends of the line between butt and square |
| Closing the window | Quits                                                 |
