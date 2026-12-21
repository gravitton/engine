# Text

A heading centered on the screen, a line of Czech and a count of left clicks under it, in a
TrueType font of the program's own, and two lines of help in the corner in the basic font.

New: text is drawn with a `text.Font`. The font file, Go Regular, is embedded in the program and
parsed by `opentype` of `golang.org/x/image/font`, which gives a face of each size; each face is
baked in the setup with the runes it will draw, here `text.ASCII`, the printable runes of ASCII, and
the Czech letters, by `text.FontFromScaledFace`, which rasterizes each glyph once into a texture of
its own, a texel a pixel of the display. The draw bakes them again whenever `Screen.Scale`, the
pixels a point spans, changes, as the window moves to a display of another density, so the text is
as large in points and sharp on any of them. A rune left out of the runes draws nothing.

`Draw` then records a sprite of each glyph onto the screen, the point of the text's box its anchor
names on the origin of its transform, a newline starting a line one line height below: the heading,
the Czech and the count are centered on a point, and the help sits from its top-left corner.
The help is drawn in `text.BasicFont`, a fixed face of seven by thirteen pixels baked with the
same runes of ASCII, which needs no file.

The font is Go Regular by Bigelow & Holmes, under the license in
[assets/go-regular-license.txt](assets/go-regular-license.txt).

![Text](https://gravitton.github.io/engine/tutorial/07-text/screenshot.png)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/07-text/), or run it:

```shell
go -C examples run ./tutorial/07-text
```

## Input

| Input              | Action           |
|--------------------|------------------|
| Left mouse button  | Counts the click |
| Closing the window | Quits            |
