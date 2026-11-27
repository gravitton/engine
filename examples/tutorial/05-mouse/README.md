# Mouse

A box under the cursor that leaves copies of itself where it is clicked and grows with the wheel.

New since [keyboard](../04-keyboard): a tick reads the mouse in `context.Input.Mouse`: the cursor in
the points of the screen, the buttons held and pressed as the keys are, and how far the wheel
scrolled since the tick before. The box is kept as a `geom.Box`, and drawn by the matrix of the
box, which maps a sprite of one point onto all of it: the way every later step fills a box it
holds, where a sprite of its own size under a translation draws what is held as a point.

![Mouse](screenshot.png)

## Run

```shell
go -C examples run ./tutorial/05-mouse
```

## Input

| Input              | Action                                              |
|--------------------|-----------------------------------------------------|
| Moving the mouse   | The box follows the cursor                          |
| Left mouse button  | Leaves a copy of the box where it is                |
| Mouse wheel        | Grows or shrinks the box, between 10 and 200 points |
| Closing the window | Quits                                               |
