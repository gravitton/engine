# Mouse

A box under the cursor that leaves copies of itself where it is clicked and grows with the wheel.

New since [keyboard](../04-keyboard): a tick reads the mouse in `context.Input.Mouse`: the cursor in
the pixels of the screen, the buttons held and pressed as the keys are, and how far the wheel
scrolled since the tick before.

## Run

```shell
go -C examples run ./tutorial/05-mouse
```

## Input

| Input              | Action                                              |
|--------------------|-----------------------------------------------------|
| Moving the mouse   | The box follows the cursor                          |
| Left mouse button  | Leaves a copy of the box where it is                |
| Mouse wheel        | Grows or shrinks the box, between 10 and 200 pixels |
| Closing the window | Quits                                               |
