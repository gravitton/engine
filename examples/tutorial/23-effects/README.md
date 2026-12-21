# Effects

Three lights circling over a stage, each a small glow drawn large. Added over a black stage they mix
toward white where they meet, as light does; multiplied over a white one they mix toward black, as
inks do. The lights are cut at the edges of the stage.

New: the style of a sprite says how it lands on what is beneath it, not only where and in which
color. Its `Blend` draws it over the target, adds it to it or multiplies it; its `Filter` reads the
texels of a sprite drawn larger than its texture by the nearest, as sharp squares, or blended
between them, smooth; its `Clip` is a box of the screen it is drawn within, whatever its transform;
and its `Effect` changes its colors as they land, here turning them toward gray by an amount the
scene eases between ticks. The glow is a picture of sixteen texels a side, made in the setup, and
drawn ten points a texel.

![Effects](https://gravitton.github.io/engine/tutorial/23-effects/screenshot.png)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/23-effects/), or run it:

```shell
go -C examples run ./tutorial/23-effects
```

## Input

| Input              | Action                                                |
|--------------------|-------------------------------------------------------|
| B                  | Switches between lights added and inks multiplied     |
| F                  | Switches between the nearest texel and texels blended |
| D                  | Fades every color to gray, and back                   |
| Closing the window | Quits                                                 |
