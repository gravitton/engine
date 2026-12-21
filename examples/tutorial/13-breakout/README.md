# Breakout

A wall of bricks to clear with a ball off a paddle, three waves of it, each faster, and three lives
to do it in, with a title before it, a banner over it and a pause that freezes it.

A game step of the tutorial: no idea of its own but one, every step before it at work in one
game, and the board of [snake](../08-snake), the game before it.

| Step                       | In the game                                                                    |
|----------------------------|--------------------------------------------------------------------------------|
| [hello](../01-hello)       | A game, its setup and its scenes, the window cleared every frame               |
| [sprite](../02-sprite)     | Tinted sprites under a transform, the playfield scaled to the window by one    |
| [picture](../03-picture)   | The bricks, the paddle and the ball, regions of one embedded picture           |
| [keyboard](../04-keyboard) | The paddle on the arrows held, the launch and the pause on keys pressed        |
| [mouse](../05-mouse)       | The paddle under the cursor, the launch on a click                             |
| [random](../06-random)     | The lean of the launch, from one seed                                          |
| [text](../07-text)         | The title in an embedded TrueType font, the score and banners in the basic one |
| [snake](../08-snake)       | The wall a `grid` of whether each brick stands, as the board of cells is there |
| [motion](../09-motion)     | The ball and the paddle moved in ticks and drawn between them                  |
| [scenes](../10-scenes)     | The title replaced by the play, a pause freezing it, a banner it goes on under |
| [collide](../11-collide)   | The ball pushed back out of a paddle that slides into it                       |
| [sound](../12-sound)       | A clip of each hit panned to it, a tune stopped when the game ends, the volume |

New here is a ball that never passes through a brick, however fast it goes. The wall is 14 by 6
cells, each brick drawn inside its cell. A tick does not move the ball and then look for what it
overlaps, as [collide](../11-collide) does, which a ball faster than a brick is tall would jump
over. It sweeps the ball: `geom.Sweep` moves the ball, a `geom.Circle`, along its velocity against a
box and answers with the fraction of the way it got before touching it and the normal there, aslant
where the ball meets a corner, so it glances off it. The ball is swept against the walls, the paddle
on its way down, and the standing bricks `Grid.CoverBox` finds in the box the ball passes through, a
brick it only touches included; the first it reaches stops it, it bounces off, and it is swept on
with what is left of the tick, up to four bounces a tick. Off the paddle it leaves at a lean of
where along it it landed, off anything else mirrored across the normal. A sweep starts from the ball
apart from everything, so where the paddle slides into the ball's side, `geom.Collide` pushes the
ball out first.

The playfield is 320 by 180 and drawn in the middle of the window through one matrix, scaled to
the largest whole zoom the window holds so its pixels stay square, and the cursor is taken back
into it through the inverse of that matrix. A world larger than the screen, seen through a camera,
is the [camera](../14-camera) step after this game.

The font is Go Regular by Bigelow & Holmes, under the license in
[assets/go-regular-license.txt](assets/go-regular-license.txt).

![Breakout](https://gravitton.github.io/engine/tutorial/13-breakout/screencast.gif)

## Run

[Play it in the browser](https://gravitton.github.io/engine/tutorial/13-breakout/), or run it:

```shell
go -C examples run ./tutorial/13-breakout
```

## Input

| Input                      | Action                                    |
|----------------------------|-------------------------------------------|
| Space, Enter or left click | Starts a game on the title                |
| Arrow left and right, A, D | Move the paddle                           |
| Mouse                      | Moves the paddle under the cursor         |
| Space or left click        | Launches the ball off the paddle          |
| Escape or P                | Pauses the game, and goes back to it      |
| Q                          | Ends the game from the pause              |
| Minus and equals           | Turn the volume down and up               |
| Escape                     | Quits from the title                      |
| Closing the window         | Quits                                     |
