# Replay

A field of boxes drifting from one seed, and a box steered among them that knocks each it touches
away. A run is written to a file when the window closes, and played back from one.

New since [actions](../15-actions): a run is its seed and its input, so it is recorded as them and
played back. The randomness is the `context.Random` of the engine, seeded by the `Seed` of the
config, from which the first tick scatters the drifters and every knock draws its speed. With
`Config.Record` set, the engine records the input and the screen of every tick, and with
`Config.Replay` it plays a recording back from its seed, each tick given the input it was recorded
with whatever the keys held, and ends the game after the last.

`Replay.MarshalBinary` writes the recording to bytes the same on every architecture, and
`Replay.UnmarshalBinary` reads them back. A replay reproduces a run as long as every tick reads
nothing but its input, the screen and the random source; the test plays a run back with
`enginetest.CheckReplay`, which fails for a value of the scene that ends otherwise.

## Run

```shell
go -C examples run ./tutorial/16-replay -record run.replay
```

```shell
go -C examples run ./tutorial/16-replay -replay run.replay
```

## Input

| Input              | Action        |
|--------------------|---------------|
| Arrows or WASD     | Steer the box |
| Closing the window | Quits         |
