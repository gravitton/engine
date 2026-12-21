# UI

The menu of a game: its name and the buttons to play, to step the difficulty and to quit, driven by
the mouse, the keys or a gamepad alike.

New: an interface of `ui`. The menu is a scene that keeps its widgets, plain structs, as fields,
and builds its tree of pointers to them once: an `Anchor` centering a `Panel` around a `Column` of a
label and three buttons. A `ui.Root` holds the top widget and the theme, a `ui.FlatTheme` derived in
the setup from a font, a few colors, a border and a radius, its boxes drawn once into textures of
their own; the name of the game takes a `LabelStyle` of its own beside it. In the tick, `Root.Tick`
lays the tree out, hands the mouse to the widget under it, and the keys and the directional pad of
a gamepad to the widget with the focus, Tab and the arrows moving it; in the draw, `Root.Draw`
records the tree as it was laid out.

The menu gives its play button the focus as it enters and as it resumes, so Enter or the south
button of a gamepad plays straight away. A button's `OnClick` changes what the menu keeps, as the
difficulty written on its own button, or pushes the play, which leaves by its own bindings, Escape
and the east button of a gamepad, which the root leaves alone.

The font is Go Regular by Bigelow & Holmes, under the license in
[assets/go-regular-license.txt](assets/go-regular-license.txt).

![UI](https://gravitton.github.io/engine/tutorial/27-ui/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/27-ui/), or run it:

```shell
go -C examples run ./tutorial/27-ui
```

## Input

| Input                        | Action                                        |
|------------------------------|-----------------------------------------------|
| Left mouse button            | Presses the button under it                   |
| Tab, Shift and Tab           | Moves the focus to the next button, or back   |
| Arrow keys                   | Moves the focus that way                      |
| Directional pad of a gamepad | Moves the focus that way                      |
| Enter or Space               | Presses the button with the focus             |
| South button of a gamepad    | Presses the button with the focus             |
| Escape or east button        | Returns from the play to the menu             |
| Quit, or closing the window  | Quits                                         |
