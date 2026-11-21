# Random

A field of boxes scattered at random places, sizes and colors, and another scattered by a click.

New since [mouse](../05-mouse): the randomness of a game is a `rand.PCG` of `math/rand/v2` the
scene holds as state and seeds once, from a seed it is given. A tick draws from it through a
`rand.Rand` made over the source, never through the package's own functions, whose source no seed
sets. So one seed scatters the same fields in the same order on every run, and another seed other
fields: a run is the seed and the input it was given. The first field is scattered in the first
tick, which knows the size of the screen where the setup does not.

## Run

```shell
go -C examples run ./tutorial/06-random
```

## Input

| Input              | Action                 |
|--------------------|------------------------|
| Left mouse button  | Scatters another field |
| Closing the window | Quits                  |
