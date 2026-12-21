# Animation

A little walker on a floor: standing and breathing, walking while an arrow is held, turned the way
it walks, and waving once on Space before it walks or stands again.

New: an `animation.Strip` is the frames of an animation, sprites of regions of one sheet shown one after
another, each for a number of ticks of its own, looping or stopping on the last. The setup adds each strip to
`animation.Animations`, the table of the game, which names it by an `animation.Animation`. The scene keeps an
`animation.Player`, where the walker is in its animation, counted in ticks: it ticks the player every
tick and asks it to `Play` the animation of what the walker does, which starts it over only when it
changes, and `IsDone` tells it the wave has ended. `Sprite` is the sprite to draw.

![Animation](https://gravitton.github.io/engine/tutorial/24-animation/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/24-animation/), or run it:

```shell
go -C examples run ./tutorial/24-animation
```

## Input

| Input              | Action                     |
|--------------------|----------------------------|
| Left and right     | Walks that way             |
| Space              | Waves once, standing still |
| Closing the window | Quits                      |
