# Collide

A ball bouncing round the screen, off its edges and off boxes, and a box added where it is clicked.

New: the ball is a `geom.Circle` and the boxes are `geom.Box` values, and every tick the ball moves
and is asked of each box in turn whether they overlap. `geom.Collide` answers with a contact, the
unit normal pointing out of the box toward the ball and how deep the ball went in along it: straight
out of a side, and aslant off a corner, so the ball glances off it. `Separation`, the normal times
the depth, moves the ball back out, and `Reflect` mirrors its velocity across the normal, but only
while it still heads into the box, so a ball touching two boxes in one tick is not turned back
twice. The edges of the screen are four more boxes just outside it. The ball is drawn as any picture
is, from an embedded PNG of a white disc on a transparent square, which the tint colors: only the
circle it collides as knows it is round.

![Collide](https://gravitton.github.io/engine/tutorial/11-collide/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/11-collide/), or run it:

```shell
go -C examples run ./tutorial/11-collide
```

## Input

| Input              | Action                         |
|--------------------|--------------------------------|
| Left mouse button  | Puts a box where the cursor is |
| Closing the window | Quits                          |
