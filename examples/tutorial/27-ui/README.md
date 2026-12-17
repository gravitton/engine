# UI

The menus of a game: a title of Play, Settings and Quit, a settings screen of the name of the
player, the volume, the sound and the full screen, and a popup that asks before quitting, driven by
the mouse, the keys or a gamepad alike.

New: an interface of `ui`. Each screen is a scene of its own that keeps its widgets, plain structs,
as fields, and builds its tree of pointers to them once: an `Anchor` centering a `Panel` around a
`Column` of labels, buttons, a `TextField`, a `Slider` and a `Checkbox`. A `ui.Root` holds the top
widget and the theme, which the game builds itself in `theme.go`: a `ui.Theme` with a style for each
kind of widget, and beside it the styles of its own variants, its rounded backgrounds `ui.FlatBox`es
and the icons of its buttons, shapes of `geometry` antialiased in `icons.go`, drawn once into
textures in the setup, white so a button tints its icon as its text. In the tick, `Root.Tick` lays the tree out, hands the mouse
to the widget under it, and the keys and the directional pad of a gamepad to the widget with the
focus, Tab and the arrows moving it; in the draw, `Root.Draw` records the tree as it was laid out.

The title gives its play button the focus as it enters, so Enter or the south button of a gamepad
plays straight away, and greets the player by the name the settings give once they return. A
button's `OnClick` pushes the next screen; the settings and the play leave by their own bindings,
Escape and the east button of a gamepad, which the root leaves alone. The settings change what the
game keeps of them as the widgets call them back: the volume of the audio, in decibels, and its
silence with the sound off, which disables the slider, and the window filling the display through
the `Window` of the services; on a driver whose `Features` say it plays no sound or fills no
display, the settings leave those out. The popup is pushed with
`engine.KeepBelowDrawn` over the title, which is a `Pauser`: `Root.Leave` lets go of the pointer and
the focus as the popup goes above it, and a `Panel` over the whole screen in the theme's `dim`
variant dims it and takes the clicks beside the popup.

The font is Go Regular by Bigelow & Holmes, under the license in
[assets/go-regular-license.txt](assets/go-regular-license.txt).

![UI](screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/27-ui/), or run it:

```shell
go -C examples run ./tutorial/27-ui
```

## Input

| Input                        | Action                                                  |
|------------------------------|---------------------------------------------------------|
| Left mouse button            | Presses the widget under it                             |
| Tab, Shift and Tab           | Moves the focus to the next widget, or back             |
| Arrow keys                   | Moves the focus that way, or steps the slider it is on  |
| Directional pad of a gamepad | Moves the focus that way, or steps the slider it is on  |
| Enter or Space               | Presses the button or the checkbox with the focus       |
| South button of a gamepad    | Presses the button or the checkbox with the focus       |
| Typing                       | Writes into the name with the focus                     |
| Escape or east button        | Returns from the settings or the play to the title      |
| Closing the window           | Quits                                                   |
