# Rewind

A row of dominoes set on a floor and toppled to ring a bell at its end, run backwards and forwards
through its last ten seconds, and moments of it kept in slots to return to. A click on the floor
sets a domino there and a click on a domino topples it; each that falls topples the next in its
reach, and a row that falls short of the bell is taken back and set again.

The clock in the corner counts the time played, and the bar along the bottom is the history: it
fills over the first ten seconds, its bright part ends at the moment the row stands at, and its
dim part past the marker is what lies ahead of it. The game has two ways back in time:

- **The history**, the last ten seconds, kept by the engine a tick at a time. R or F stops the
  row in it: with R held the fall runs backwards to the oldest tick kept, the clock counting down
  and the marker moving left, with F held it runs forward again through the dim part, and with
  neither held it stands still, tinted. A click goes on live from the moment it stands at, and
  drops the ticks that were ahead of it.
- **Three slots**, kept by the game for as long as it runs. 1, 2 or 3 keeps the moment in that
  slot, its marker in the corner lit, and Shift with the number returns to it, however long ago.

New: `Config.Rewind` keeps the history, the input of each tick and a capture every so many, and
`context.Timeline` moves along it. While the row stands in its history, the scene asks for
`Timeline.Step` in every tick, by the axis of R and F: a tick back, a tick forward, or none. A tick
that asks for a step changes nothing of its own: the engine restores the capture at or before the
tick the cursor moved to, runs the ticks after it again on the input they had, draws the dominoes
there with nothing interpolated, and keeps the ticks ahead until a tick asks for no step. Whether
the row rewinds is the scene's own, kept outside its snapshot so a restore leaves it standing in
the history; a tick run again, which `Timeline.IsRerun` reports, was live when it first ran, so it
leaves that mode alone and plays as it did. The bar reads `Timeline.Cap`,
the ticks the history may keep, `Timeline.Len`, the ticks kept, and `Timeline.Cursor`, the one the
row stands at, and the clock the ticks the scene played, a value of its snapshot, over
`engine.TickRate`.

The slots are `engine.Capture` values the scene keeps: a number asks `Timeline.Capture` to fill one
with the state the tick leaves, and Shift with it asks `Timeline.Restore` to put it back. Each is an
action of its own: `Bindings.BindModifiedKeys` binds the number with Shift, which wins over the
number alone while Shift is held, so a return never keeps a moment too. A capture holds the scenes
on the stack and what the scene's `Snapshot` passes its stream, so the dominoes and the bell come
back, and the slots, which it does not pass, stay as they are. The actions follow the keys held now,
so the number held as a slot is restored is not pressed again.

The test checks the snapshot with `enginetest.CheckRewind`, which restores a capture, runs the same
steps again and names any value of the scene no snapshot holds, and a run that rewinds with
`enginetest.CheckReplay`, since a run that rewinds replays as it ran.

![Rewind](https://gravitton.github.io/engine/tutorial/17-rewind/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/17-rewind/), or run it:

```shell
go -C examples run ./tutorial/17-rewind
```

## Input

| Input              | Action                                      |
|--------------------|---------------------------------------------|
| Left click         | Set or topple a domino, going on live       |
| R held             | Run the row backwards                       |
| F held             | Run it forward again through what R rewound |
| 1, 2 or 3          | Keep the moment in that slot                |
| Shift with 1, 2, 3 | Return to the moment the slot keeps         |
| Closing the window | Quits                                       |
