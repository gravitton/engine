//engine:simulation

package animation

import (
	"github.com/gravitton/engine/draw"
	"github.com/gravitton/errors"
)

// Animations is the table of the strips of a game, each named by the Animation that Add returns.
// The zero value is a table of no strip.
type Animations struct {
	entries []entry
}

// Add adds the strip to the table and returns its animation; the table keeps the frames of the
// strip, which are not changed after. It panics with ErrNoFrame for a strip of no frame and with
// ErrShortFrame for one with a frame of less than a tick.
func (a *Animations) Add(strip Strip) Animation {
	if len(strip.Frames) == 0 {
		panic(ErrNoFrame)
	}

	ends := make([]int, len(strip.Frames))
	length := 0
	for i, frame := range strip.Frames {
		if frame.Ticks < 1 {
			panic(errors.Wrap(ErrShortFrame).WithField("frame", i).WithField("ticks", frame.Ticks))
		}
		length += frame.Ticks
		ends[i] = length
	}
	a.entries = append(a.entries, entry{strip: strip, ends: ends})

	return Animation{index: uint32(len(a.entries))}
}

// Sprite returns the sprite the player shows: the frame its ticks have reached, the first again
// after the last for a looping strip, and the last for good after it for one that does not loop.
// A player of negative ticks shows the first frame, and one of no animation the zero sprite. It
// panics with ErrUnknownAnimation for an animation the table does not hold.
func (a *Animations) Sprite(player Player) draw.Sprite {
	if player.Animation.index == 0 {
		return draw.Sprite{}
	}

	entry := a.entry(player.Animation)
	ticks := max(0, player.Ticks)
	if entry.strip.Loop {
		ticks %= entry.length()
	}

	return entry.strip.Frames[entry.frame(ticks)].Sprite
}

// IsDone reports whether the player has shown the last frame of a strip that does not loop for its
// whole ticks. A player of no animation is done, and one of a looping strip never is. It panics
// with ErrUnknownAnimation for an animation the table does not hold.
func (a *Animations) IsDone(player Player) bool {
	if player.Animation.index == 0 {
		return true
	}

	entry := a.entry(player.Animation)

	return !entry.strip.Loop && player.Ticks >= entry.length()
}

// entry returns the entry of the animation, which is not none.
func (a *Animations) entry(animation Animation) *entry {
	if int(animation.index) > len(a.entries) {
		panic(errors.Wrap(ErrUnknownAnimation).WithField("animation", int(animation.index)))
	}

	return &a.entries[animation.index-1]
}

// Strip is the frames of an animation, shown one after another.
type Strip struct {
	// Frames are the frames shown, in order.
	Frames []Frame
	// Loop starts the strip over after its last frame; without it the strip stays on its last
	// frame.
	Loop bool
}

// Frame is a sprite of a strip and how long it shows.
type Frame struct {
	// Sprite is the sprite shown.
	Sprite draw.Sprite
	// Ticks is the number of ticks the sprite is shown for.
	Ticks int
}

// Animation names a strip of Animations, plain data. The zero value is no animation.
type Animation struct {
	index uint32
}

// entry is a strip of the table with the tick each of its frames ends at, counted from its start.
type entry struct {
	strip Strip
	ends  []int
}

// frame returns the index of the frame shown at the ticks, which are not negative, and the last
// frame past the end of the strip.
func (e *entry) frame(ticks int) int {
	for i, end := range e.ends {
		if ticks < end {
			return i
		}
	}

	return len(e.ends) - 1
}

// length returns the ticks of the whole strip.
func (e *entry) length() int {
	return e.ends[len(e.ends)-1]
}
