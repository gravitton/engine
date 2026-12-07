# Saves

A board of boxes placed by a left click and deleted by a right one, kept between runs in a save
file, and read back from a save an older build wrote.

New: the state outlives the run. S writes the boxes through a `save.Encoder`, field by field under
the version of the save, their count and then each box, its center and its color, and asks the
`Saves` of its context to write it: a tick only asks, since it may run again, and the engine
writes the file after the tick, off the loop, moving the save over the file once it is on the disk,
in the user's configuration directory, so the file holds the old save or the new one whole. The game reads them through a `save.Decoder` as it
starts, and again on L, in the same order, checking `Err` once, after the last field. The save is of
the second version: the first kept no color, so a save of it is read without one and its boxes take
the first color, while a version the game does not know is refused, as is a file cut short, changed
or holding a box the board cannot, and the board stays as it was. A save is not a capture of the
rewind: a capture holds memory as one build lays it out, while a save names its fields, so a build
that changes its state still reads it.

![Saves](screenshot.png)

## Run

```shell
go -C examples run ./tutorial/20-saves
```

A save of the first version is kept in `testdata`. Copy it, so a save writes over the copy:

```shell
cp examples/tutorial/20-saves/testdata/v1.save /tmp/boxes.save
```

and start the game on the copy:

```shell
go -C examples run ./tutorial/20-saves -file /tmp/boxes.save
```

## Input

| Input              | Action                                     |
|--------------------|--------------------------------------------|
| Left mouse button  | Places a box, in the next color            |
| Right mouse button | Deletes the box under the cursor           |
| S                  | Saves the boxes                            |
| L                  | Loads the boxes saved                      |
| Closing the window | Quits                                      |
