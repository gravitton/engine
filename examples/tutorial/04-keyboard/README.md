# Keyboard

A box steered by the arrow keys, its color switched by Space, on a screen lit while any key is held.

New since [picture](../03-picture): the scene keeps state, here where the box is, and changes it in
`Tick`, which runs sixty times a second whatever the display; `Draw` draws it where the last tick
left it. A tick reads the keys in `context.Input.Keys`. `Held` are the keys down at the tick, which
steer the box for as long as they are held, made one way by `geom.DirectionFromAxes`, opposite keys
cancelling; `Pressed` are those that went down since the tick before, so Space switches the color
once however long it is held. Both are sets, and `IsEmpty` tells whether any key at all is in one.

![Keyboard](screenshot.png)

## Run

```shell
go -C examples run ./tutorial/04-keyboard
```

## Input

| Input              | Action                                           |
|--------------------|--------------------------------------------------|
| Arrow keys, held   | Steer the box, four pixels a tick, diagonals too |
| Space              | Switches the color of the box                    |
| Any key, held      | Lights the screen                                |
| Closing the window | Quits                                            |
