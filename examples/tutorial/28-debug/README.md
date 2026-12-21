# Debug

A box of balls falling and bouncing, with the debug tools of the engine over it: a console that
spawns balls, sets the gravity and clears the box, an overlay of the frames and of the balls, a loop
of the last seconds, bug reports, and with `-dev` a rebuild of the game whenever its source changes,
going on where it stood.

New: `debug`, tools a game pushes as scenes over its play, each keeping it ticking and drawn
beneath, each on the key it takes by default. The `debug.Console` is a line typed into over the
game, shown by the backquote, which a Czech Mac keyboard puts beside the left Shift, taking the
keyboard while shown; the play registers its commands, `spawn`, `gravity` and `clear`, which run in
the tick the line is entered in, given its context, so `spawn` draws its balls from the random
source at once and a replay runs them again, and the console snapshots its line, a `ui.TextField`,
and its interface, so a tick run again from the history types and runs it again. The
`debug.Overlay`, on F3, is a watcher of the frames too: it shows the mean and the 99th percentile of
their time and the ticks, draws and vertices of the last, where the game stands in its history,
which the loop runs round, and calls the play as its `Inspector`, which strokes the box and the
velocity of every ball and reports how many there are and the gravity. The `debug.Loop`, on F5,
plays the five seconds of the history round and round, the play going on live once it stops; it sits
above the console, so its key reaches it, and while it loops the console shows as it stood in the
history. The `debug.Reporter`, on F8, writes the replay of the run so far and a picture of the
screen into `bugs` of the working directory, `examples/bugs` when run as below, the replay playing
the bug again, and says where along the top of the screen.

With `-dev` the game checks its history, `Config.CheckHistory`, every tick run again from its
checkpoint against the hash it left live, and a `debug.Rebuild` watches its source: once a file
changes it builds the game again off the loop, and on success writes the replay of the run and
starts the new build in place of this one through `debug.Restart`, which replaces the process, or
on Windows starts the build and ends. The new build reads the replay through `debug.Resume`, plays it
fast forward, unseen, under the new code, a tick that diverges logged and the input played on, and
goes on live from where the old one stood, a loop looping on; a build that fails is shown on the
console, and the game goes on.

In a browser the game has no disk and no process to replace: a bug report says on the screen that
it could not be written, and there is no `-dev`, since a page passes the game no flags.

![Debug](https://gravitton.github.io/engine/tutorial/28-debug/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/28-debug/), or run it:

```shell
go -C examples run ./tutorial/28-debug
```

## Input

| Input              | Action                                                    |
|--------------------|-----------------------------------------------------------|
| Backquote          | Shows and hides the console                               |
| Typing and Enter   | Runs a command: `spawn 5`, `gravity 0.5`, `clear`, `help` |
| F3                 | Shows and hides the overlay                               |
| F5                 | Starts and stops the loop of the last seconds             |
| F8                 | Writes a bug report into `bugs`                           |
| Closing the window | Quits                                                     |
