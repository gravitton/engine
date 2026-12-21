# Platformer

A hero run and jumped across three caves, shooting the slimes that patrol them and collecting their
coins on the way to the flag, three lives to a cave, the cave dark but for the lamp the hero carries
and the glow of what lies about, a tune under the title and another in the caves, with a title, a
pause and settings before and over it, the caves cleared and the settings kept between runs, and
the debug tools of the engine over the play.

A game step of the tutorial: no idea of its own but one, the steps before it at work in one game,
and the world of [asteroids](../21-asteroids), the game before it, given a floor: a level of solid
tiles a body stands on, runs into and falls between.

| Step                         | In the game                                                                    |
|------------------------------|--------------------------------------------------------------------------------|
| [hello](../01-hello)         | A game, its setup and its scenes, the screen cleared every frame               |
| [sprite](../02-sprite)       | Every tile, body and shot a sprite, the shots solid ones                       |
| [picture](../03-picture)     | The tiles, the hero, the slimes and the coins cells of one sheet               |
| [text](../07-text)           | The status and the overlay in the basic font, the menus in a TrueType one      |
| [motion](../09-motion)       | Every body moved in ticks and drawn between them, the camera too               |
| [scenes](../10-scenes)       | The pause over the play standing still, the settings over the title or pause   |
| [sound](../12-sound)         | Jumps, shots, coins, hurts and a cleared cave, two tunes on a bus of their own |
| [camera](../14-camera)       | A camera following the hero, kept within the cave                              |
| [actions](../15-actions)     | Running, jumping, firing and the pause bound to keys and a gamepad             |
| [replay](../16-replay)       | The simulation marked and vetted, a run played back by the test                |
| [shapes](../18-shapes)       | The boxes of the bodies stroked on the overlay                                 |
| [crowd](../19-crowd)         | A broad phase giving the pairs of bodies to test, filled anew every tick       |
| [saves](../20-saves)         | The caves cleared and the settings kept between runs                           |
| [targets](../22-targets)     | The cave drawn into a canvas of its pixel size, and its light into another     |
| [effects](../23-effects)     | The lights added into their canvas, smooth, and multiplied over the cave       |
| [animation](../24-animation) | The hero standing, running and jumping, the slimes crawling, the coins turning |
| [assets](../25-assets)       | The caves, the sheet, the sounds, the tunes and the font from files, all but the font reloaded |
| [ecs](../26-ecs)             | The hero, the slimes, the coins and the shots entities, moved by systems       |
| [ui](../27-ui)               | The title, the pause and the settings, of the widgets of `ui` in a flat theme  |
| [debug](../28-debug)         | The console beginning a cave or setting lives, the overlay of bodies and pairs |

[keyboard](../04-keyboard), [mouse](../05-mouse), [random](../06-random),
[collide](../11-collide) and [rewind](../17-rewind) have no part in it of their own: the keys and
the mouse are read through actions and the interface, the caves hold no chance, a body only needs
to know that it overlaps another, never how deep, and a game of three lives takes no move back.

New here is a level of tiles: each cave is a text file, a rune a tile, read into a `grid` of cells
a tile in size, and a body is a box moved through it. A body moves across first and then down, each
axis on its own: it is moved its whole step, and where its box then shares an area with a cell of
ground, which `Grid.CoverBoxSeq` names, it is pushed back out to the side it came from. Moving one axis
at a time, the ground a body is pushed out of is always the ground it moved into, so a body running
along a floor of many tiles never catches on the seam between two of them, and one landing beside a
wall never slides up it. A body pushed back up stands on the ground, which is what lets the hero
jump, and one pushed back across was blocked, which is what turns a slime round; a slime turns as
well where the ground ends ahead of it.

The jump is the jump players expect: higher the longer it is held, cut short where it is let go
while rising; taken off a moment after the hero ran off an edge, and pressed a moment before it
lands, buffered through `Actions.PressedWithin`. The camera follows the hero halfway each tick and
stops at the edges of the cave, through `Camera.Clamp`. The tests keep every cave playable: each
ledge lies within a jump of a lower one beside it, and a bot runs, jumps and fires its way to every
flag.

The cave is drawn at its pixel size, 320 by 180, into a canvas, and the canvas onto the screen at
the largest whole zoom that fits, so every texel is a square of whole pixels at any size of window.
Its light is a second canvas: cleared to the dim light the whole cave gets, it adds a soft glow at
the hero, the flag and every coin and shot, and is multiplied over the cave, so the cave is dark
where no light reaches. The light is drawn every frame from the state alone, so it never needs to
be kept.

The tunes play on a bus of their own and the sounds of the play on another, so the settings turn
the music and the effects apart, each by its slider, and the sound switch silences the whole mix.
The title plays its tune as it enters and the play the tune of the caves in its place; the settings
over either leave the tune playing. Each tune is a QOA file of some twenty seconds, loaded through
`Assets.EncodedClip` and kept encoded, decoded as it plays, and synthesized for this example, a loop
of eight bars whose last notes ring on into its start.

The caves cleared and the settings are a save of their own, read as the game starts and kept
when a cave is cleared and when the settings are left, where `Config.Saves` places it. The title
offers to continue from the first cave not cleared, and the setup tracks the profile as state the
scenes share, so a run played back from another save parts at once rather than pressing another
button.

![Platformer](https://gravitton.github.io/engine/tutorial/29-platformer/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/29-platformer/), or run it:

```shell
go -C examples run ./tutorial/29-platformer
```

With `-files`, the game reads its files from the directory rather than those built into it, and
shows a file changed there while it runs: a cave edited in a text editor is played on as it is now,
and a picture or a sound changed takes the place of the old one.

```shell
go -C examples run ./tutorial/29-platformer -files tutorial/29-platformer/assets
```

## Input

| Input                                        | Action                                                    |
|----------------------------------------------|-----------------------------------------------------------|
| Left and Right, A and D, the directional pad | Runs                                                      |
| Space, Up or W, the south button             | Jumps, higher the longer it is held                       |
| X or J, the west button                      | Fires                                                     |
| Escape or Start                              | Pauses                                                    |
| Escape or the east button                    | Goes back from a menu                                     |
| The mouse, the arrows and Enter              | Choose in the menus                                       |
| Backquote                                    | Shows and hides the console: `level 2`, `lives 9`, `help` |
| F3                                           | Shows and hides the overlay of the frames and the bodies  |
| Closing the window                           | Quits                                                     |
