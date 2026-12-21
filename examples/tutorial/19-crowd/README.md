# Crowd

A field of circles drifting from one seed and kept apart where they meet, a burst of more added at
the center, and the broad phase that finds the pairs to test shown over them.

New: many bodies that collide with each other. Testing every circle against every other costs the
square of their number, so the test is split in two. The broad phase is a `spatial.Hash`, a grid of
cells about the size of a circle: every tick the scene clears it, sets the box of every circle into
it and asks `AppendPairs` for the pairs whose boxes touch, into a slice it reuses. Only those few go
to the narrow phase, `Circle.CollideCircle`, whose contact gives the normal and the depth of an
overlap: each circle is pushed out by half the depth, and the two bounce off each other along the
normal where they are moving closer. The hash gives the same pairs in the same order for the same
circles, so the crowd is deterministic and its replay test holds; it is filled anew every tick so
that order follows the circles alone. A burst on Space puts circles on top of each other, and they
spread out within a few ticks. The count at the top says how few of all the possible pairs the hash
gives, and how many of them touch; H shows the cells, the pairs as white lines and the contacts as
orange ones. Once grown, a tick allocates nothing.

![Crowd](https://gravitton.github.io/engine/tutorial/19-crowd/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/19-crowd/), or run it:

```shell
go -C examples run ./tutorial/19-crowd
```

## Input

| Input              | Action                                               |
|--------------------|------------------------------------------------------|
| Space              | Adds a burst of circles at the center                |
| H                  | Shows or hides the cells, the pairs and the contacts |
| Closing the window | Quits                                                |
