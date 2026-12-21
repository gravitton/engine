# Random

A field of boxes scattered at random places, sizes and colors, and another scattered by a click.

New: the randomness of a game is the `Random` of the context, a `random.Rand` the engine holds and
seeds once, from the `Seed` of the config. A tick draws from it, never from `math/rand`, whose
source no seed sets, so one seed scatters the same fields in the same order on every run, and
another seed other fields: a run is the seed and the input it was given. The first field is
scattered as the scene enters, an `Enter` the engine calls at the start of the first tick, the first
the source reaches.

![Random](https://gravitton.github.io/engine/tutorial/06-random/screenshot.png)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/06-random/), or run it:

```shell
go -C examples run ./tutorial/06-random
```

## Input

| Input              | Action                 |
|--------------------|------------------------|
| Left mouse button  | Scatters another field |
| Closing the window | Quits                  |
