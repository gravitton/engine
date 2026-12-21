# Snake

A snake steered round a board of cells, growing by every apple it eats, until it runs into a wall
or into itself, and then another game on Space.

A game step of the tutorial: no idea of its own but one, the steps before it at work in one game.
It has no use for the mouse, so it reads none.

| Step                       | In the game                                                                     |
|----------------------------|---------------------------------------------------------------------------------|
| [hello](../01-hello)       | A game, its setup and its one scene, the window cleared every frame             |
| [sprite](../02-sprite)     | The board and frame tinted solid sprites, scaled to the window by one matrix    |
| [picture](../03-picture)   | The snake's body and head and the apple, pixels of one picture drawn doubled    |
| [keyboard](../04-keyboard) | A cell every few ticks, the turns on the arrows pressed, Space and Escape       |
| [random](../06-random)     | The apple on a free cell drawn from one seed                                    |
| [text](../07-text)         | The title in an embedded TrueType font, the score in the basic one              |

New here is a board of cells. It is a `grid.Grid` of what lies on each cell, nothing, the snake or
an apple, 12 by 7 cells of 20 points, small enough that a wall or the tail is never far, and the
snake is the list of its cells, head first. Every few ticks the snake steps: the grid is asked of
the cell ahead, and outside the grid, or under the snake, the snake crashes; with an apple on it the
snake grows, and anywhere else the tail leaves its cell, which is why the head may take the cell the
tail is leaving. An apple lands on a cell `Grid.Select` finds free, and a board with none left is
won. An arrow sets the turn of the next step and one that would turn the snake back on itself is
ignored, so two arrows pressed within a step cannot double it back.

The snake jumps a whole cell at a time and is drawn where it is, white on a black board in a white
frame: the ticks count to its next step, and nothing is drawn between them, which the
[motion](../09-motion) step after this game does. Waiting for the first arrow, playing and frozen
after a crash are the state of one scene, the title and the end drawn over the board; the
[scenes](../10-scenes) step gives them scenes of their own.

The font is Go Regular by Bigelow & Holmes, under the license in
[assets/go-regular-license.txt](assets/go-regular-license.txt).

![Snake](https://gravitton.github.io/engine/tutorial/08-snake/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/08-snake/), or run it:

```shell
go -C examples run ./tutorial/08-snake
```

## Input

| Input                 | Action                                |
|-----------------------|---------------------------------------|
| Arrows                | Turn the snake, the first starting it |
| Space                 | Starts another game once it is over   |
| Escape                | Quits                                 |
| Closing the window    | Quits                                 |
