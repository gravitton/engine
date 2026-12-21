# ECS

Fireworks: rockets rising from the bottom of the night, one every half second and a volley on
Space, each bursting into a ring of sparks of one hue where its fuse burns down, the sparks falling,
shrinking and gone once burned out.

New: entities, their components and the systems that change them. Rockets and sparks are entities of
an `ecs.World` the scene holds, each made of components, plain structs: a `body` where it is, a
`motion` how fast it flies, a `fuse` that makes it a rocket, a `spark` that makes it a spark, and
`heavy`, a tag of no data that gravity pulls. A mapper makes an entity of its components in one
move: `NewMapper3[body, motion, fuse]` the rockets and `NewMapper4[body, motion, spark, heavy]` the
sparks. The tick runs the systems, functions that range queries: `fall` pulls every entity tagged
`heavy`, a table of motions at a time through `Tables`, and `move`, `burn` and `fade` go row by row
through `All`. A rocket whose fuse burns out ends in `burn`, while the rockets are ranged, and its
sparks are made there too: the world queues what a range asks and makes it, in order, when the
range ends, so no row goes stale under the loop. The scene snapshots its world as it would any
value, so its replay and rewind tests hold, and once grown its systems allocate nothing.

![ECS](https://gravitton.github.io/engine/tutorial/26-ecs/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/26-ecs/), or run it:

```shell
go -C examples run ./tutorial/26-ecs
```

## Input

| Input              | Action                       |
|--------------------|------------------------------|
| Space              | Launches a volley of rockets |
| Closing the window | Quits                        |
