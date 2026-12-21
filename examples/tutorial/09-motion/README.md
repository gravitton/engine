# Motion

A box crossing the screen, wrapping round once it has left it on the right.

New since [snake](../08-snake), which jumps a whole cell every few ticks and draws itself where
it is: a tick changes the state sixty times a second, but a screen may show more frames than that,
and something that moves every tick and is drawn where the last tick left it is drawn in the same
place over several frames, so it stutters. `Draw` runs once a display frame and is given alpha,
how far the frame is past the last tick, so the box is drawn between where its last two ticks left
it: it moves at the same speed and smoothly on a screen of any rate. The distance it has gone is an
`engine.Interpolated`, set once a tick and drawn by `At`, between the last two ticks by
`geom.Lerp`.

![Motion](https://gravitton.github.io/engine/tutorial/09-motion/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/09-motion/), or run it:

```shell
go -C examples run ./tutorial/09-motion
```

## Input

| Input              | Action |
|--------------------|--------|
| Closing the window | Quits  |
