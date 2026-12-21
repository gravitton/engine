# Actions

A box on a floor, run left and right and jumped, under a menu that Escape opens over the play.

New since [camera](../14-camera), and every step before it, which ask `context.Input` for a key or
a button by name: a game names what the player does as actions of its own, `input.Action`
constants numbered from one, and binds keys and mouse buttons to them in `input.Bindings`. A scene
gives its bindings through `Bindings` and reads the actions of the tick in `context.Actions`,
held, pressed and released as keys are, whichever source made them:

- Running is bound to the arrows, to A and D and to the mouse buttons at once; `Sign` turns the two
  actions into minus one, zero or one, so both held stand still.
- A jump pressed a few ticks before the box lands still jumps as it lands: `PressedWithin` keeps a
  press for the ticks given.
- The menu is a scene of its own, pushed over the play with `KeepBelowTicking` so the play goes on
  beneath it. The bindings of every scene that ticks are read, the top one's first, and each hides
  the keys it binds from the scenes below: in the menu, Escape closes the menu rather than opening
  another and Space starts again rather than jumping, while the arrows still run the box. An Escape
  held as the menu opens is held there but not pressed, so the menu stays until it is pressed again.

![Actions](https://gravitton.github.io/engine/tutorial/15-actions/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/15-actions/), or run it:

```shell
go -C examples run ./tutorial/15-actions
```

## Input

| Input                                    | Action                                |
|------------------------------------------|---------------------------------------|
| Left and right arrows, A and D           | Run left and right                    |
| Left and right mouse buttons             | Run left and right                    |
| Space, W or the up arrow                 | Jump                                  |
| Escape                                   | Opens the menu, and closes it         |
| Space, in the menu                       | Puts the box back at the start        |
| Closing the window                       | Quits                                 |
