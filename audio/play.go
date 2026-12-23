package audio

import "time"

// MaxBuses is the number of buses a clip plays on.
const MaxBuses = 16

// Play is a clip a scene asked to play, with how.
type Play struct {
	// Clip is the clip played.
	Clip Clip
	// Playback is how it plays.
	Playback Playback
}

// Clip is a buffer the engine loaded, numbered from one in the order loaded. The zero Clip is none,
// and playing it plays nothing.
type Clip uint32

// Voice is one play of a clip, for stopping it, numbered from one in the order the clips were
// asked to play, whether they played or not. The zero Voice is no sound: stopping it stops nothing.
type Voice uint64

// Playback is how a clip plays, from its start. Its zero value plays it once, as it is, centered.
type Playback struct {
	// Volume is the change of loudness in decibels: zero leaves the clip as it is, a negative
	// value makes it quieter, negative infinity silent, and a positive one louder. NaN is taken
	// as zero.
	Volume float32
	// Pan is the balance of the channels, from -1, the left alone, through zero, both as they
	// are, to 1, the right alone. A pan beyond them is taken as the nearest of them, and NaN as
	// zero.
	Pan float32
	// Loop plays the clip again from its start every time it ends, until its voice is stopped.
	Loop bool
	// Bus is the bus it plays on, whose volume changes its loudness beside its own.
	Bus Bus
	// FadeIn is how long the clip rises from silence to its loudness once it starts, not each time
	// it loops; zero, or less, starts it at its loudness at once.
	FadeIn time.Duration
}

// Bus is a group of the clips played whose volume is set apart from the others', numbered from zero
// below MaxBuses. The zero Bus is the one a clip plays on unless its playback names another.
type Bus uint8
