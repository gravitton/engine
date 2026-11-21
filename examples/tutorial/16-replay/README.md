# Replay

A field of boxes drifting from one seed, and a box steered among them that knocks each it touches
away. A run is written to a file when the window closes, and played back from one.

New since [actions](../15-actions): a run is its seed and its input, so it is recorded as them and
played back. The randomness is the `context.Random` of the engine, seeded by the `Seed` of the
config, from which the first tick scatters the drifters and every knock draws its speed. With
`Config.RecordTo` set, the engine records the input and the screen of every tick, and with
`Config.PlayFrom` it plays a recording back from its seed, each tick given the input it was recorded
with whatever the keys held, and ends the game after the last.

The scene is a `Snapshotter`: `Snapshot` passes its state to a `snapshot.Stream` value by value,
the player, the array of drifters and whether they are scattered yet, plain data with no pointer,
slice or string in it. The engine hashes it after every tick with its own state, the random source
among it, and a tick played back that leaves another state than it left when recorded ends the
game with `engine.ErrDiverged`. `Replay.MarshalBinary` writes the recording to bytes the same on
every architecture, and `Replay.UnmarshalBinary` reads them back. The test plays a run back with
`enginetest.CheckReplay`, which also fails for a value of the scene that ends otherwise without
any hash catching it.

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
