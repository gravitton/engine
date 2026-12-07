# Rewind

The drifting field of [replay](../16-replay), run backwards and forwards through its last ten
seconds, and moments of it kept in slots to return to.

The clock in the corner counts the time played, and the bar along the bottom is the history: it
fills over the first ten seconds, its bright part ends at the moment the field stands at, and its
dim part past the marker is what lies ahead of it. The game has two ways back in time:

- **The history**, the last ten seconds, kept by the engine a tick at a time. R or F stops the
  field in it: with R held it runs backwards to the oldest tick kept, the clock counting down and
  the marker moving left, with F held it runs forward again through the dim part, and with neither
  held it stands still, tinted. Steering goes on live from the moment it stands at, and drops the
  ticks that were ahead of it.
- **Three slots**, kept by the game for as long as it runs. 1, 2 or 3 keeps the moment in that
  slot, its marker in the corner lit, and Shift with the number returns to it, however long ago.

New: `Config.Rewind` keeps the history, a capture of each tick, and `context.Timeline` moves along
it. While the field stands in its history, the scene asks for `Timeline.Step` in every tick, by the
axis of R and F: a tick back, a tick forward, or none. A tick that asks for a step changes nothing
of its own: the engine restores the tick the cursor moved to, draws the boxes there with nothing
interpolated, and keeps the ticks ahead until a tick asks for no step. The bar reads `Timeline.Cap`,
the ticks the history may keep, `Timeline.Len`, the ticks kept, and `Timeline.Cursor`, the one the
field stands at, and the clock the ticks the scene played, a value of its snapshot, over
`engine.TickRate`.

The slots are `engine.Capture` values the scene keeps: a number asks `Timeline.Capture` to fill one
with the state the tick leaves, and Shift with it asks `Timeline.Restore` to put it back. Each is an
action of its own: `Bindings.BindModifiedKeys` binds the number with Shift, which wins over the
number alone while Shift is held, so a return never keeps a moment too. A capture holds the scenes
on the stack and what the scene's `Snapshot` passes its stream, so the player and the drifters come
back, and the slots, which it does not pass, stay as they are. The actions follow the keys held now,
so the number held as a slot is restored is not pressed again.

The test checks the snapshot with `enginetest.CheckRewind`, which restores a capture, runs the same
steps again and names any value of the scene no snapshot holds, and a run that rewinds with
`enginetest.CheckReplay`, since a run that rewinds replays as it ran.

![Rewind](screenshot.png)

## Run

```shell
go -C examples run ./tutorial/17-rewind
```

## Input

| Input              | Action                                      |
|--------------------|---------------------------------------------|
| Arrows or WASD     | Steer the box, going on live from a rewind  |
| R held             | Run the field backwards                     |
| F held             | Run it forward again through what R rewound |
| 1, 2 or 3          | Keep the moment in that slot                |
| Shift with 1, 2, 3 | Return to the moment the slot keeps         |
| Closing the window | Quits                                       |
