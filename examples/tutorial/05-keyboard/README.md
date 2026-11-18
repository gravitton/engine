# Keyboard

A box steered by the arrow keys, its colour switched by Space.

New since [motion](../04-motion): a tick reads the keys in `context.Input.Keys`. `Held` are the keys
down at the tick, which steer the box for as long as they are held, made one way by
`geom.DirectionFromAxes`, opposite keys cancelling; `Pressed` are those that went down since the
tick before, so Space switches the colour once however long it is held.

## Run

```shell
go -C examples run ./tutorial/05-keyboard
```

## Input

| Input              | Action                                           |
|--------------------|--------------------------------------------------|
| Arrow keys, held   | Steer the box, four pixels a tick, diagonals too |
| Space              | Switches the colour of the box                   |
| Closing the window | Quits                                            |