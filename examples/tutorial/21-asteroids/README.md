# Asteroids

A ship among rocks drifting in a world larger than the screen, shooting them apart into smaller ones
and collecting the crystals they leave, wave after wave, three lives to do it in, with a title
before it, the best score kept between runs, and a map of the whole world over it.

A game step of the tutorial: no idea of its own but one, the steps before it at work in one game,
and the ball of [breakout](../13-breakout), the game before it, swept no more: no body moves
farther in a tick than a shot and the smallest rock span together, so none passes another.

| Step                       | In the game                                                                    |
|----------------------------|--------------------------------------------------------------------------------|
| [hello](../01-hello)       | A game, its setup and its scenes, the window cleared every frame               |
| [sprite](../02-sprite)     | Every star a solid sprite, a layer of them one draw                            |
| [keyboard](../04-keyboard) | The view turned with the ship on a key pressed                                 |
| [mouse](../05-mouse)       | The wheel zooming about the cursor, a shot on a click                          |
| [random](../06-random)     | The rocks scattered, shaped, turned and split, and the crystals left, one seed |
| [text](../07-text)         | The title scaled up in the basic font, the score and the help in it            |
| [motion](../09-motion)     | Every body moved in ticks and drawn between them, across an edge too           |
| [scenes](../10-scenes)     | A fade between the title and the play, the map over the play going on beneath  |
| [collide](../11-collide)   | Rocks pushed out of each other along the normal and depth of their contact     |
| [sound](../12-sound)       | Shots, breaks, hits and crystals panned and faded, the thrust a looped rumble  |
| [camera](../14-camera)     | A camera following the ship, zoomed about the cursor and turned with it        |
| [actions](../15-actions)   | Turning, thrust, fire, the map and the view bound to keys and a button         |
| [replay](../16-replay)     | `-record` and `-replay`, the simulation marked and vetted                      |
| [shapes](../18-shapes)     | The ship, its flame, the rocks, the shots and the crystals filled and stroked  |
| [crowd](../19-crowd)       | A broad phase giving the pairs to test, filled anew every tick                 |
| [saves](../20-saves)       | The best score kept between runs, shown on the title                           |

[picture](../03-picture), [snake](../08-snake) and [rewind](../17-rewind) have no part in it:
everything is drawn as paths or solid sprites, the world is no grid, and a game played for its
score takes no move back.

New here is a world whose opposite edges meet: what leaves it across one comes back across the
other, so it has no edge at all. It is 2400 by 1600, larger than the screen, and every body keeps
its place within it through `geom.Box.Wrap`, which moves a point by whole widths and heights of the
box into it. The same call answers the other question a wrapped world asks, where one body is seen
from another: the box of the world's size about a point holds exactly one copy of every other, the
nearest one, so `world.MoveTo(from).Wrap(to)` gives it. Two circles meet where the copy of one
nearest the other does, and a body that crossed an edge in its last tick is drawn between its ticks
toward its copy nearest where it was, so it is seen crossing the edge rather than the world.

The camera follows the copy of the ship nearest it, so it crosses an edge with the ship and never
jumps back; its center runs on past the edges, never wrapped. Every body is drawn at its copy
nearest the camera, and at those across an edge where the view sees past it. The view never shows
more than the world: the wheel stops zooming out where the diagonal of the screen spans its
shorter side.

Behind the world, three layers of stars show the ship moving: each layer moves with the camera by a
share of its movement and zoom, the deepest the least, so the nearer stars slide past faster than
the farther ones. A layer is one tile of stars repeated without end, so it needs no wrapping, drawn
through a camera of its own that follows the camera's center, so it never jumps either. The stars
come from a seed of their own and are only drawn, so they leave the simulation and its replay as
they are.

The best score is a save of its own, read as the game starts and kept when a game ends beating
it, where `Config.Saves` places it. It is no scene's state: a replay rebuilds the game from its
seed and input alone, and a best score read from a save would make it depend on the save, so it
only shows on the title.

The broad phase wraps too: a `spatial.WrappedHash` over the world pairs a rock past the right edge
with a shot at the left one, each pair once. The map Tab holds is the world centered on the ship,
every body at its copy nearest the ship, and the view of the camera outlined.

A replay plays back on any machine. The ship turns by a rotation whose cosine and sine are exact
fractions, so no sine or cosine, whose last bit may differ between architectures, steers the
simulation. The test plays back `testdata/flight.replay` through `enginetest.CheckReplayFile`, so a
flight recorded on one machine is checked on another; after a change to the simulation,
`go -C examples test ./tutorial/21-asteroids -run TestReplay -record` records it again. Its
`-record` is a switch of the test; the game's own takes the file a run is written to.

![Asteroids](https://gravitton.github.io/engine/tutorial/21-asteroids/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/21-asteroids/), or run it:

```shell
go -C examples run ./tutorial/21-asteroids
```

```shell
go -C examples run ./tutorial/21-asteroids -record flight.replay
```

```shell
go -C examples run ./tutorial/21-asteroids -replay flight.replay
```

## Input

| Input                      | Action                                       |
|----------------------------|----------------------------------------------|
| Space, Enter or left click | Starts a game on the title                   |
| Arrow left and right, A, D | Turns the ship                               |
| Arrow up or W              | Thrusts the ship                             |
| Space or left click        | Fires, again while held                      |
| Mouse wheel                | Zooms about the cursor                       |
| C                          | Turns the view with the ship, and back       |
| Tab                        | Shows the map of the world while held        |
| Escape                     | Leaves the game for the title, quits from it |
| Closing the window         | Quits                                        |
