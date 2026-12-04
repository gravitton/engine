# Text

A heading centered on the screen, a line of Czech and a count of left clicks under it, in a
TrueType font of the program's own, and two lines of help in the corner in the basic font.

New since [random](../06-random): text is drawn with a `text.Font`. The font file, Go Regular, is
embedded in the program and parsed by `opentype` of `golang.org/x/image/font`, which gives a face
of each size; each face is baked in the setup with the runes it will draw, here `text.ASCII`, the
printable runes of ASCII, and the Czech letters, by `text.FontFromFace`, which rasterizes each glyph
once into a texture of its own. A rune left out of the runes draws nothing.

`Draw` then records a sprite of each glyph onto the screen, from the top-left corner of the text at
the origin of its transform, a newline starting a line one line height below, and `Measure` gives
the size of a line before it is drawn, so the heading, the Czech and the count are centered by it.
The help is drawn in `text.BasicFont`, a fixed face of seven by thirteen pixels baked with the
same runes of ASCII, which needs no file.

The font is Go Regular by Bigelow & Holmes, under the license in
[assets/go-regular-license.txt](assets/go-regular-license.txt).

![Text](screenshot.png)

## Run

```shell
go -C examples run ./tutorial/07-text
```

## Input

| Input              | Action           |
|--------------------|------------------|
| Left mouse button  | Counts the click |
| Closing the window | Quits            |
