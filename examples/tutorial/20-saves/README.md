# Saves

A board of boxes placed by a left click and deleted by a right one, kept between runs as a save,
and read back from a save an older build wrote.

New: the state outlives the run. S writes the boxes through a `save.Encoder`, field by field under
the version of the save, their count and then each box, its center and its color, and asks the
`Saves` of its context to keep it under its name: a tick only asks, since it may run again, and the
engine writes the save after the tick, off the loop. `Config.Saves` places it: a file in the user's
configuration directory, moved over the old one once it is on the disk, so the file holds the old
save or the new one whole, or the local storage of the page in a browser. The game reads the boxes
back as it starts, through `Saves.ReadVersion`, which says whether the save kept is none,
failed to read, unreadable, newer, older or current, and a `save.Decoder`, in the same order,
checking `Err` once, after the last field; never in a tick, which a replay runs again with whatever is kept by then. The
save is of the second version: the first kept no color, so a save of it is read without one and its
boxes take the first color, while a version the game does not know is refused, as is a save cut
short, changed or holding a box the board cannot, and the board starts empty. A save is not a
capture of the rewind: a capture holds memory as one build lays it out, while a save names its
fields, so a build that changes its state still reads it.

![Saves](https://gravitton.github.io/engine/tutorial/20-saves/screenshot.png)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/20-saves/), or run it:

```shell
go -C examples run ./tutorial/20-saves
```

A save of the first version is kept in `testdata`. Copy it into a directory of its own, so a save
writes over the copy:

```shell
mkdir -p /tmp/saves
```

```shell
cp examples/tutorial/20-saves/testdata/v1.save /tmp/saves/boxes.save
```

and start the game on that directory:

```shell
go -C examples run ./tutorial/20-saves -saves /tmp/saves
```

## Input

| Input              | Action                                     |
|--------------------|--------------------------------------------|
| Left mouse button  | Places a box, in the next color            |
| Right mouse button | Deletes the box under the cursor           |
| S                  | Saves the boxes                            |
| Closing the window | Quits                                      |
