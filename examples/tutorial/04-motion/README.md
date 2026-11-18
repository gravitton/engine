# Motion

A box crossing the screen, wrapping round once it has left it on the right.

New since [picture](../03-picture): the scene keeps state and changes it in `Tick`, which runs sixty
times a second whatever the display. `Draw` runs once a display frame and is given alpha, how far
the frame is past the last tick, so the box is drawn between where its last two ticks left it: it
moves at the same speed and smoothly on a screen of any rate. The distance it has gone is an
`engine.Interpolated`, set once a tick and drawn by `At`, between the last two ticks by `geom.Lerp`.

## Run

```shell
go -C examples run ./tutorial/04-motion
```

## Input

| Input              | Action |
|--------------------|--------|
| Closing the window | Quits  |
