# UI

A tour of the widgets of `ui`, in a panel over a field that keeps ticking beneath it. Every page
grows with what `ui` can do; each shows what it does with the widgets it names.

- **Columns & rows** – a `Column` placing its children down it and across it by each `Align`, and
  a `Row` placing its children along it and down it.
- **Grids & overlays** – a `Grid` lining its children up in columns and rows, chips anchored over
  one area by an `Overlay` within a `Sized` space, and `Expanded` chips sharing what a row leaves by
  their weights; a `Spacer` pushes the palettes to the end of the header.
- **Controls** – a `Button` toggled through `Checked`, one counting its clicks and a disabled one;
  a `Checkbox` and the status it sets; radio buttons made of checkboxes over one value of the game;
  a `Slider` set by pressing and dragging it, and a disabled one; and `ProgressBar`s filling along
  and up, animated by the tick.
- **Text** – a paragraph a `Label` wraps to three widths and aligns at the start, the center and
  the end, a longer text in a `Scroll`, clipped to it and scrolled by the wheel, a `TextField` a
  press gives the focus to, typed into and edited by its keys, and a `TextArea` of lines wrapped to
  its width, broken by Enter, walked by the arrows and scrolled by the wheel.
- **Nine-slice** – one source stretched over two sizes by an `Image`, as a `NineSlice` keeping its
  corners and as a sprite stretched whole, distorted.
- **Assets** – sprites of a sheet `atlas` reads, white so a style tints them in the palette: a
  panel stretched as a `NineSlice`, a divider, icons an `ImageStyle` tints and reads texel by
  texel, and a `Button` with an `Icon` tinted as its text.
- **Events** – a `Button` stopping its left clicks, a disabled one leaving its clicks to the
  widgets holding it, and a box a `Listener` hears with every mouse button, beside the presses,
  releases and clicks `Root.Observe` was handed, kept in a `Scroll`.

Every control takes the focus from Tab and from the arrows, and the text field and the text area
from a press too, which takes it from any other control; a button or a checkbox is pressed by Enter
or Space, and a `Slider` with the focus steps by its arrows. The root draws the
outline of the theme's `FocusStyle` around the control with the focus, and claims the keyboard while
one has it.

The pages are the children of a `Stack`, which shows one at a time, switched by a `Row` of buttons
whose selected one is drawn in a variant of the theme. A palette switches the theme: every palette's
theme is drawn into textures in the setup, and the one chosen is copied into the theme the widgets
point into, so they are all restyled at once. The interface is a scene of its own pushed above the
field, which it keeps drawn and ticking: a click beside the panel lights a spark in the field, and
a click on the panel does not, since the interface is a `Claimer` that takes the mouse through
`Root.Claim` while the pointer is over it.

The font is Go Regular by Bigelow & Holmes, under the license in
[assets/go-regular-license.txt](assets/go-regular-license.txt). The sprites are cut from the packs
of Kenney, in the public domain as [assets/kenney-license.txt](assets/kenney-license.txt) says.

![UI](https://gravitton.github.io/engine/showcase/ui/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/showcase/ui/), or run it:

```shell
go -C examples run ./showcase/ui
```

## Input

| Input                        | Action                                                   |
|------------------------------|----------------------------------------------------------|
| Left mouse button dragged    | Drags the thumb of a slider                              |
| Left mouse button on a tab   | Shows its page                                           |
| Left mouse button elsewhere  | Presses the widget under it, or lights a spark beside it |
| Any mouse button on the box  | Is logged on the Events page                             |
| Mouse wheel                  | Scrolls the text, the text area or the log under it      |
| Tab, Shift and Tab           | Moves the focus to the next control, or back             |
| Arrow keys                   | Moves the focus that way, or steps the slider it is on   |
| Enter or Space               | Presses the button or the checkbox with the focus        |
| Typing                       | Types into the text field or the area with the focus     |
| Enter in the text area       | Breaks the line at the caret                             |
| Directional pad of a gamepad | Moves the focus that way, or steps the slider it is on   |
| South button of a gamepad    | Presses the button or the checkbox with the focus        |
| Closing the window           | Quits                                                    |
