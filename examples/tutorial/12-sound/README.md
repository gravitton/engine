# Sound

A tune looping quietly in the background and a knock over it where the screen is clicked, from the
left speaker or the right as the click is on the left or the right of the screen, and quieter the
lower it is, with a mark left at each click; the arrows turn it all louder and quieter, and M stops
the tune and starts it again.

New since [collide](../11-collide): the knock is a WAV file and the tune a QOA file, both embedded
in the program. WAV holds its samples as they are; QOA, the Quite OK Audio format, holds them
compressed to a fifth of the size, which is what a tune of any length wants. `audio.DecodeWAV` and
`audio.DecodeQOA` decode each into an `audio.Buffer`, samples of one channel at the rate it was
recorded in, and `services.Audio.Load` makes it a clip once in the setup, resampled to the rate of
the driver's stream.

`Play` starts a clip with an `audio.Playback`: its `Volume`, the change of loudness in decibels,
its `Pan` from -1, the left speaker alone, to 1, the right alone, and `Loop`, which starts it again
every time it ends. The setup starts the tune looping a little quieter, and a tick plays the knock,
zero decibels at the top of the screen down to -24 at the bottom. The engine mixes every clip
playing, the tune and as many knocks as overlap, into the one stereo sound the driver pulls on a
thread of its own, so the scene does nothing more for it.

The arrows change the volume of the whole mix with `SetVolume`, three decibels a press, for every
clip playing and every clip played later, and a bar at the top shows it. It starts half full, at
zero decibels, the mix as it is; eight presses up make it 24 decibels louder, where the loudest of
it clips to the most a sample holds, and eight presses down empty the bar and silence it all:
silence is negative infinity in decibels, which leaves nothing of a sample, where -24 would still
be heard.

`Play` returns the voice the clip plays in, which `Stop` ends: M stops the tune by its voice, the
knocks playing on, and starts it again from its start. The test asserts the clips played, read back
with `Plays`, not the samples they became.

The tune is synthesized for this example, eight notes of a pentatonic scale, each fading out, and
encoded to QOA.

![Sound](screenshot.png)

## Run

```shell
go -C examples run ./tutorial/12-sound
```

## Input

| Input              | Action                                 |
|--------------------|----------------------------------------|
| Left mouse button  | Knocks and leaves a mark where clicked |
| Arrow up           | Turns the volume up, from the middle   |
| Arrow down         | Turns the volume down, silent at last  |
| M                  | Stops the tune, or starts it again     |
| Closing the window | Quits                                  |
