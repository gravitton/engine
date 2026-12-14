# UI

A menu in a panel in the middle of the screen: a title, a crate stretched as a nine-slice, which a
right click takes a crate away with, a count of crates beside a small crate, a row of two buttons,
which add a crate and take them all away once a popup above the dimmed menu confirms it, and a
button that quits.

New: an interface of `ui`. The scene keeps its widgets, plain structs, as fields, and builds its
tree of pointers to them once: an `Anchor` centering a `Panel` around a `Column` of a `Label`, an
`Image`, two `Row`s and a `Button`. The column and the rows keep each child at the size it asks for
and center it across them, so the count sits level with the middle of its icon and the quit button
in the middle of the column. A `ui.Root` holds the top widget and the theme, which the game builds
itself in `theme.go`: a `ui.Theme` with a style for each kind of widget, and beside it the styles of
its own variants, its rounded backgrounds `ui.FlatBox`es drawn once into textures in the setup. Each
button is given its `OnClick`, a method of the scene. In the tick, `Root.Tick` lays the tree out
over the screen and hands the events of the mouse to the widget under it and up the widgets holding
it, so a click calls the button's `OnClick` within the tick. The big crate is an `Image` inside a
`ui.Listener`, whose `OnEvent` takes a crate away on a click of the right button. In the draw,
`Root.Draw` records the tree as it was laid out. The popup is a scene of its own, with a root of its
own, which the clear button pushes with `engine.KeepBelowDrawn`: the menu is drawn beneath it and
does not tick, so the pointer reaches the popup alone, and a `Panel` over the whole screen in the
theme's `dim` variant dims the menu and takes the clicks beside the popup. The menu is a
`Pauser`: as the popup goes above it, `Root.Leave` lets go of the pointer, so the clear button is not
drawn hovered beneath. The crate is a
`ui.NineSlice` of the picture: its three texels of each edge keep their size and the rest stretches
over the bounds of the image.

The font is Go Regular by Bigelow & Holmes, under the license in
[assets/go-regular-license.txt](assets/go-regular-license.txt).

![UI](screencast.gif)

## Run

```shell
go -C examples run ./tutorial/27-ui
```

## Input

| Input              | Action                                      |
|--------------------|---------------------------------------------|
| Left mouse button  | Presses the button under it                 |
| Right mouse button | Takes a crate away over the big crate       |
| Tab, Shift and Tab | Moves the focus to the next button, or back |
| Arrow keys         | Moves the focus that way                    |
| Enter or Space     | Presses the button with the focus           |
| Closing the window | Quits                                       |
