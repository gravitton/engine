# Assets

A campfire between a crate and a barrel, and a log thrown on by a click, which knocks and makes the
fire blaze up. Run on a desktop with `-files`, it reads its files from a directory, and a file saved
there while it runs shows at once: copy a variant beside it over a file it loads, and the props
change color or the fire its pace.

New: the game names its files by their paths in `Config.Files`, an `fs.FS`: here the `assets`
directory embedded in the program, or a directory on disk with `-files`. `services.Assets` loads
them in the setup. `Texture` makes a texture of a PNG picture and `Clip` a clip of a WAV or QOA
sound, each loaded once however often it is asked for.

Any other file is the game's to read: `services.Assets.Load` reads it through a decoder the game
gives and returns an `engine.Asset`, a handle the scene keeps in place of the value and reads with
`Get`. The fire is a sheet exported from Aseprite, a picture of its frames and a JSON file naming
them, and the props a picture packed by a packer of sprites with its own JSON. `atlas.Parse` reads
both: the region of every frame by its name, and the animations of Aseprite's tags, each frame for
the time the editor gave it, the blaze played once as its tag repeats it once. The decoder loads the
picture the JSON names through the same assets, and makes the strips of the fire into a table of
animations, so the value of the handle is all the scene draws with. Each sprite is given its
`Origin` at the middle of its bottom edge as it loads, so the scene draws it at a point of the
ground and it stands there, whatever its height.

`Config.HotReload`, which `-files` turns on, looks at the files twice a second while the game runs.
A picture changed is uploaded into its texture, a sound into its clip, and a JSON file is decoded
again, so the scene reads the new fire from the next tick, its player going on where it was. A file
that fails to load keeps what it had and is logged: rename a tag and the fire burns on.

![Assets](https://gravitton.github.io/engine/tutorial/25-assets/screenshot.png)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/25-assets/), or run it:

```shell
go -C examples run ./tutorial/25-assets
```

To see a file change while the game runs, run it reading its files from the directory:

```shell
go -C examples run ./tutorial/25-assets -files tutorial/25-assets/assets
```

And while it runs, copy the second variant of the props over the picture it loads, from another
terminal: the crate turns green and the barrel blue.

```shell
cp examples/tutorial/25-assets/assets/props-2.png examples/tutorial/25-assets/assets/props.png
```

The second variant of the fire's sheet makes it burn and blaze slower:

```shell
cp examples/tutorial/25-assets/assets/fire-2.json examples/tutorial/25-assets/assets/fire.json
```

The first variants put each back as it was:

```shell
cp examples/tutorial/25-assets/assets/props-1.png examples/tutorial/25-assets/assets/props.png
```

```shell
cp examples/tutorial/25-assets/assets/fire-1.json examples/tutorial/25-assets/assets/fire.json
```

Any file can be edited in place too: a picture in an editor of pixels, the sheet exported from
Aseprite again over it, a duration in the JSON by hand.

## Input

| Input              | Action                                  |
|--------------------|-----------------------------------------|
| Left mouse button  | Throws a log on, and the fire blazes up |
| Closing the window | Quits                                   |
