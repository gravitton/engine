# Geometry

A lab of [`gravitton/geometry`][link-geometry], live: one shape of every kind standing in a field,
and four things happening among them, each the work of one call.

- **`geom.Raycast`** – a ray from the left edge toward the cursor, reflected where it first reaches
  a shape or a ball, six times at most, with the normal drawn at every reflection. A ray reflected
  into the notch of the polygon or the sector reaches the same shape again on the far side.
- **`geom.Collide`** – balls moving among the shapes, moved out of what they overlap by
  `Contact.Separation` and turned away by `Vector.Reflect`, and bouncing off each other through
  `Circle.CollideCircle` as two balls of one mass do; a ball is tinted for a moment after it
  touches something, with the normal of every contact drawn.
- **`Polygon.ClipPolygon`** – a diamond the left mouse button drags, filled where it overlaps a
  polygon, a rectangle, the hexagon or the box, and tinted where it overlaps any shape at all,
  through `geom.Intersects`.
- **`geom.Sweep`** – a pellet Space fires toward the cursor, flying farther in a tick than the
  segment is thick, swept along its flight so it stops where it first touches a shape rather than
  passing through.

Every shape is added to a `draw.Path` as the geometry value it is, a circle as a circle, an ellipse
as an ellipse, and flattened by the renderer at the zoom it is drawn at, so it stays smooth as the
camera closes in. The shapes are held as `geom.Shape` values, which is what lets one loop cast,
collide and sweep against all of them; a call through the interface allocates, so a game that
knows its shapes calls the method of each kind instead.

![Geometry](https://gravitton.github.io/engine/showcase/geometry/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/showcase/geometry/), or run it:

```shell
go -C examples run ./showcase/geometry
```

## Input

| Input                       | Action                                        |
|-----------------------------|-----------------------------------------------|
| Cursor                      | Aims the ray                                  |
| Left mouse button, dragged  | Drags the diamond                             |
| Space                       | Fires the pellet toward the cursor            |
| Right mouse button, dragged | Pans the field                                |
| Mouse wheel                 | Zooms about the cursor                        |
| Closing the window          | Quits                                         |

[link-geometry]: https://github.com/gravitton/geometry
