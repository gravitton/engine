# Replay

A field of boxes drifting from one seed, and a box steered among them that knocks each it touches
away. Run on a desktop, it writes a run to a file when the window closes, and plays one back.

New: a run is its seed and its input, so it is recorded as them and played back. The randomness is
the `context.Random` of the engine, seeded by the `Seed` of the config, from which the scene
scatters the drifters as it enters and every knock draws its speed. With `Config.RecordTo` set, the
engine records the input and the screen of every tick, and with `Config.PlayFrom` it plays a
recording back from its seed, each tick given the input it was recorded with whatever the keys held,
and ends the game after the last.

The scene is a `Snapshotter`: `Snapshot` passes its state to the visitor it is given value by value,
the player and the array of drifters, plain data with no pointer, slice or string in it. The engine
hashes it after every tick with its own state, the random source among it, and a tick played back
that leaves another state than it left when recorded ends the game with `engine.ErrDiverged`.
`Replay.WriteFile` writes the recording to a file the same on every architecture, and
`Replay.ReadFile` reads it back. The test plays a run back with `enginetest.CheckReplay`, which also
fails for a value of the scene that ends otherwise without any hash catching it. A part of a game
replays itself the same way, from its own input and `engine.Hash(part.Snapshot)` each tick.

A replay holds only while every tick follows rules no compiler checks: no range over a map, no
wall clock, no random source but the context's, no transcendental of `math`, no goroutine, and
every product rounded before it is added. The functions the ticks run say they are simulation with
`//engine:simulation` in their doc comments, and the examples vet them with the `enginevet` tool of
their module, which `Draw` beside them never meets.

![Replay](https://gravitton.github.io/engine/tutorial/16-replay/screenshot.png)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/16-replay/), or run it:

```shell
go -C examples run ./tutorial/16-replay -record run.replay
```

```shell
go -C examples run ./tutorial/16-replay -replay run.replay
```

```shell
go -C examples tool enginevet ./...
```

## Input

| Input              | Action        |
|--------------------|---------------|
| Arrows or WASD     | Steer the box |
| Closing the window | Quits         |
