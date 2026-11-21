# Scenes

A title, the play of a box crossing the screen, a pause over the play, and a minimap in its corner.

New since [motion](../09-motion): a game is a stack of scenes, where [snake](../08-snake) waits,
plays and stands frozen in one scene by state of its own. A tick changes the stack through
`context.Scenes`; the change lands after the tick. `Replace` swaps the title for the play, `Push`
puts a scene on top, and `Pop` takes it off again. What a pushed scene keeps of the one below is in
its flags:

- The pause is pushed with `KeepBelowDrawn`: the play stays drawn beneath it, but only the top
  scene ticks, so the play stands still until the pause is popped.
- The minimap is pushed with `KeepBelowTicking` too: the play goes on ticking beneath it, before
  it, and the minimap draws the play's box again in its corner, through the matrix that shrinks the
  screen into it. It pops itself once Tab is no longer held.

## Run

```shell
go -C examples run ./tutorial/10-scenes
```

## Input

| Input              | Action                                     |
|--------------------|--------------------------------------------|
| Enter              | Starts the play from the title             |
| Escape             | Pauses the play, and resumes it            |
| Tab, held          | Shows the minimap while the play goes on   |
| Closing the window | Quits                                      |
