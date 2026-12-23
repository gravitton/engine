# Scenes

A title fading into the play of a box crossing the screen, a pause over the play, and a minimap in
its corner.

New: a game is a stack of scenes, where [snake](../08-snake) waits, plays and stands frozen in one
scene by state of its own. A tick changes the stack through `context.Scenes`; the change lands after
the tick. `Push` puts a scene on top, `Pop` takes it off again, and `Replace` swaps the top for
another. What a pushed scene keeps of the one below is in its flags:

- The title fades into the play through a `scene.Fade`, a transition that is a scene itself,
  pushed with `KeepBelowDrawn`: it covers the title in black over its ticks, puts the play in the
  title's place with `ReplaceBelow`, which swaps the scene beneath the top, uncovers the play over
  as many and pops itself. Neither scene ticks while the screen fades.
- The pause is pushed with `KeepBelowDrawn`: the play stays drawn beneath it, but only the top
  scene ticks, so the play stands still until the pause is popped.
- The minimap is pushed with `KeepBelowTicking` too: the play goes on ticking beneath it, before
  it, and the minimap draws the play's box again in its corner, through the matrix that shrinks the
  screen into it. It pops itself once Tab is no longer held.

![Scenes](https://gravitton.github.io/engine/tutorial/10-scenes/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/10-scenes/), or run it:

```shell
go -C examples run ./tutorial/10-scenes
```

## Input

| Input              | Action                                     |
|--------------------|--------------------------------------------|
| Enter              | Fades from the title into the play         |
| Escape             | Pauses the play, and resumes it            |
| Tab, held          | Shows the minimap while the play goes on   |
| Closing the window | Quits                                      |
