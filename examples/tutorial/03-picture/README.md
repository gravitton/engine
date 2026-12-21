# Picture

The crate, drawn whole four points a texel, and its top-left quarter alone eight points a texel.

New: the setup gets the engine's services and creates a texture from an embedded PNG with
`Services.Textures`. `Texture.Sprite` is the sprite of the whole texture, and a `draw.Sprite` of a
smaller `Region` draws only those texels; the transform scales a texel to several points.

![Picture](https://gravitton.github.io/engine/tutorial/03-picture/screenshot.png)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/03-picture/), or run it:

```shell
go -C examples run ./tutorial/03-picture
```

## Input

| Input              | Action |
|--------------------|--------|
| Closing the window | Quits  |
